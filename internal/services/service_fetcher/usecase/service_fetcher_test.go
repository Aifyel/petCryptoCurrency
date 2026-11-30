package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/Aifyel/petCryptoCurrency/internal/entities"
)

type fetcherTestRepository struct {
	currencies    []string
	getErr        error
	saveErr       error
	getCalls      int
	saveCalls     int
	savedCurrency []string
}

func (r *fetcherTestRepository) GetCurrencies(context.Context) ([]string, error) {
	r.getCalls++
	return r.currencies, r.getErr
}

func (r *fetcherTestRepository) SaveNewCurrency(_ context.Context, currencies []string) error {
	r.saveCalls++
	r.savedCurrency = append([]string(nil), currencies...)
	return r.saveErr
}

type fetcherTestClient struct {
	rates      []entities.CurrencyRate
	err        error
	calls      int
	currencies []string
}

func (c *fetcherTestClient) Fetch(_ context.Context, currencies []string) ([]entities.CurrencyRate, error) {
	c.calls++
	c.currencies = append([]string(nil), currencies...)
	return c.rates, c.err
}

type fetcherTestProducer struct {
	err   error
	calls int
	rates []entities.CurrencyRate
	topic Topic
}

func (p *fetcherTestProducer) Produce(_ context.Context, rates []entities.CurrencyRate, topic Topic) error {
	p.calls++
	p.rates = append([]entities.CurrencyRate(nil), rates...)
	p.topic = topic
	return p.err
}

func newTestFetchService(repo Repository, client APIClient, producer Producer) (*FetchService, error) {
	return NewFetchService(repo, client, producer)
}

func TestNewFetchServiceRejectsNilDependencies(t *testing.T) {
	repo := &fetcherTestRepository{}
	client := &fetcherTestClient{}
	producer := &fetcherTestProducer{}

	tests := []struct {
		name     string
		repo     Repository
		client   APIClient
		producer Producer
	}{
		{name: "nil repository", repo: nil, client: client, producer: producer},
		{name: "nil client", repo: repo, client: nil, producer: producer},
		{name: "nil producer", repo: repo, client: client, producer: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, err := newTestFetchService(tt.repo, tt.client, tt.producer)
			if !errors.Is(err, entities.ErrInvalidParams) {
				t.Fatalf("NewFetchService() error = %v, want ErrInvalidParams", err)
			}
			if service != nil {
				t.Fatalf("NewFetchService() service = %#v, want nil", service)
			}
		})
	}
}

func TestFetchServiceUpdateRates(t *testing.T) {
	t.Run("fetches and publishes scheduled rates", func(t *testing.T) {
		rates := []entities.CurrencyRate{{Currency: "bitcoin", Price: 100}}
		repo := &fetcherTestRepository{currencies: []string{"bitcoin", "ethereum"}}
		client := &fetcherTestClient{rates: rates}
		producer := &fetcherTestProducer{}
		service, err := NewFetchService(repo, client, producer)
		if err != nil {
			t.Fatal(err)
		}

		if err := service.UpdateRates(context.Background()); err != nil {
			t.Fatalf("UpdateRates() error = %v", err)
		}
		if repo.getCalls != 1 || client.calls != 1 || producer.calls != 1 {
			t.Fatalf("dependency calls = repo:%d client:%d producer:%d, want one each", repo.getCalls, client.calls, producer.calls)
		}
		if !reflect.DeepEqual(client.currencies, repo.currencies) || producer.topic != TopicScheduled || !reflect.DeepEqual(producer.rates, rates) {
			t.Fatalf("unexpected fetch/publish arguments: currencies=%v topic=%q rates=%v", client.currencies, producer.topic, producer.rates)
		}
	})

	t.Run("repository failure stops processing", func(t *testing.T) {
		repo := &fetcherTestRepository{getErr: errors.New("database unavailable")}
		client := &fetcherTestClient{}
		producer := &fetcherTestProducer{}
		service, _ := NewFetchService(repo, client, producer)

		err := service.UpdateRates(context.Background())
		if !errors.Is(err, entities.ErrRepositoryFailure) {
			t.Fatalf("UpdateRates() error = %v, want ErrRepositoryFailure", err)
		}
		if client.calls != 0 || producer.calls != 0 {
			t.Fatalf("client/producer calls = %d/%d, want zero", client.calls, producer.calls)
		}
	})

	t.Run("client failure stops publishing", func(t *testing.T) {
		repo := &fetcherTestRepository{currencies: []string{"bitcoin"}}
		client := &fetcherTestClient{err: errors.New("upstream unavailable")}
		producer := &fetcherTestProducer{}
		service, _ := NewFetchService(repo, client, producer)

		err := service.UpdateRates(context.Background())
		if !errors.Is(err, entities.ErrClientFailure) {
			t.Fatalf("UpdateRates() error = %v, want ErrClientFailure", err)
		}
		if producer.calls != 0 {
			t.Fatalf("producer calls = %d, want zero", producer.calls)
		}
	})

	t.Run("producer failure is reported", func(t *testing.T) {
		repo := &fetcherTestRepository{currencies: []string{"bitcoin"}}
		client := &fetcherTestClient{}
		producer := &fetcherTestProducer{err: errors.New("broker unavailable")}
		service, _ := NewFetchService(repo, client, producer)

		err := service.UpdateRates(context.Background())
		if !errors.Is(err, entities.ErrClientFailure) {
			t.Fatalf("UpdateRates() error = %v, want ErrClientFailure", err)
		}
	})
}

func TestFetchServiceFetchNewRates(t *testing.T) {
	rateTime := time.Date(2026, 1, 2, 3, 4, 5, 0, entities.UTCPlus3)
	rates := []entities.CurrencyRate{{Currency: "bitcoin", Price: 100, FetchedAt: rateTime}, {Currency: "ethereum", Price: 200, FetchedAt: rateTime}}

	t.Run("saves new currencies and publishes rates", func(t *testing.T) {
		repo := &fetcherTestRepository{}
		client := &fetcherTestClient{rates: rates}
		producer := &fetcherTestProducer{}
		service, _ := NewFetchService(repo, client, producer)

		got, err := service.FetchNewRates(context.Background(), []string{"bitcoin", "ethereum"})
		if err != nil {
			t.Fatalf("FetchNewRates() error = %v", err)
		}
		if !reflect.DeepEqual(got, rates) || !reflect.DeepEqual(repo.savedCurrency, []string{"bitcoin", "ethereum"}) {
			t.Fatalf("rates/currencies = %v/%v, want returned rates and currency names", got, repo.savedCurrency)
		}
		if producer.calls != 1 || producer.topic != TopicNew || !reflect.DeepEqual(producer.rates, rates) {
			t.Fatalf("unexpected producer call: %#v", producer)
		}
	})

	t.Run("empty fetch skips persistence and publishing", func(t *testing.T) {
		repo := &fetcherTestRepository{}
		client := &fetcherTestClient{rates: []entities.CurrencyRate{}}
		producer := &fetcherTestProducer{}
		service, _ := NewFetchService(repo, client, producer)

		_, err := service.FetchNewRates(context.Background(), []string{"missing"})
		if err != nil {
			t.Fatalf("FetchNewRates() error = %v", err)
		}
		if repo.saveCalls != 0 || producer.calls != 0 {
			t.Fatalf("save/produce calls = %d/%d, want zero", repo.saveCalls, producer.calls)
		}
	})

	t.Run("fetch failure is reported", func(t *testing.T) {
		repo := &fetcherTestRepository{}
		client := &fetcherTestClient{err: errors.New("upstream unavailable")}
		producer := &fetcherTestProducer{}
		service, _ := NewFetchService(repo, client, producer)

		got, err := service.FetchNewRates(context.Background(), []string{"bitcoin"})
		if !errors.Is(err, entities.ErrClientFailure) || got != nil {
			t.Fatalf("FetchNewRates() = %v, %v; want nil rates and ErrClientFailure", got, err)
		}
	})

	t.Run("returns both persistence and messaging failures", func(t *testing.T) {
		repo := &fetcherTestRepository{saveErr: errors.New("database unavailable")}
		client := &fetcherTestClient{rates: rates}
		producer := &fetcherTestProducer{err: errors.New("broker unavailable")}
		service, _ := NewFetchService(repo, client, producer)

		got, err := service.FetchNewRates(context.Background(), []string{"bitcoin"})
		if !errors.Is(err, entities.ErrRepositoryFailure) || !errors.Is(err, entities.ErrMessagingFailure) {
			t.Fatalf("FetchNewRates() error = %v, want repository and messaging failures", err)
		}
		if !reflect.DeepEqual(got, rates) || producer.calls != 1 {
			t.Fatalf("FetchNewRates() rates/calls = %v/%d, want rates and one publish attempt", got, producer.calls)
		}
	})
}
