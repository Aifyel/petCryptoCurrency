package config

import (
	"testing"
	"time"
)

func TestLoadReadsEnvironment(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://test/db")
	t.Setenv("COINGECKO_URL", "https://example.test/prices")
	t.Setenv("COINGECKO_INTERVAL", "250ms")
	t.Setenv("GRPC_PORT", ":50052")
	t.Setenv("KAFKA_BROKERS", "localhost:9093")
	t.Setenv("KAFKA_GROUP_ID", "test-group")
	t.Setenv("GRPC_SERVER_ADDRESS", "localhost:50052")
	t.Setenv("HTTP_PORT", ":8081")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DatabaseURL != "postgres://test/db" || cfg.CoingeckoURL != "https://example.test/prices" {
		t.Fatalf("database/coingecko config = %q/%q", cfg.DatabaseURL, cfg.CoingeckoURL)
	}
	if cfg.CoingeckoInterval != 250*time.Millisecond {
		t.Fatalf("CoingeckoInterval = %v, want 250ms", cfg.CoingeckoInterval)
	}
	if cfg.GRPCPort != ":50052" || cfg.KafkaGroupID != "test-group" || cfg.GRPCServerAddress != "localhost:50052" || cfg.HTTPPort != ":8081" {
		t.Fatalf("service config fields do not match environment: %#v", cfg)
	}
	if len(cfg.KafkaBrokers) != 1 || cfg.KafkaBrokers[0] != "localhost:9093" {
		t.Fatalf("KafkaBrokers = %v, want [localhost:9093]", cfg.KafkaBrokers)
	}
}
