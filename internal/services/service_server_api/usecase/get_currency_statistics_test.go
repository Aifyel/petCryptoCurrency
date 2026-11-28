package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Aifyel/petCryptoCurrency/internal/entities"
)

type statisticsTestRepository struct {
	stats []entities.CurrencyStatistics
	err   error
	calls int
	query []string
}

func (r *statisticsTestRepository) GetStatistics(_ context.Context, currencies []string) ([]entities.CurrencyStatistics, error) {
	r.calls++
	r.query = append([]string(nil), currencies...)
	return r.stats, r.err
}

type statisticsTestClient struct {
	rates []entities.CurrencyRate
	err   error
	calls int
	query []string
}

func (c *statisticsTestClient) Fetch(_ context.Context, currencies []string) ([]entities.CurrencyRate, error) {
	c.calls++
	c.query = append([]string(nil), currencies...)
	return c.rates, c.err
}

func TestNewGetCurrencyStatisticsRejectsNilDependencies(t *testing.T) {
	repo := &statisticsTestRepository{}
	client := &statisticsTestClient{}
	tests := []struct {
		name   string
		repo   Repository
		client FetcherClient
	}{
		{name: "nil client", repo: repo},
		{name: "nil repository", client: client},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, err := NewGetCurrencyStatistics(tt.repo, tt.client)
			if !errors.Is(err, entities.ErrInvalidParams) {
				t.Fatalf("NewGetCurrencyStatistics() error = %v, want ErrInvalidParams", err)
			}
			if service != nil {
				t.Fatalf("NewGetCurrencyStatistics() service = %#v, want nil", service)
			}
		})
	}
}

func TestGetCurrencyStatistics(t *testing.T) {
	known := entities.CurrencyStatistics{Currency: "bitcoin", CurrentPrice: 10, LowestPriceDaily: 8, HighestPriceDaily: 12, ChangeHourPercent: 2}

	t.Run("fills missing currencies from fetcher", func(t *testing.T) {
		repo := &statisticsTestRepository{stats: []entities.CurrencyStatistics{known}}
		client := &statisticsTestClient{rates: []entities.CurrencyRate{{Currency: "ethereum", Price: 20}}}
		service, err := NewGetCurrencyStatistics(repo, client)
		if err != nil {
			t.Fatal(err)
		}

		got, err := service.GetStatistics(context.Background(), []string{"bitcoin", "ethereum"})
		if err != nil {
			t.Fatalf("GetStatistics() error = %v", err)
		}
		want := []entities.CurrencyStatistics{
			known,
			{Currency: "ethereum", CurrentPrice: 20, LowestPriceDaily: 20, HighestPriceDaily: 20},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("GetStatistics() = %#v, want %#v", got, want)
		}
		if repo.calls != 1 || client.calls != 1 || !reflect.DeepEqual(client.query, []string{"ethereum"}) {
			t.Fatalf("repo/client calls/query = %d/%d/%v", repo.calls, client.calls, client.query)
		}
	})

	t.Run("does not fetch when all requested currencies are present", func(t *testing.T) {
		repo := &statisticsTestRepository{stats: []entities.CurrencyStatistics{known}}
		client := &statisticsTestClient{}
		service, _ := NewGetCurrencyStatistics(repo, client)

		got, err := service.GetStatistics(context.Background(), []string{"bitcoin"})
		if err != nil || !reflect.DeepEqual(got, repo.stats) {
			t.Fatalf("GetStatistics() = %#v, %v; want repository result", got, err)
		}
		if client.calls != 0 {
			t.Fatalf("fetcher calls = %d, want zero", client.calls)
		}
	})

	t.Run("rejects an empty currency list", func(t *testing.T) {
		repo := &statisticsTestRepository{}
		client := &statisticsTestClient{}
		service, _ := NewGetCurrencyStatistics(repo, client)

		got, err := service.GetStatistics(context.Background(), nil)
		if !errors.Is(err, entities.ErrInvalidParams) || got != nil {
			t.Fatalf("GetStatistics() = %#v, %v; want nil and ErrInvalidParams", got, err)
		}
		if repo.calls != 0 || client.calls != 0 {
			t.Fatalf("repo/client calls = %d/%d, want zero", repo.calls, client.calls)
		}
	})

	t.Run("reports repository failure without calling fetcher", func(t *testing.T) {
		repo := &statisticsTestRepository{err: errors.New("database unavailable")}
		client := &statisticsTestClient{}
		service, _ := NewGetCurrencyStatistics(repo, client)

		got, err := service.GetStatistics(context.Background(), []string{"bitcoin"})
		if !errors.Is(err, entities.ErrRepositoryFailure) || got != nil {
			t.Fatalf("GetStatistics() = %#v, %v; want nil and ErrRepositoryFailure", got, err)
		}
		if client.calls != 0 {
			t.Fatalf("fetcher calls = %d, want zero", client.calls)
		}
	})

	t.Run("reports fetcher failure", func(t *testing.T) {
		repo := &statisticsTestRepository{}
		client := &statisticsTestClient{err: errors.New("upstream unavailable")}
		service, _ := NewGetCurrencyStatistics(repo, client)

		got, err := service.GetStatistics(context.Background(), []string{"bitcoin"})
		if !errors.Is(err, entities.ErrClientFailure) || got != nil {
			t.Fatalf("GetStatistics() = %#v, %v; want nil and ErrClientFailure", got, err)
		}
	})
}
