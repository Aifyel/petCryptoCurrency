package grpc

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/Aifyel/petCryptoCurrency/deploy/proto/gen"
	"github.com/Aifyel/petCryptoCurrency/internal/entities"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type grpcClientTestServer struct {
	gen.UnimplementedFetcherServiceServer
	response *gen.FetchNewRatesResponse
	err      error
}

func (s *grpcClientTestServer) FetchNewRates(context.Context, *gen.FetchNewRatesRequest) (*gen.FetchNewRatesResponse, error) {
	return s.response, s.err
}

func newTestGRPCClient(t *testing.T, handler *grpcClientTestServer) *Client {
	t.Helper()
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
	gen.RegisterFetcherServiceServer(server, handler)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() {
		server.Stop()
		_ = listener.Close()
	})

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("dial in-memory gRPC server: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	client, err := NewClient(conn, zap.NewNop())
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	return client
}

func TestNewClientRejectsNilConnection(t *testing.T) {
	client, err := NewClient(nil, nil)
	if !errors.Is(err, entities.ErrInvalidParams) {
		t.Fatalf("NewClient() error = %v, want ErrInvalidParams", err)
	}
	if client != nil {
		t.Fatalf("NewClient() client = %#v, want nil", client)
	}
}

func TestClientFetch(t *testing.T) {
	fetchedAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("test", 2*60*60))
	t.Run("converts response rates to entities", func(t *testing.T) {
		client := newTestGRPCClient(t, &grpcClientTestServer{response: &gen.FetchNewRatesResponse{Rates: []*gen.CurrencyRate{{
			Currency: "bitcoin", Price: 100, FetchedAt: timestamppb.New(fetchedAt),
		}}}})

		rates, err := client.Fetch(context.Background(), []string{"bitcoin"})
		if err != nil {
			t.Fatalf("Fetch() error = %v", err)
		}
		if len(rates) != 1 || rates[0].Currency != "bitcoin" || rates[0].Price != 100 || !rates[0].FetchedAt.Equal(fetchedAt) || rates[0].FetchedAt.Location() != entities.UTCPlus3 {
			t.Fatalf("Fetch() rates = %#v, want bitcoin at %v UTC+3", rates, fetchedAt.In(entities.UTCPlus3))
		}
	})

	t.Run("wraps remote failures", func(t *testing.T) {
		client := newTestGRPCClient(t, &grpcClientTestServer{err: status.Error(codes.Unavailable, "offline")})
		_, err := client.Fetch(context.Background(), []string{"bitcoin"})
		if !errors.Is(err, entities.ErrClientFailure) {
			t.Fatalf("Fetch() error = %v, want ErrClientFailure", err)
		}
	})
}
