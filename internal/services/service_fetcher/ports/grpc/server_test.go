package grpcport

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Aifyel/petCryptoCurrency/deploy/proto/gen"
	"github.com/Aifyel/petCryptoCurrency/internal/entities"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type grpcTestExecutor struct {
	rates      []entities.CurrencyRate
	err        error
	calls      int
	currencies []string
}

func (e *grpcTestExecutor) FetchNewRates(_ context.Context, currencies []string) ([]entities.CurrencyRate, error) {
	e.calls++
	e.currencies = append([]string(nil), currencies...)
	return e.rates, e.err
}

func TestNewServerRejectsNilExecutor(t *testing.T) {
	server, err := NewServer(nil, nil)
	if !errors.Is(err, entities.ErrInvalidParams) {
		t.Fatalf("NewServer() error = %v, want ErrInvalidParams", err)
	}
	if server != nil {
		t.Fatalf("NewServer() server = %#v, want nil", server)
	}
}

func TestServerFetchNewRates(t *testing.T) {
	fetchedAt := time.Date(2026, 1, 2, 3, 4, 5, 0, entities.UTCPlus3)
	t.Run("converts fetched rates to protobuf response", func(t *testing.T) {
		executor := &grpcTestExecutor{rates: []entities.CurrencyRate{{Currency: "bitcoin", Price: 100, FetchedAt: fetchedAt}}}
		server, err := NewServer(executor, zap.NewNop())
		if err != nil {
			t.Fatal(err)
		}

		response, err := server.FetchNewRates(context.Background(), &gen.FetchNewRatesRequest{Currencies: []string{"bitcoin"}})
		if err != nil {
			t.Fatalf("FetchNewRates() error = %v", err)
		}
		if len(response.GetRates()) != 1 {
			t.Fatalf("response rates = %d, want 1", len(response.GetRates()))
		}
		got := response.GetRates()[0]
		if got.GetCurrency() != "bitcoin" || got.GetPrice() != 100 || !got.GetFetchedAt().AsTime().Equal(fetchedAt) {
			t.Fatalf("response rate = %#v, want bitcoin at %v", got, fetchedAt)
		}
	})

	t.Run("rejects an empty currency list", func(t *testing.T) {
		executor := &grpcTestExecutor{}
		server, _ := NewServer(executor, nil)
		_, err := server.FetchNewRates(context.Background(), &gen.FetchNewRatesRequest{})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("FetchNewRates() error = %v, want InvalidArgument", err)
		}
		if executor.calls != 0 {
			t.Fatalf("executor calls = %d, want zero", executor.calls)
		}
	})

	t.Run("maps executor failures to internal status", func(t *testing.T) {
		executor := &grpcTestExecutor{err: errors.New("upstream unavailable")}
		server, _ := NewServer(executor, nil)
		_, err := server.FetchNewRates(context.Background(), &gen.FetchNewRatesRequest{Currencies: []string{"bitcoin"}})
		if status.Code(err) != codes.Internal {
			t.Fatalf("FetchNewRates() error = %v, want Internal", err)
		}
	})
}
