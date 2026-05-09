package bullish

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"

	"bullish-api/internal/config"
)

func TestIntegrationMarkets(t *testing.T) {
	if os.Getenv("BULLISH_INTEGRATION") != "1" {
		t.Skip("set BULLISH_INTEGRATION=1 to run")
	}
	_ = godotenv.Load()
	cfg := config.Load()
	if cfg.BaseURL == "" {
		t.Skip("missing BULLISH_BASE_URL")
	}
	client := NewClient(cfg, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	markets, err := client.GetMarkets(ctx, "")
	if err != nil {
		t.Fatalf("GetMarkets failed: %v", err)
	}
	if len(markets) == 0 {
		t.Fatalf("GetMarkets returned empty list")
	}
}

func TestIntegrationAuth(t *testing.T) {
	if os.Getenv("BULLISH_INTEGRATION") != "1" {
		t.Skip("set BULLISH_INTEGRATION=1 to run")
	}
	_ = godotenv.Load()
	cfg := config.Load()
	if cfg.KeyType == "" || cfg.PublicKey == "" {
		t.Skip("missing auth envs")
	}
	client := NewClient(cfg, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	_, err := client.GetTradingAccounts(ctx)
	if err != nil {
		t.Fatalf("GetTradingAccounts failed: %v", err)
	}
}
