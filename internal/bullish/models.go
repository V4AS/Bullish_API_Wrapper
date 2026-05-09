package bullish

import "encoding/json"

// flexBool unmarshals from bool or string ("true"/"false") — Bullish API varies.
type flexBool bool

func (b *flexBool) UnmarshalJSON(data []byte) error {
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch x := v.(type) {
	case bool:
		*b = flexBool(x)
	case string:
		*b = x == "true" || x == "1"
	default:
		*b = false
	}
	return nil
}

func (b flexBool) Bool() bool { return bool(b) }

type Session struct {
	Token      string
	Authorizer string
	ExpiresAt  int64
}

type TradingAccount struct {
	TradingAccountID   string `json:"tradingAccountId"`
	AccountID          string `json:"accountId,omitempty"`
	IsPrimaryAccount   flexBool `json:"isPrimaryAccount,omitempty"`
	RateLimitToken     string `json:"rateLimitToken,omitempty"`
	MaxInitialLeverage string `json:"maxInitialLeverage,omitempty"`
	TotalCollateralUSD string `json:"totalCollateralUSD,omitempty"`
	TotalBorrowedUSD   string `json:"totalBorrowedUSD,omitempty"`
	InitialMarginUSD   string `json:"initialMarginUSD,omitempty"`
	RiskLimitUSD       string `json:"riskLimitUSD,omitempty"`
}

// Trade matches Bullish GET /v1/trades response item.
type Trade struct {
	TradeID       string `json:"tradeId"`
	OrderID       string `json:"orderId"`
	Symbol        string `json:"symbol"`
	Side          string `json:"side"`
	Price         string `json:"price"`
	Quantity      string `json:"quantity"`
	Fee           string `json:"fee,omitempty"`
	FeeAsset      string `json:"feeAssetSymbol,omitempty"`
	IsTaker       bool   `json:"isTaker"`
	CreatedAt     string `json:"createdAtTimestamp"`
	CreatedAtDT   string `json:"createdAtDatetime"`
}

// AssetAccount matches GET /v1/accounts/asset response.
type AssetAccount struct {
	TradingAccountID string `json:"tradingAccountId"`
	AssetID          string `json:"assetId"`
	AssetSymbol      string `json:"assetSymbol"`
	AvailableQty     string `json:"availableQuantity"`
	BorrowedQty      string `json:"borrowedQuantity"`
	LockedQty        string `json:"lockedQuantity"`
	LoanedQty        string `json:"loanedQuantity"`
	UpdatedAt        string `json:"updatedAtDatetime,omitempty"`
}

// Order matches the Order schema in Bullish API v2.
type Order struct {
	OrderID          string  `json:"orderId"`
	ClientOrderID    string  `json:"clientOrderId"`
	Symbol           string  `json:"symbol"`
	Price            *string `json:"price"`
	StopPrice        *string `json:"stopPrice"`
	AverageFillPrice *string `json:"averageFillPrice"`
	AllowBorrow      bool    `json:"allowBorrow"`
	Quantity         string  `json:"quantity"`
	QuantityFilled   string  `json:"quantityFilled"`
	QuoteAmount      string  `json:"quoteAmount"`
	BaseFee          string  `json:"baseFee"`
	QuoteFee         string  `json:"quoteFee"`
	IsLiquidation    bool    `json:"isLiquidation"`
	Side             string  `json:"side"`
	Type             string  `json:"type"`
	TimeInForce      string  `json:"timeInForce"`
	Status           string  `json:"status"`
	StatusReason     string  `json:"statusReason"`
	StatusReasonCode string  `json:"statusReasonCode"`
	CreatedAt        string  `json:"createdAtTimestamp"`
	CreatedAtDT      string  `json:"createdAtDatetime"`
	Margin           bool    `json:"margin,omitempty"`
}

// CreateOrderResponse matches CreateOrderCommandResponseV3.
type CreateOrderResponse struct {
	Message       string `json:"message"`
	RequestID     string `json:"requestId"`
	OrderID       string `json:"orderId"`
	ClientOrderID string `json:"clientOrderId,omitempty"`
}

// CommandResponse is used for cancel/amend acknowledgements.
type CommandResponse struct {
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
	OrderID   string `json:"orderId,omitempty"`
}

// PaginatedOrders wraps paginated order responses from Bullish.
type PaginatedOrders struct {
	Data  []Order `json:"data"`
	Links *struct {
		Next     string `json:"next,omitempty"`
		Previous string `json:"previous,omitempty"`
	} `json:"links,omitempty"`
}

type Market struct {
	Symbol            string `json:"symbol,omitempty"`
	BasePrecision     int    `json:"basePrecision,omitempty"`
	QuotePrecision    int    `json:"quotePrecision,omitempty"`
	MinOrderSize      string `json:"minOrderSize,omitempty"`
	QuantityIncrement string `json:"quantityIncrement,omitempty"`
	PriceIncrement    string `json:"priceIncrement,omitempty"`
	TickSize          string `json:"tickSize,omitempty"`
	MaxLeverage       int    `json:"maxLeverage,omitempty"`
	MinNotional       string `json:"minNotional,omitempty"`
}

// DerivativesPosition matches GET /v1/derivatives-positions response.
type DerivativesPosition struct {
	TradingAccountID string `json:"tradingAccountId"`
	Symbol           string `json:"symbol"`
	Side             string `json:"side"`
	Quantity         string `json:"quantity"`
	Notional         string `json:"notional,omitempty"`
	EntryNotional    string `json:"entryNotional,omitempty"`
	MtmPnl           string `json:"mtmPnl,omitempty"`
	ReportedMtmPnl   string `json:"reportedMtmPnl,omitempty"`
	ReportedFunding  string `json:"reportedFundingPnl,omitempty"`
	RealizedPnl      string `json:"realizedPnl,omitempty"`
}
