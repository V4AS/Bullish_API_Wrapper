package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"bullish-api/internal/bullish"
)

// --- POST /orders ---

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid json payload", "wrapper", nil)
		return
	}
	if err := validateCreateOrder(req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error(), "wrapper", nil)
		return
	}
	if strings.TrimSpace(req.PositionMode) != "" {
		writeError(w, http.StatusBadRequest, "not_supported", "positionMode is not supported by Bullish spot/margin orders", "bullish", nil)
		return
	}
	if req.ReduceOnly {
		writeError(w, http.StatusBadRequest, "not_supported", "reduceOnly is not supported by Bullish spot/margin orders", "bullish", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	tradingAccountID, err := s.client.ResolveTradingAccountID(ctx, s.cfg.TradingAccountID)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	command := map[string]any{
		"commandType":      "V3CreateOrder",
		"symbol":           strings.ToUpper(req.Symbol),
		"type":             mapOrderType(req.Type),
		"side":             strings.ToUpper(req.Side),
		"quantity":         req.Quantity,
		"timeInForce":      defaultTimeInForce(req.TimeInForce),
		"tradingAccountId": tradingAccountID,
	}
	if strings.EqualFold(req.Type, "LIMIT") || strings.EqualFold(req.Type, "POST_ONLY") {
		command["price"] = req.Price
	}
	if strings.EqualFold(req.Type, "STOP_LIMIT") {
		command["price"] = req.Price
		if req.StopPrice != "" {
			command["stopPrice"] = req.StopPrice
		}
	}
	if req.AllowBorrow != nil {
		command["allowBorrow"] = *req.AllowBorrow
	} else {
		command["allowBorrow"] = s.cfg.AllowBorrow
	}
	if req.ClientOrderID != "" {
		command["clientOrderId"] = req.ClientOrderID
	} else {
		command["clientOrderId"] = fmt.Sprintf("%d", time.Now().UnixMicro())
	}

	resp, err := s.client.CreateOrder(ctx, command)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: CreateOrderResponseData{
			OrderID:       resp.OrderID,
			ClientOrderID: resp.ClientOrderID,
			Status:        "NEW",
		},
	})
}

// --- DELETE /orders (cancel) ---

func (s *Server) handleCancelOrder(w http.ResponseWriter, r *http.Request) {
	var req CancelOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid json payload", "wrapper", nil)
		return
	}
	if strings.TrimSpace(req.Symbol) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "symbol is required", "wrapper", nil)
		return
	}
	if strings.TrimSpace(req.OrderID) == "" && strings.TrimSpace(req.ClientOrderID) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "orderId or clientOrderId is required", "wrapper", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	tradingAccountID, err := s.client.ResolveTradingAccountID(ctx, s.cfg.TradingAccountID)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	command := map[string]any{
		"commandType":      "V3CancelOrder",
		"symbol":           strings.ToUpper(req.Symbol),
		"tradingAccountId": tradingAccountID,
	}
	if req.OrderID != "" {
		command["orderId"] = req.OrderID
	}
	if req.ClientOrderID != "" {
		command["clientOrderId"] = req.ClientOrderID
	}

	resp, err := s.client.CancelOrder(ctx, command)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    resp,
	})
}

// --- DELETE /orders/all (cancel all) ---

func (s *Server) handleCancelAllOrders(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	tradingAccountID, err := s.client.ResolveTradingAccountID(ctx, s.cfg.TradingAccountID)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	symbol := strings.TrimSpace(r.URL.Query().Get("symbol"))
	var resp *bullish.CommandResponse
	if symbol != "" {
		resp, err = s.client.CancelAllOrdersByMarket(ctx, strings.ToUpper(symbol), tradingAccountID)
	} else {
		resp, err = s.client.CancelAllOrders(ctx, tradingAccountID)
	}
	if err != nil {
		writeBullishError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    resp,
	})
}

// --- GET /orders ---

func (s *Server) handleGetOrders(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	tradingAccountID, err := s.client.ResolveTradingAccountID(ctx, s.cfg.TradingAccountID)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	acctCh := make(chan *bullish.TradingAccount, 1)
	go func() {
		acct, _ := s.client.GetTradingAccountByID(ctx, tradingAccountID)
		acctCh <- acct
	}()

	params := url.Values{}
	params.Set("tradingAccountId", tradingAccountID)
	for _, key := range []string{"symbol", "side", "status", "clientOrderId", "_pageSize", "_nextPage", "_previousPage"} {
		if v := r.URL.Query().Get(key); v != "" {
			params.Set(key, v)
		}
	}

	orders, err := s.client.GetOrders(ctx, params)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	result := make([]OrderData, 0, len(orders))
	for _, o := range orders {
		result = append(result, mapOrder(o))
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    result,
	})
}

// --- GET /orders/{id} ---

func (s *Server) handleGetOrderByID(w http.ResponseWriter, r *http.Request) {
	orderID := strings.TrimPrefix(r.URL.Path, s.orderByIDPrefix)
	if strings.TrimSpace(orderID) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "orderId is required in path", "wrapper", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	tradingAccountID, err := s.client.ResolveTradingAccountID(ctx, s.cfg.TradingAccountID)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	order, err := s.client.GetOrderByID(ctx, orderID, tradingAccountID)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    mapOrder(*order),
	})
}

// --- orders router ---

func (s *Server) handleOrders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleGetOrders(w, r)
	case http.MethodPost:
		s.handleCreateOrder(w, r)
	case http.MethodDelete:
		s.handleCancelOrder(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "GET, POST, or DELETE supported", "wrapper", nil)
	}
}

func (s *Server) handleOrdersAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only DELETE is supported", "wrapper", nil)
		return
	}
	s.handleCancelAllOrders(w, r)
}

// --- GET /positions ---

func (s *Server) handlePositions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET is supported", "wrapper", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	tradingAccountID, err := s.client.ResolveTradingAccountID(ctx, s.cfg.TradingAccountID)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	params := url.Values{}
	params.Set("tradingAccountId", tradingAccountID)
	if sym := r.URL.Query().Get("symbol"); sym != "" {
		params.Set("symbol", sym)
	}

	positions, err := s.client.GetDerivativesPositions(ctx, params)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	acct, _ := s.client.GetTradingAccountByID(ctx, tradingAccountID)
	leverage := "0"
	if acct != nil && strings.TrimSpace(acct.MaxInitialLeverage) != "" {
		leverage = acct.MaxInitialLeverage
	}

	result := make([]Position, 0, len(positions))
	for _, p := range positions {
		entryPrice := divideStrings(p.EntryNotional, p.Quantity, 8)
		markPrice := divideStrings(p.Notional, p.Quantity, 8)
		result = append(result, Position{
			Symbol:        p.Symbol,
			PositionSide:  mapPositionSide(p.Side),
			PositionAmt:   p.Quantity,
			EntryPrice:    fallbackString(entryPrice, "0"),
			MarkPrice:     fallbackString(markPrice, "0"),
			UnrealizedPnl: fallbackString(p.MtmPnl, "0"),
			Leverage:      leverage,
			MarginMode:    "CROSS",
		})
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    result,
	})
}

// --- GET /instruments ---

func (s *Server) handleInstruments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET is supported", "wrapper", nil)
		return
	}
	symbol := strings.TrimSpace(r.URL.Query().Get("symbol"))
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	markets, err := s.client.GetMarkets(ctx, symbol)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	assetPrecision := map[string]int{}
	needsAssets := false
	for _, m := range markets {
		if firstInt(m, "basePrecision", "base_precision") == 0 || firstInt(m, "quotePrecision", "quote_precision") == 0 {
			needsAssets = true
			break
		}
	}
	if needsAssets {
		assets, err := s.client.GetAssets(ctx, "")
		if err == nil {
			for _, a := range assets {
				assetSymbol := firstString(a, "symbol", "assetSymbol", "asset")
				if assetSymbol == "" {
					continue
				}
				precision := firstInt(a, "precision", "assetPrecision", "decimals")
				if precision > 0 {
					assetPrecision[assetSymbol] = precision
				}
			}
		}
	}

	instruments := make([]Instrument, 0, len(markets))
	for _, m := range markets {
		inst := Instrument{
			Symbol:      getString(m, "symbol"),
			MinQty:      firstString(m, "minOrderSize", "minQty", "minQuantity"),
			QtyStep:     firstString(m, "quantityIncrement", "qtyStep", "minQuantityIncrement"),
			TickSize:    firstString(m, "priceIncrement", "tickSize"),
			MinNotional: firstString(m, "minNotional"),
		}
		maxLev := firstString(m, "maxLeverage", "max_leverage")
		if maxLev == "" {
			if v := firstInt(m, "maxLeverage", "max_leverage"); v > 0 {
				maxLev = fmt.Sprintf("%d", v)
			}
		}
		inst.MaxLeverage = maxLev
		inst.Precision.Base = firstInt(m, "basePrecision", "base_precision")
		inst.Precision.Quote = firstInt(m, "quotePrecision", "quote_precision")
		if inst.Precision.Base == 0 || inst.Precision.Quote == 0 {
			baseSymbol := firstString(m, "baseAssetSymbol", "baseAsset", "baseSymbol")
			quoteSymbol := firstString(m, "quoteAssetSymbol", "quoteAsset", "quoteSymbol")
			if inst.Precision.Base == 0 && baseSymbol != "" {
				inst.Precision.Base = assetPrecision[baseSymbol]
			}
			if inst.Precision.Quote == 0 && quoteSymbol != "" {
				inst.Precision.Quote = assetPrecision[quoteSymbol]
			}
		}
		instruments = append(instruments, inst)
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    instruments,
	})
}

// --- GET /balance ---

func (s *Server) handleBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET is supported", "wrapper", nil)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	tradingAccountID, err := s.client.ResolveTradingAccountID(ctx, s.cfg.TradingAccountID)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	acctCh := make(chan *bullish.TradingAccount, 1)
	go func() {
		acct, _ := s.client.GetTradingAccountByID(ctx, tradingAccountID)
		acctCh <- acct
	}()

	assetAccounts, err := s.client.GetAssetAccounts(ctx, tradingAccountID)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	acct := <-acctCh

	assets := make([]BalanceAsset, 0, len(assetAccounts))
	for _, a := range assetAccounts {
		assets = append(assets, BalanceAsset{
			Asset:            a.AssetSymbol,
			WalletBalance:    sumStrings(a.AvailableQty, a.LockedQty),
			AvailableBalance: a.AvailableQty,
			UnrealizedPnl:    "0",
			LockedBalance:    a.LockedQty,
			BorrowedBalance:  a.BorrowedQty,
		})
	}

	totalCollateral := ""
	totalBorrowed := ""
	if acct != nil {
		totalCollateral = acct.TotalCollateralUSD
		totalBorrowed = acct.TotalBorrowedUSD
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: BalanceResponse{
			TotalEquity:        totalCollateral,
			TotalMarginBalance: totalBorrowed,
			Assets:             assets,
		},
	})
}

// --- GET/POST /leverage (local best-effort) ---

func (s *Server) handleLeverage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET or POST is supported", "wrapper", nil)
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.handleGetLeverage(w, r)
	case http.MethodPost:
		s.handleSetLeverage(w, r)
	}
}

// --- GET/POST /margin-mode (local best-effort) ---

func (s *Server) handleMarginMode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET or POST is supported", "wrapper", nil)
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.handleGetMarginMode(w, r)
	case http.MethodPost:
		s.handleSetMarginMode(w, r)
	}
}

// --- GET/POST /position-mode (local best-effort) ---

func (s *Server) handlePositionMode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET or POST is supported", "wrapper", nil)
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.handleGetPositionMode(w, r)
	case http.MethodPost:
		s.handleSetPositionMode(w, r)
	}
}

// --- leverage helpers ---

func (s *Server) handleGetLeverage(w http.ResponseWriter, r *http.Request) {
	symbol := strings.TrimSpace(r.URL.Query().Get("symbol"))
	if symbol == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "symbol is required", "wrapper", nil)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	tradingAccountID, err := s.client.ResolveTradingAccountID(ctx, s.cfg.TradingAccountID)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	maxLeverage := s.resolveMaxLeverage(ctx, symbol, tradingAccountID)
	leverage := s.getLeverage(symbol)
	if leverage == "" {
		leverage = maxLeverage
	}
	if leverage == "" {
		leverage = "0"
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: LeverageResponse{
			Symbol:      symbol,
			Leverage:    leverage,
			MaxLeverage: fallbackString(maxLeverage, "0"),
		},
	})
}

func (s *Server) handleSetLeverage(w http.ResponseWriter, r *http.Request) {
	var req LeverageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid json payload", "wrapper", nil)
		return
	}
	if err := validateLeverageRequest(req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error(), "wrapper", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	tradingAccountID, err := s.client.ResolveTradingAccountID(ctx, s.cfg.TradingAccountID)
	if err != nil {
		writeBullishError(w, err)
		return
	}
	maxLeverage := s.resolveMaxLeverage(ctx, req.Symbol, tradingAccountID)
	if maxLeverage != "" {
		if cmp, err := compareDecimal(req.Leverage, maxLeverage); err == nil && cmp > 0 {
			writeError(w, http.StatusBadRequest, "invalid_request", "leverage exceeds maxLeverage", "wrapper", map[string]any{
				"maxLeverage": maxLeverage,
			})
			return
		}
	}

	s.setLeverage(req.Symbol, req.Leverage)
	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: LeverageResponse{
			Symbol:      req.Symbol,
			Leverage:    req.Leverage,
			MaxLeverage: fallbackString(maxLeverage, "0"),
		},
	})
}

// --- margin mode helpers ---

func (s *Server) handleGetMarginMode(w http.ResponseWriter, r *http.Request) {
	symbol := strings.TrimSpace(r.URL.Query().Get("symbol"))
	if symbol == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "symbol is required", "wrapper", nil)
		return
	}
	mode := s.getMarginMode(symbol)
	if mode == "" {
		mode = s.defaultMarginMode
	}
	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: MarginModeResponse{
			Symbol:     symbol,
			MarginMode: mode,
		},
	})
}

func (s *Server) handleSetMarginMode(w http.ResponseWriter, r *http.Request) {
	var req MarginModeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid json payload", "wrapper", nil)
		return
	}
	if err := validateMarginModeRequest(req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error(), "wrapper", nil)
		return
	}
	s.setMarginMode(req.Symbol, strings.ToUpper(req.MarginMode))
	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: MarginModeResponse{
			Symbol:     req.Symbol,
			MarginMode: strings.ToUpper(req.MarginMode),
		},
	})
}

// --- position mode helpers ---

func (s *Server) handleGetPositionMode(w http.ResponseWriter, r *http.Request) {
	symbol := strings.TrimSpace(r.URL.Query().Get("symbol"))
	mode := ""
	if symbol == "" {
		mode = s.defaultPositionMode
	} else {
		mode = s.getPositionMode(symbol)
		if mode == "" {
			mode = s.defaultPositionMode
		}
	}
	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: PositionModeResponse{
			Symbol:       symbol,
			PositionMode: mode,
		},
	})
}

func (s *Server) handleSetPositionMode(w http.ResponseWriter, r *http.Request) {
	var req PositionModeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid json payload", "wrapper", nil)
		return
	}
	if err := validatePositionModeRequest(req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error(), "wrapper", nil)
		return
	}
	mode := strings.ToUpper(req.PositionMode)
	if strings.TrimSpace(req.Symbol) == "" {
		s.setDefaultPositionMode(mode)
		writeJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Data: PositionModeResponse{
				Symbol:       "",
				PositionMode: mode,
			},
		})
		return
	}
	s.setPositionMode(req.Symbol, mode)
	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: PositionModeResponse{
			Symbol:       req.Symbol,
			PositionMode: mode,
		},
	})
}

// --- GET /trades ---

func (s *Server) handleTrades(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET is supported", "wrapper", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	tradingAccountID, err := s.client.ResolveTradingAccountID(ctx, s.cfg.TradingAccountID)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	params := url.Values{}
	params.Set("tradingAccountId", tradingAccountID)
	for _, key := range []string{"symbol", "orderId", "side", "_pageSize", "_nextPage", "_previousPage"} {
		if v := r.URL.Query().Get(key); v != "" {
			params.Set(key, v)
		}
	}

	trades, err := s.client.GetTrades(ctx, params)
	if err != nil {
		writeBullishError(w, err)
		return
	}

	result := make([]TradeData, 0, len(trades))
	for _, t := range trades {
		result = append(result, TradeData{
			TradeID:   t.TradeID,
			OrderID:   t.OrderID,
			Symbol:    t.Symbol,
			Side:      t.Side,
			Price:     t.Price,
			Quantity:  t.Quantity,
			Fee:       t.Fee,
			FeeAsset:  t.FeeAsset,
			IsTaker:   t.IsTaker,
			CreatedAt: t.CreatedAtDT,
		})
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    result,
	})
}

// --- GET /health ---

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: map[string]string{
			"status":  "ok",
			"service": "bullish-api",
		},
	})
}

// --- helpers ---

func mapOrder(o bullish.Order) OrderData {
	return OrderData{
		OrderID:          o.OrderID,
		ClientOrderID:    o.ClientOrderID,
		Symbol:           o.Symbol,
		Side:             o.Side,
		Type:             o.Type,
		Price:            o.Price,
		StopPrice:        o.StopPrice,
		Quantity:         o.Quantity,
		QuantityFilled:   o.QuantityFilled,
		AverageFillPrice: o.AverageFillPrice,
		TimeInForce:      o.TimeInForce,
		Status:           o.Status,
		StatusReason:     o.StatusReason,
		CreatedAt:        o.CreatedAtDT,
	}
}

func mapOrderType(value string) string {
	switch strings.ToUpper(value) {
	case "MARKET":
		return "MARKET"
	case "LIMIT":
		return "LIMIT"
	case "STOP_LIMIT":
		return "STOP_LIMIT"
	case "POST_ONLY":
		return "POST_ONLY"
	default:
		return strings.ToUpper(value)
	}
}

func defaultTimeInForce(value string) string {
	switch strings.ToUpper(value) {
	case "IOC", "FOK", "GTC":
		return strings.ToUpper(value)
	default:
		return "GTC"
	}
}

func mapPositionSide(side string) string {
	switch strings.ToUpper(strings.TrimSpace(side)) {
	case "BUY":
		return "LONG"
	case "SELL":
		return "SHORT"
	default:
		return "BOTH"
	}
}

func (s *Server) getLeverage(symbol string) string {
	symbol = normalizeSymbol(symbol)
	s.stateMu.RLock()
	defer s.stateMu.RUnlock()
	return s.leverageBySymbol[symbol]
}

func (s *Server) setLeverage(symbol, leverage string) {
	symbol = normalizeSymbol(symbol)
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	s.leverageBySymbol[symbol] = leverage
}

func (s *Server) getMarginMode(symbol string) string {
	symbol = normalizeSymbol(symbol)
	s.stateMu.RLock()
	defer s.stateMu.RUnlock()
	return s.marginModeBySymbol[symbol]
}

func (s *Server) setMarginMode(symbol, mode string) {
	symbol = normalizeSymbol(symbol)
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	s.marginModeBySymbol[symbol] = mode
}

func (s *Server) getPositionMode(symbol string) string {
	symbol = normalizeSymbol(symbol)
	s.stateMu.RLock()
	defer s.stateMu.RUnlock()
	return s.positionModeBySymbol[symbol]
}

func (s *Server) setPositionMode(symbol, mode string) {
	symbol = normalizeSymbol(symbol)
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	s.positionModeBySymbol[symbol] = mode
}

func (s *Server) setDefaultPositionMode(mode string) {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	s.defaultPositionMode = mode
}

func normalizeSymbol(value string) string {
	return strings.ToUpper(strings.TrimSpace(value))
}

func getString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
	}
	return ""
}

func firstString(m map[string]any, keys ...string) string {
	return getString(m, keys...)
}

func firstInt(m map[string]any, keys ...string) int {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			switch val := v.(type) {
			case float64:
				return int(val)
			case int:
				return val
			case int64:
				return int(val)
			}
		}
	}
	return 0
}

func fallbackString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func (s *Server) resolveMaxLeverage(ctx context.Context, symbol, tradingAccountID string) string {
	symbol = normalizeSymbol(symbol)
	if symbol != "" {
		markets, err := s.client.GetMarkets(ctx, symbol)
		if err == nil && len(markets) > 0 {
			if v := firstString(markets[0], "maxLeverage", "max_leverage"); v != "" {
				return v
			}
			if v := firstInt(markets[0], "maxLeverage", "max_leverage"); v > 0 {
				return fmt.Sprintf("%d", v)
			}
		}
	}
	if tradingAccountID != "" {
		acct, err := s.client.GetTradingAccountByID(ctx, tradingAccountID)
		if err == nil && acct != nil && strings.TrimSpace(acct.MaxInitialLeverage) != "" {
			return acct.MaxInitialLeverage
		}
	}
	return ""
}

func compareDecimal(a, b string) (int, error) {
	ar, ok := new(big.Rat).SetString(strings.TrimSpace(a))
	if !ok {
		return 0, fmt.Errorf("invalid decimal: %s", a)
	}
	br, ok := new(big.Rat).SetString(strings.TrimSpace(b))
	if !ok {
		return 0, fmt.Errorf("invalid decimal: %s", b)
	}
	return ar.Cmp(br), nil
}

func divideStrings(numerator, denominator string, scale int) string {
	numerator = strings.TrimSpace(numerator)
	denominator = strings.TrimSpace(denominator)
	if numerator == "" || denominator == "" {
		return ""
	}
	numRat, ok := new(big.Rat).SetString(numerator)
	if !ok {
		return ""
	}
	denRat, ok := new(big.Rat).SetString(denominator)
	if !ok || denRat.Sign() == 0 {
		return ""
	}
	value := new(big.Rat).Quo(numRat, denRat)
	return trimZeros(value.FloatString(scale))
}

func trimZeros(value string) string {
	if !strings.Contains(value, ".") {
		return value
	}
	value = strings.TrimRight(value, "0")
	value = strings.TrimRight(value, ".")
	return value
}

func writeBullishError(w http.ResponseWriter, err error) {
	var apiErr *bullish.APIError
	if errors.As(err, &apiErr) {
		writeError(w, apiErr.StatusCode, "bullish_error", apiErr.Error(), "bullish", map[string]any{
			"code":     apiErr.Code,
			"codeName": apiErr.CodeName,
		})
		return
	}
	writeError(w, http.StatusBadGateway, "upstream_error", err.Error(), "bullish", nil)
}

func sumStrings(a, b string) string {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == "" && b == "" {
		return "0"
	}
	scale := decimalScale(a)
	if s := decimalScale(b); s > scale {
		scale = s
	}
	ra, ok := new(big.Rat).SetString(a)
	if !ok {
		ra = new(big.Rat)
	}
	rb, ok := new(big.Rat).SetString(b)
	if !ok {
		rb = new(big.Rat)
	}
	sum := new(big.Rat).Add(ra, rb)
	return trimZeros(sum.FloatString(scale))
}

func decimalScale(value string) int {
	if idx := strings.IndexByte(value, '.'); idx >= 0 {
		return len(value) - idx - 1
	}
	return 0
}
