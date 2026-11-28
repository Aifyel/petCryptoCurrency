package gin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/Aifyel/petCryptoCurrency/internal/entities"
	"go.uber.org/zap"
)

type httpTestStatisticsService struct {
	stats      []entities.CurrencyStatistics
	err        error
	calls      int
	currencies []string
}

func (s *httpTestStatisticsService) GetStatistics(_ context.Context, currencies []string) ([]entities.CurrencyStatistics, error) {
	s.calls++
	s.currencies = append([]string(nil), currencies...)
	return s.stats, s.err
}

func newTestHTTPServer(t *testing.T, service StatisticsService) *Server {
	t.Helper()
	server, err := NewServer(":0", time.Second, service, zap.NewNop())
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	return server
}

func TestNewServerValidatesArguments(t *testing.T) {
	service := &httpTestStatisticsService{}
	tests := []struct {
		name    string
		address string
		timeout time.Duration
		service StatisticsService
		logger  *zap.Logger
	}{
		{name: "empty address", timeout: time.Second, service: service, logger: zap.NewNop()},
		{name: "non-positive timeout", address: ":8080", service: service, logger: zap.NewNop()},
		{name: "nil service", address: ":8080", timeout: time.Second, logger: zap.NewNop()},
		{name: "nil logger", address: ":8080", timeout: time.Second, service: service},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, err := NewServer(tt.address, tt.timeout, tt.service, tt.logger)
			if !errorsIsInvalidParams(err) {
				t.Fatalf("NewServer() error = %v, want ErrInvalidParams", err)
			}
			if server != nil {
				t.Fatalf("NewServer() server = %#v, want nil", server)
			}
		})
	}
}

func TestGetStats(t *testing.T) {
	stats := []entities.CurrencyStatistics{{Currency: "bitcoin", CurrentPrice: 100}}
	tests := []struct {
		name       string
		query      string
		serviceErr error
		wantStatus int
		wantList   []string
		wantCalls  int
	}{
		{name: "normalizes comma-separated currencies", query: " Bitcoin, ethereum ", wantStatus: http.StatusOK, wantList: []string{"bitcoin", "ethereum"}, wantCalls: 1},
		{name: "empty query is rejected", wantStatus: http.StatusBadRequest},
		{name: "empty item is rejected", query: "bitcoin,,ethereum", wantStatus: http.StatusBadRequest},
		{name: "invalid params map to bad request", query: "bitcoin", serviceErr: fmt.Errorf("wrapped: %w", entities.ErrInvalidParams), wantStatus: http.StatusBadRequest, wantList: []string{"bitcoin"}, wantCalls: 1},
		{name: "upstream errors map to bad gateway", query: "bitcoin", serviceErr: fmt.Errorf("wrapped: %w", entities.ErrClientFailure), wantStatus: http.StatusBadGateway, wantList: []string{"bitcoin"}, wantCalls: 1},
		{name: "internal errors map to server error", query: "bitcoin", serviceErr: fmt.Errorf("database unavailable"), wantStatus: http.StatusInternalServerError, wantList: []string{"bitcoin"}, wantCalls: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &httpTestStatisticsService{stats: stats, err: tt.serviceErr}
			server := newTestHTTPServer(t, service)
			req := httptest.NewRequest(http.MethodGet, "/stats?currencies="+urlQueryEscape(tt.query), nil)
			response := httptest.NewRecorder()
			server.serv.Handler.ServeHTTP(response, req)

			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, tt.wantStatus, response.Body.String())
			}
			if service.calls != tt.wantCalls {
				t.Fatalf("service calls = %d, want %d", service.calls, tt.wantCalls)
			}
			if !reflect.DeepEqual(service.currencies, tt.wantList) {
				t.Fatalf("currencies = %v, want %v", service.currencies, tt.wantList)
			}
			if tt.wantStatus == http.StatusOK {
				var got []entities.CurrencyStatistics
				if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if !reflect.DeepEqual(got, stats) {
					t.Fatalf("response stats = %#v, want %#v", got, stats)
				}
			}
		})
	}
}

func errorsIsInvalidParams(err error) bool {
	return err != nil && errors.Is(err, entities.ErrInvalidParams)
}

func urlQueryEscape(value string) string {
	return url.QueryEscape(value)
}
