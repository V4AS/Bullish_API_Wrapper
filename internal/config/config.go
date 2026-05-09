package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ServerAddr   string
	ServerBase   string
	BaseURL      string
	KeyType      string
	PublicKey    string
	Secret       string
	PrivateKeyPEM string
	UserID       string
	TradingAccountID string
	RateLimitToken string
	AllowBorrow  bool
	NonceStart   uint64
	NonceWindowEnabled bool
	Timeout      time.Duration
}

func Load() Config {
	return Config{
		ServerAddr:        env("SERVER_ADDR", ":8080"),
		ServerBase:        env("SERVER_BASE_PATH", "/api/v1/bullish"),
		BaseURL:           env("BULLISH_BASE_URL", "https://api.exchange.bullish.com/trading-api"),
		KeyType:           strings.ToUpper(env("BULLISH_KEY_TYPE", "")),
		PublicKey:         env("BULLISH_PUBLIC_KEY", ""),
		Secret:            env("BULLISH_SECRET", ""),
		PrivateKeyPEM:     normalizePEM(env("BULLISH_PRIVATE_KEY_PEM", "")),
		UserID:            env("BULLISH_USER_ID", ""),
		TradingAccountID:  env("BULLISH_TRADING_ACCOUNT_ID", ""),
		RateLimitToken:    env("BULLISH_RATE_LIMIT_TOKEN", ""),
		AllowBorrow:       envBool("BULLISH_ALLOW_BORROW", envBool("BULLISH_ALLOW_MARGIN", false)),
		NonceStart:        envUint64("BULLISH_NONCE_START", 0),
		NonceWindowEnabled: envBool("BULLISH_NONCE_WINDOW_ENABLED", false),
		Timeout:           envDuration("BULLISH_TIMEOUT", 15*time.Second),
	}
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envUint64(key string, def uint64) uint64 {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return def
	}
	if v, err := strconv.ParseUint(raw, 10, 64); err == nil {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return def
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return def
	}
	return v
}

func envDuration(key string, def time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return def
	}
	v, err := time.ParseDuration(raw)
	if err != nil {
		return def
	}
	return v
}

func normalizePEM(value string) string {
	if value == "" {
		return value
	}
	return strings.ReplaceAll(value, `\n`, "\n")
}
