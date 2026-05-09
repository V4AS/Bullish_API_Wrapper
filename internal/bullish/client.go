package bullish

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"bullish-api/internal/config"
)

type Client struct {
	baseURL            string
	keyType            string
	publicKey          string
	secret             string
	privateKeyPEM      string
	userID             string
	rateLimitToken     string
	httpClient         *http.Client
	nonce              *NonceManager
	nonceWindowEnabled bool
	logger             *log.Logger

	mu             sync.Mutex
	session        *Session
	accountMu      sync.Mutex
	primaryAccount *TradingAccount
}

func NewClient(cfg config.Config, logger *log.Logger) *Client {
	// Force IPv4 for outbound Bullish API requests (Bullish rejects IPv6 source IPs).
	dialer := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if network == "tcp" {
				network = "tcp4"
			}
			return dialer.DialContext(ctx, network, addr)
		},
	}
	return &Client{
		baseURL:            strings.TrimRight(cfg.BaseURL, "/"),
		keyType:            strings.ToUpper(cfg.KeyType),
		publicKey:          cfg.PublicKey,
		secret:             cfg.Secret,
		privateKeyPEM:      cfg.PrivateKeyPEM,
		userID:             cfg.UserID,
		rateLimitToken:     cfg.RateLimitToken,
		httpClient:         &http.Client{Transport: transport, Timeout: cfg.Timeout},
		nonce:              NewNonceManager(cfg.NonceStart),
		nonceWindowEnabled: cfg.NonceWindowEnabled,
		logger:             logger,
	}
}

// CreateOrder sends a V3CreateOrder to POST /v2/orders (flat body, signed).
func (c *Client) CreateOrder(ctx context.Context, body map[string]any) (*CreateOrderResponse, error) {
	if err := c.ensureSession(ctx); err != nil {
		return nil, err
	}
	var resp CreateOrderResponse
	if err := c.signedPost(ctx, "/v2/orders", body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CancelOrder sends a V3CancelOrder to POST /v2/command.
func (c *Client) CancelOrder(ctx context.Context, body map[string]any) (*CommandResponse, error) {
	if err := c.ensureSession(ctx); err != nil {
		return nil, err
	}
	var resp CommandResponse
	if err := c.signedPost(ctx, "/v2/command", body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CancelAllOrders sends a V1CancelAllOrders to POST /v2/command.
func (c *Client) CancelAllOrders(ctx context.Context, tradingAccountID string) (*CommandResponse, error) {
	body := map[string]any{
		"commandType":      "V1CancelAllOrders",
		"tradingAccountId": tradingAccountID,
	}
	return c.CancelOrder(ctx, body)
}

// CancelAllOrdersByMarket sends a V1CancelAllOrdersByMarket to POST /v2/command.
func (c *Client) CancelAllOrdersByMarket(ctx context.Context, symbol, tradingAccountID string) (*CommandResponse, error) {
	body := map[string]any{
		"commandType":      "V1CancelAllOrdersByMarket",
		"symbol":           symbol,
		"tradingAccountId": tradingAccountID,
	}
	return c.CancelOrder(ctx, body)
}

// GetOrders fetches orders from GET /v2/orders with query params.
func (c *Client) GetOrders(ctx context.Context, params url.Values) ([]Order, error) {
	path := "/v2/orders"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}
	var resp []Order
	if err := c.get(ctx, path, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetOrderByID fetches a single order from GET /v2/orders/{orderId}.
func (c *Client) GetOrderByID(ctx context.Context, orderID, tradingAccountID string) (*Order, error) {
	path := fmt.Sprintf("/v2/orders/%s?tradingAccountId=%s",
		url.PathEscape(orderID), url.QueryEscape(tradingAccountID))
	var resp Order
	if err := c.get(ctx, path, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetHistoricalOrders fetches from GET /v2/history/orders.
func (c *Client) GetHistoricalOrders(ctx context.Context, params url.Values) ([]Order, error) {
	path := "/v2/history/orders"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}
	var resp []Order
	if err := c.get(ctx, path, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetMarkets fetches from GET /v1/markets.
func (c *Client) GetMarkets(ctx context.Context, symbol string) ([]map[string]any, error) {
	path := "/v1/markets"
	if symbol != "" {
		path += "/" + url.PathEscape(symbol)
	}
	if symbol != "" {
		var resp map[string]any
		if err := c.get(ctx, path, &resp, false); err != nil {
			return nil, err
		}
		return []map[string]any{resp}, nil
	}
	var resp []map[string]any
	if err := c.get(ctx, path, &resp, false); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetAssets fetches from GET /v1/assets.
func (c *Client) GetAssets(ctx context.Context, symbol string) ([]map[string]any, error) {
	path := "/v1/assets"
	if symbol != "" {
		path += "/" + url.PathEscape(symbol)
	}
	if symbol != "" {
		var resp map[string]any
		if err := c.get(ctx, path, &resp, false); err != nil {
			return nil, err
		}
		return []map[string]any{resp}, nil
	}
	var resp []map[string]any
	if err := c.get(ctx, path, &resp, false); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetTradingAccounts fetches from GET /v1/accounts/trading-accounts.
func (c *Client) GetTradingAccounts(ctx context.Context) ([]TradingAccount, error) {
	var resp []TradingAccount
	if err := c.get(ctx, "/v1/accounts/trading-accounts", &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetPrimaryTradingAccount returns (and caches) the primary trading account.
func (c *Client) GetPrimaryTradingAccount(ctx context.Context) (*TradingAccount, error) {
	c.accountMu.Lock()
	defer c.accountMu.Unlock()

	if c.primaryAccount != nil && c.primaryAccount.TradingAccountID != "" {
		return c.primaryAccount, nil
	}
	accounts, err := c.GetTradingAccounts(ctx)
	if err != nil {
		return nil, err
	}
	if len(accounts) == 0 {
		return nil, errors.New("no trading accounts found")
	}
	c.primaryAccount = &accounts[0]
	return c.primaryAccount, nil
}

// GetAssetAccounts fetches from GET /v1/accounts/asset (official balance endpoint).
func (c *Client) GetAssetAccounts(ctx context.Context, tradingAccountID string) ([]AssetAccount, error) {
	path := "/v1/accounts/asset?tradingAccountId=" + url.QueryEscape(tradingAccountID)
	var resp []AssetAccount
	if err := c.get(ctx, path, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetAssetAccountBySymbol fetches from GET /v1/accounts/asset/{symbol}.
func (c *Client) GetAssetAccountBySymbol(ctx context.Context, symbol, tradingAccountID string) (*AssetAccount, error) {
	path := fmt.Sprintf("/v1/accounts/asset/%s?tradingAccountId=%s",
		url.PathEscape(symbol), url.QueryEscape(tradingAccountID))
	var resp AssetAccount
	if err := c.get(ctx, path, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetDerivativesPositions fetches from GET /v1/derivatives-positions.
func (c *Client) GetDerivativesPositions(ctx context.Context, params url.Values) ([]DerivativesPosition, error) {
	path := "/v1/derivatives-positions"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}
	var resp []DerivativesPosition
	if err := c.get(ctx, path, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetTradingAccountByID fetches from GET /v1/accounts/trading-accounts/{id}.
func (c *Client) GetTradingAccountByID(ctx context.Context, tradingAccountID string) (*TradingAccount, error) {
	path := "/v1/accounts/trading-accounts/" + url.PathEscape(tradingAccountID)
	var resp TradingAccount
	if err := c.get(ctx, path, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetTrades fetches from GET /v1/trades.
func (c *Client) GetTrades(ctx context.Context, params url.Values) ([]Trade, error) {
	path := "/v1/trades"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}
	var resp []Trade
	if err := c.get(ctx, path, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// --- authentication ---

func (c *Client) ensureSession(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.session != nil && c.session.Token != "" && time.Now().Unix() < c.session.ExpiresAt-60 {
		return nil
	}

	switch c.keyType {
	case "HMAC":
		return c.loginHMAC(ctx)
	case "ECDSA":
		return c.loginECDSA(ctx)
	default:
		return errors.New("bullish: missing or invalid BULLISH_KEY_TYPE (HMAC or ECDSA)")
	}
}

func (c *Client) loginHMAC(ctx context.Context) error {
	if c.publicKey == "" || c.secret == "" {
		return errors.New("bullish: missing HMAC credentials")
	}
	timestamp := fmt.Sprintf("%d", time.Now().UnixMilli())
	nonce := fmt.Sprintf("%d", c.nonce.Next())
	path := "/v1/users/hmac/login"

	// Official login signing: HMAC-SHA256(timestamp + nonce + "GET" + "/trading-api" + path, secret)
	message := timestamp + nonce + http.MethodGet + "/trading-api" + path
	signature, err := SignHMACLogin(message, []byte(c.secret))
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("BX-TIMESTAMP", timestamp)
	req.Header.Set("BX-NONCE", nonce)
	req.Header.Set("BX-PUBLIC-KEY", c.publicKey)
	req.Header.Set("BX-SIGNATURE", signature)
	if c.rateLimitToken != "" {
		req.Header.Set("BX-RATELIMIT-TOKEN", c.rateLimitToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return c.decodeError(resp)
	}

	var payload struct {
		Authorizer string `json:"authorizer"`
		Token      string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return err
	}
	if payload.Token == "" {
		return errors.New("bullish: empty jwt token")
	}
	c.session = &Session{
		Token:      payload.Token,
		Authorizer: payload.Authorizer,
		ExpiresAt:  time.Now().Unix() + 24*60*60,
	}
	return nil
}

func (c *Client) loginECDSA(ctx context.Context) error {
	if c.publicKey == "" || c.privateKeyPEM == "" || c.userID == "" {
		return errors.New("bullish: missing ECDSA credentials")
	}
	loginPayload := map[string]any{
		"userId":         c.userID,
		"nonce":          time.Now().Unix(),
		"expirationTime": time.Now().Add(5 * time.Minute).Unix(),
		"biometricsUsed": false,
		"sessionKey":     nil,
	}
	loginPayloadJSON, err := json.Marshal(loginPayload)
	if err != nil {
		return err
	}
	signature, err := SignECDSA(string(loginPayloadJSON), []byte(c.privateKeyPEM))
	if err != nil {
		return err
	}
	body := map[string]any{
		"publicKey":    c.publicKey,
		"signature":    signature,
		"loginPayload": loginPayload,
	}
	path := "/v2/users/login"
	var payload struct {
		Authorizer string `json:"authorizer"`
		Token      string `json:"token"`
	}
	if err := c.post(ctx, path, body, &payload, false); err != nil {
		return err
	}
	if payload.Token == "" {
		return errors.New("bullish: empty jwt token")
	}
	c.session = &Session{
		Token:      payload.Token,
		Authorizer: payload.Authorizer,
		ExpiresAt:  time.Now().Unix() + 24*60*60,
	}
	return nil
}

// --- signed POST for orders/commands (V3 signing format) ---

func (c *Client) signedPost(ctx context.Context, path string, payload any, out any) error {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	timestamp := fmt.Sprintf("%d", time.Now().UnixMilli())
	nonce := fmt.Sprintf("%d", c.nonce.Next())

	// Signing format: timestamp + nonce + "POST" + "/trading-api" + path + bodyString
	sigPayload := timestamp + nonce + http.MethodPost + "/trading-api" + path + string(bodyBytes)

	var signature string
	switch c.keyType {
	case "HMAC":
		signature, err = SignHMACPayload(sigPayload, []byte(c.secret))
	case "ECDSA":
		signature, err = SignECDSA(sigPayload, []byte(c.privateKeyPEM))
	default:
		return errors.New("bullish: invalid key type for signing")
	}
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.session.Token)
	req.Header.Set("BX-TIMESTAMP", timestamp)
	req.Header.Set("BX-NONCE", nonce)
	req.Header.Set("BX-SIGNATURE", signature)
	if c.nonceWindowEnabled {
		req.Header.Set("BX-NONCE-WINDOW-ENABLED", "true")
	}
	if c.rateLimitToken != "" {
		req.Header.Set("BX-RATELIMIT-TOKEN", c.rateLimitToken)
	}

	return c.do(req, bodyBytes, out)
}

// --- HTTP helpers ---

func (c *Client) get(ctx context.Context, path string, out any, auth bool) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	if auth {
		if err := c.ensureSession(ctx); err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.session.Token)
	}
	if c.rateLimitToken != "" {
		req.Header.Set("BX-RATELIMIT-TOKEN", c.rateLimitToken)
	}
	return c.do(req, nil, out)
}

func (c *Client) post(ctx context.Context, path string, payload any, out any, auth bool) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if auth {
		if err := c.ensureSession(ctx); err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.session.Token)
	}
	if c.rateLimitToken != "" {
		req.Header.Set("BX-RATELIMIT-TOKEN", c.rateLimitToken)
	}
	return c.do(req, body, out)
}

func (c *Client) do(req *http.Request, body []byte, out any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return c.decodeError(resp)
	}
	if out == nil {
		io.Copy(io.Discard, resp.Body)
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) decodeError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)
	var parsed struct {
		ErrorCode     int64  `json:"errorCode"`
		ErrorCodeName string `json:"errorCodeName"`
		Message       string `json:"message"`
	}
	_ = json.Unmarshal(body, &parsed)
	msg := parsed.Message
	if msg == "" {
		msg = strings.TrimSpace(string(body))
	}
	return &APIError{
		StatusCode: resp.StatusCode,
		Code:       parsed.ErrorCode,
		CodeName:   parsed.ErrorCodeName,
		Message:    msg,
	}
}

// ResolveTradingAccountID returns the configured account ID or fetches the primary one.
func (c *Client) ResolveTradingAccountID(ctx context.Context, configuredID string) (string, error) {
	if configuredID != "" {
		return configuredID, nil
	}
	account, err := c.GetPrimaryTradingAccount(ctx)
	if err != nil {
		return "", err
	}
	return account.TradingAccountID, nil
}
