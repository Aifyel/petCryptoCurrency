package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/Aifyel/petCryptoCurrency/internal/entities"
	"github.com/segmentio/kafka-go"
)

type updaterTestRepository struct {
	err      error
	saved    chan []entities.CurrencyRate
	calls    int
	lastSave []entities.CurrencyRate
}

func (r *updaterTestRepository) Save(_ context.Context, rates []entities.CurrencyRate) error {
	r.calls++
	r.lastSave = append([]entities.CurrencyRate(nil), rates...)
	if r.saved != nil {
		r.saved <- r.lastSave
	}
	return r.err
}

type updaterTestConsumer struct {
	readErr   error
	msgs      []kafka.Message
	index     int
	commitErr error
	committed chan []kafka.Message
}

func (c *updaterTestConsumer) ReadMessage(ctx context.Context) (kafka.Message, error) {
	if c.readErr != nil {
		return kafka.Message{}, c.readErr
	}
	if c.index < len(c.msgs) {
		msg := c.msgs[c.index]
		c.index++
		return msg, nil
	}
	<-ctx.Done()
	return kafka.Message{}, ctx.Err()
}

func (c *updaterTestConsumer) CommitMessages(_ context.Context, msgs ...kafka.Message) error {
	if c.committed != nil {
		c.committed <- append([]kafka.Message(nil), msgs...)
	}
	return c.commitErr
}

func TestNewUpdateServiceRejectsNilDependencies(t *testing.T) {
	repo := &updaterTestRepository{}
	consumer := &updaterTestConsumer{}
	tests := []struct {
		name     string
		repo     RateRepository
		consumer Consumer
	}{
		{name: "nil consumer", repo: repo},
		{name: "nil repository", consumer: consumer},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, err := NewUpdateService(tt.repo, tt.consumer)
			if !errors.Is(err, entities.ErrInvalidParams) {
				t.Fatalf("NewUpdateService() error = %v, want ErrInvalidParams", err)
			}
			if service != nil {
				t.Fatalf("NewUpdateService() service = %#v, want nil", service)
			}
		})
	}
}

func TestUpdateServiceFlush(t *testing.T) {
	rates := []entities.CurrencyRate{{Currency: "bitcoin", Price: 100}}
	msgs := []kafka.Message{{Topic: "rates.new", Value: []byte(`{"currency":"bitcoin"}`)}}

	t.Run("saves and commits batch", func(t *testing.T) {
		repo := &updaterTestRepository{}
		consumer := &updaterTestConsumer{}
		service, _ := NewUpdateService(repo, consumer)
		batchRates := append([]entities.CurrencyRate(nil), rates...)
		batchMsgs := append([]kafka.Message(nil), msgs...)

		if err := service.flush(context.Background(), &batchRates, &batchMsgs); err != nil {
			t.Fatalf("flush() error = %v", err)
		}
		if repo.calls != 1 || !reflect.DeepEqual(repo.lastSave, rates) {
			t.Fatalf("saved rates/calls = %v/%d, want batch and one call", repo.lastSave, repo.calls)
		}
		if len(batchRates) != 0 || len(batchMsgs) != 0 {
			t.Fatalf("batch lengths after flush = %d/%d, want zero", len(batchRates), len(batchMsgs))
		}
	})

	t.Run("does not commit when save fails", func(t *testing.T) {
		repo := &updaterTestRepository{err: errors.New("database unavailable")}
		consumer := &updaterTestConsumer{}
		service, _ := NewUpdateService(repo, consumer)
		batchRates := append([]entities.CurrencyRate(nil), rates...)
		batchMsgs := append([]kafka.Message(nil), msgs...)

		err := service.flush(context.Background(), &batchRates, &batchMsgs)
		if !errors.Is(err, entities.ErrRepositoryFailure) {
			t.Fatalf("flush() error = %v, want ErrRepositoryFailure", err)
		}
		if len(batchRates) != len(rates) || len(batchMsgs) != len(msgs) {
			t.Fatalf("batch lengths after failure = %d/%d, want preserved", len(batchRates), len(batchMsgs))
		}
	})

	t.Run("retains batch when commit fails", func(t *testing.T) {
		repo := &updaterTestRepository{}
		consumer := &updaterTestConsumer{commitErr: errors.New("broker unavailable")}
		service, _ := NewUpdateService(repo, consumer)
		batchRates := append([]entities.CurrencyRate(nil), rates...)
		batchMsgs := append([]kafka.Message(nil), msgs...)

		err := service.flush(context.Background(), &batchRates, &batchMsgs)
		if !errors.Is(err, entities.ErrMessagingFailure) {
			t.Fatalf("flush() error = %v, want ErrMessagingFailure", err)
		}
		if len(batchRates) != len(rates) || len(batchMsgs) != len(msgs) {
			t.Fatalf("batch lengths after failure = %d/%d, want preserved", len(batchRates), len(batchMsgs))
		}
	})
}

func TestUpdateServiceExecuteFlushesBatchAndIgnoresInvalidMessage(t *testing.T) {
	const rateCount = maxSize
	rateTime := time.Date(2026, 1, 2, 3, 4, 5, 0, entities.UTCPlus3)
	messages := []kafka.Message{{Topic: "rates.new", Value: []byte("not-json")}}
	wantRates := make([]entities.CurrencyRate, 0, rateCount)
	for i := 0; i < rateCount; i++ {
		rate := entities.CurrencyRate{Currency: fmt.Sprintf("coin-%d", i), Price: float64(i + 1), FetchedAt: rateTime}
		data, err := json.Marshal(rate)
		if err != nil {
			t.Fatal(err)
		}
		messages = append(messages, kafka.Message{Topic: "rates.new", Value: data})
		wantRates = append(wantRates, rate)
	}

	repo := &updaterTestRepository{saved: make(chan []entities.CurrencyRate, 1)}
	consumer := &updaterTestConsumer{msgs: messages, committed: make(chan []kafka.Message, 1)}
	service, err := NewUpdateService(repo, consumer)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- service.Execute(ctx) }()

	select {
	case got := <-repo.saved:
		if !reflect.DeepEqual(got, wantRates) {
			t.Errorf("saved rates = %#v, want %#v", got, wantRates)
		}
	case <-time.After(3 * time.Second):
		cancel()
		t.Fatal("timed out waiting for batch save")
	}
	select {
	case committed := <-consumer.committed:
		if len(committed) != rateCount {
			t.Errorf("committed messages = %d, want %d", len(committed), rateCount)
		}
	case <-time.After(3 * time.Second):
		cancel()
		t.Fatal("timed out waiting for message commit")
	}

	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Execute() error = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Execute() did not stop after cancellation")
	}
}

func TestUpdateServiceExecuteReturnsReadFailure(t *testing.T) {
	service, err := NewUpdateService(&updaterTestRepository{}, &updaterTestConsumer{readErr: errors.New("broker unavailable")})
	if err != nil {
		t.Fatal(err)
	}

	err = service.Execute(context.Background())
	if !errors.Is(err, entities.ErrMessagingFailure) {
		t.Fatalf("Execute() error = %v, want ErrMessagingFailure", err)
	}
}
