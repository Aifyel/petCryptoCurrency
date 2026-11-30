package entities

import (
	"errors"
	"testing"
	"time"
)

func TestNewCurrencyRate(t *testing.T) {
	location := time.FixedZone("test", 2*60*60)
	fetchedAt := time.Date(2026, 1, 2, 3, 4, 5, 0, location)

	tests := []struct {
		name         string
		currency     string
		price        float64
		wantErr      bool
		wantCurrency string
	}{
		{name: "valid rate", currency: "bitcoin", price: 123.45, wantCurrency: "bitcoin"},
		{name: "zero price is valid", currency: "bitcoin", price: 0, wantCurrency: "bitcoin"},
		{name: "empty currency", price: 1, wantErr: true},
		{name: "negative price", currency: "bitcoin", price: -1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rate, err := NewCurrencyRate(tt.currency, tt.price, fetchedAt)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidParams) {
					t.Fatalf("NewCurrencyRate() error = %v, want ErrInvalidParams", err)
				}
				if rate != nil {
					t.Fatalf("NewCurrencyRate() rate = %#v, want nil", rate)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewCurrencyRate() error = %v", err)
			}
			if rate.Currency != tt.wantCurrency || rate.Price != tt.price {
				t.Fatalf("NewCurrencyRate() = %#v, want currency %q and price %v", rate, tt.wantCurrency, tt.price)
			}
			if rate.FetchedAt.Location() != UTCPlus3 || !rate.FetchedAt.Equal(fetchedAt) {
				t.Fatalf("FetchedAt = %v, want %v in UTC+3", rate.FetchedAt, fetchedAt.In(UTCPlus3))
			}
		})
	}
}
