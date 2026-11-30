package coingecko

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Aifyel/petCryptoCurrency/internal/entities"
)

func TestNewClientValidatesArguments(t *testing.T) {
	tests := []struct {
		name     string
		baseURL  string
		interval time.Duration
	}{
		{name: "empty url", interval: time.Second},
		{name: "whitespace url", baseURL: "  ", interval: time.Second},
		{name: "zero interval", baseURL: "https://example.test", interval: 0},
		{name: "negative interval", baseURL: "https://example.test", interval: -time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.baseURL, tt.interval, nil)
			if !errors.Is(err, entities.ErrInvalidParams) {
				t.Fatalf("NewClient() error = %v, want ErrInvalidParams", err)
			}
			if client != nil {
				t.Fatalf("NewClient() client = %#v, want nil", client)
			}
		})
	}
}

func TestClientFetch(t *testing.T) {
	t.Run("builds query and returns valid USD rates", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("ids") != "bitcoin,ethereum" || r.URL.Query().Get("vs_currencies") != "usd" {
				t.Errorf("query = %v, want ids and USD parameters", r.URL.Query())
			}
			if r.URL.Query().Get("source") != "test" {
				t.Errorf("existing query parameter was lost: %v", r.URL.Query())
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"bitcoin":{"usd":100},"ethereum":{"usd":20},"no-usd":{"eur":4},"negative":{"usd":-1}}`))
		}))
		defer server.Close()

		client, err := NewClient(server.URL+"?source=test", time.Nanosecond, nil)
		if err != nil {
			t.Fatal(err)
		}
		got, err := client.Fetch(context.Background(), []string{"bitcoin", "ethereum"})
		if err != nil {
			t.Fatalf("Fetch() error = %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("Fetch() returned %d rates, want 2", len(got))
		}
		gotByCurrency := make(map[string]entities.CurrencyRate, len(got))
		for _, rate := range got {
			gotByCurrency[rate.Currency] = rate
			if rate.FetchedAt.Location() != entities.UTCPlus3 {
				t.Errorf("FetchedAt location = %v, want UTC+3", rate.FetchedAt.Location())
			}
		}
		if gotByCurrency["bitcoin"].Price != 100 || gotByCurrency["ethereum"].Price != 20 {
			t.Fatalf("rates = %#v, want bitcoin=100 and ethereum=20", gotByCurrency)
		}
	})

	t.Run("maps non-success status to client failure", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
		}))
		defer server.Close()
		client, _ := NewClient(server.URL, time.Nanosecond, nil)

		_, err := client.Fetch(context.Background(), []string{"bitcoin"})
		if !errors.Is(err, entities.ErrClientFailure) {
			t.Fatalf("Fetch() error = %v, want ErrClientFailure", err)
		}
	})

	t.Run("maps malformed response to client failure", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("not-json"))
		}))
		defer server.Close()
		client, _ := NewClient(server.URL, time.Nanosecond, nil)

		_, err := client.Fetch(context.Background(), []string{"bitcoin"})
		if !errors.Is(err, entities.ErrClientFailure) {
			t.Fatalf("Fetch() error = %v, want ErrClientFailure", err)
		}
	})
}
