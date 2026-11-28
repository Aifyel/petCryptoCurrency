package entities

import (
	"errors"
	"testing"
)

func TestNewCurrencyStatistics(t *testing.T) {
	tests := []struct {
		name     string
		currency string
		current  float64
		lowest   float64
		highest  float64
		change   float64
		wantErr  bool
	}{
		{name: "valid statistics", currency: "bitcoin", current: 10, lowest: 8, highest: 12, change: 5},
		{name: "zero prices are valid", currency: "bitcoin"},
		{name: "negative change is valid", currency: "bitcoin", current: 10, lowest: 8, highest: 12, change: -2},
		{name: "empty currency", current: 1, wantErr: true},
		{name: "negative current price", currency: "bitcoin", current: -1, wantErr: true},
		{name: "negative lowest price", currency: "bitcoin", lowest: -1, wantErr: true},
		{name: "negative highest price", currency: "bitcoin", highest: -1, wantErr: true},
		{name: "lowest exceeds highest", currency: "bitcoin", lowest: 2, highest: 1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats, err := NewCurrencyStatistics(tt.currency, tt.current, tt.lowest, tt.highest, tt.change)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidParams) {
					t.Fatalf("NewCurrencyStatistics() error = %v, want ErrInvalidParams", err)
				}
				if stats != nil {
					t.Fatalf("NewCurrencyStatistics() stats = %#v, want nil", stats)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewCurrencyStatistics() error = %v", err)
			}
			if stats.Currency != tt.currency || stats.CurrentPrice != tt.current || stats.LowestPriceDaily != tt.lowest || stats.HighestPriceDaily != tt.highest || stats.ChangeHourPercent != tt.change {
				t.Fatalf("NewCurrencyStatistics() = %#v, does not preserve supplied values", stats)
			}
		})
	}
}
