package httpapi

import "testing"

func TestValidateCreateOrder(t *testing.T) {
	tests := []struct {
		name    string
		req     CreateOrderRequest
		wantErr bool
	}{
		{
			name: "limit ok",
			req: CreateOrderRequest{
				Symbol:     "BTCUSD",
				Side:       "BUY",
				Type:       "LIMIT",
				Quantity:   "0.1",
				Price:      "100.0",
				TimeInForce: "GTC",
			},
			wantErr: false,
		},
		{
			name: "market ok",
			req: CreateOrderRequest{
				Symbol:   "BTCUSD",
				Side:     "SELL",
				Type:     "MARKET",
				Quantity: "0.1",
			},
			wantErr: false,
		},
		{
			name: "stop limit missing stop price",
			req: CreateOrderRequest{
				Symbol:   "BTCUSD",
				Side:     "BUY",
				Type:     "STOP_LIMIT",
				Quantity: "0.1",
				Price:    "10",
			},
			wantErr: true,
		},
		{
			name: "stop price only for stop limit",
			req: CreateOrderRequest{
				Symbol:    "BTCUSD",
				Side:      "BUY",
				Type:      "LIMIT",
				Quantity:  "0.1",
				Price:     "10",
				StopPrice: "11",
			},
			wantErr: true,
		},
		{
			name: "invalid side",
			req: CreateOrderRequest{
				Symbol:   "BTCUSD",
				Side:     "HOLD",
				Type:     "LIMIT",
				Quantity: "0.1",
				Price:    "10",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCreateOrder(tt.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateCreateOrder error=%v wantErr=%v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateLeverageRequest(t *testing.T) {
	err := validateLeverageRequest(LeverageRequest{Symbol: "BTCUSD", Leverage: "5"})
	if err != nil {
		t.Fatalf("expected leverage request to be valid: %v", err)
	}
	err = validateLeverageRequest(LeverageRequest{Symbol: "", Leverage: "5"})
	if err == nil {
		t.Fatalf("expected error for missing symbol")
	}
}

func TestValidateMarginModeRequest(t *testing.T) {
	err := validateMarginModeRequest(MarginModeRequest{Symbol: "BTCUSD", MarginMode: "CROSS"})
	if err != nil {
		t.Fatalf("expected margin mode to be valid: %v", err)
	}
	err = validateMarginModeRequest(MarginModeRequest{Symbol: "BTCUSD", MarginMode: "BAD"})
	if err == nil {
		t.Fatalf("expected error for invalid margin mode")
	}
}

func TestValidatePositionModeRequest(t *testing.T) {
	err := validatePositionModeRequest(PositionModeRequest{Symbol: "BTCUSD", PositionMode: "HEDGE"})
	if err != nil {
		t.Fatalf("expected position mode to be valid: %v", err)
	}
	err = validatePositionModeRequest(PositionModeRequest{PositionMode: "BAD"})
	if err == nil {
		t.Fatalf("expected error for invalid position mode")
	}
}
