package httpapi

// --- standard wrapper ---

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

type APIError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Source  string      `json:"source,omitempty"`
	Details interface{} `json:"details,omitempty"`
}

// --- create order ---

type CreateOrderRequest struct {
	Symbol        string `json:"symbol"`
	Side          string `json:"side"`
	Type          string `json:"type"`
	Quantity      string `json:"quantity"`
	Price         string `json:"price,omitempty"`
	StopPrice     string `json:"stopPrice,omitempty"`
	TimeInForce   string `json:"timeInForce,omitempty"`
	ClientOrderID string `json:"clientOrderId,omitempty"`
	AllowBorrow   *bool  `json:"allowBorrow,omitempty"`
	PositionMode  string `json:"positionMode,omitempty"`
	ReduceOnly    bool   `json:"reduceOnly,omitempty"`
}

type CreateOrderResponseData struct {
	OrderID       string `json:"orderId"`
	ClientOrderID string `json:"clientOrderId,omitempty"`
	Status        string `json:"status,omitempty"`
}

// --- cancel order ---

type CancelOrderRequest struct {
	Symbol        string `json:"symbol"`
	OrderID       string `json:"orderId,omitempty"`
	ClientOrderID string `json:"clientOrderId,omitempty"`
}

type CancelAllRequest struct {
	Symbol string `json:"symbol,omitempty"`
}

// --- instruments ---

type Instrument struct {
	Symbol      string `json:"symbol"`
	MinQty      string `json:"minQty"`
	QtyStep     string `json:"qtyStep"`
	TickSize    string `json:"tickSize"`
	MaxLeverage string `json:"maxLeverage"`
	MinNotional string `json:"minNotional"`
	Precision   struct {
		Base  int `json:"base"`
		Quote int `json:"quote"`
	} `json:"precision"`
}

// --- balance ---

type BalanceResponse struct {
	TotalEquity        string         `json:"totalEquity"`
	TotalMarginBalance string         `json:"totalMarginBalance"`
	Assets             []BalanceAsset `json:"assets"`
}

type BalanceAsset struct {
	Asset            string `json:"asset"`
	WalletBalance    string `json:"walletBalance"`
	AvailableBalance string `json:"availableBalance"`
	UnrealizedPnl    string `json:"unrealizedPnl"`
	LockedBalance    string `json:"lockedBalance,omitempty"`
	BorrowedBalance  string `json:"borrowedBalance,omitempty"`
}

// --- positions (derivatives) ---

type Position struct {
	Symbol        string `json:"symbol"`
	PositionSide  string `json:"positionSide"`
	PositionAmt   string `json:"positionAmt"`
	EntryPrice    string `json:"entryPrice"`
	MarkPrice     string `json:"markPrice"`
	UnrealizedPnl string `json:"unrealizedPnl"`
	Leverage      string `json:"leverage"`
	MarginMode    string `json:"marginMode"`
}

// --- orders ---

type OrderData struct {
	OrderID          string  `json:"orderId"`
	ClientOrderID    string  `json:"clientOrderId"`
	Symbol           string  `json:"symbol"`
	Side             string  `json:"side"`
	Type             string  `json:"type"`
	Price            *string `json:"price"`
	StopPrice        *string `json:"stopPrice"`
	Quantity         string  `json:"quantity"`
	QuantityFilled   string  `json:"quantityFilled"`
	AverageFillPrice *string `json:"averageFillPrice"`
	TimeInForce      string  `json:"timeInForce"`
	Status           string  `json:"status"`
	StatusReason     string  `json:"statusReason"`
	CreatedAt        string  `json:"createdAt"`
}

// --- trades ---

type TradeData struct {
	TradeID   string `json:"tradeId"`
	OrderID   string `json:"orderId"`
	Symbol    string `json:"symbol"`
	Side      string `json:"side"`
	Price     string `json:"price"`
	Quantity  string `json:"quantity"`
	Fee       string `json:"fee"`
	FeeAsset  string `json:"feeAsset"`
	IsTaker   bool   `json:"isTaker"`
	CreatedAt string `json:"createdAt"`
}

// --- stubs ---

type LeverageRequest struct {
	Symbol   string `json:"symbol"`
	Leverage string `json:"leverage"`
}

type LeverageResponse struct {
	Symbol      string `json:"symbol"`
	Leverage    string `json:"leverage"`
	MaxLeverage string `json:"maxLeverage"`
}

type MarginModeRequest struct {
	Symbol     string `json:"symbol"`
	MarginMode string `json:"marginMode"`
}

type MarginModeResponse struct {
	Symbol     string `json:"symbol"`
	MarginMode string `json:"marginMode"`
}

type PositionModeRequest struct {
	Symbol       string `json:"symbol"`
	PositionMode string `json:"positionMode"`
}

type PositionModeResponse struct {
	Symbol       string `json:"symbol"`
	PositionMode string `json:"positionMode"`
}
