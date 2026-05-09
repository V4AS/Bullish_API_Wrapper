package httpapi

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var numericPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

func validateCreateOrder(req CreateOrderRequest) error {
	if strings.TrimSpace(req.Symbol) == "" {
		return errors.New("symbol is required")
	}
	if !oneOf(strings.ToUpper(req.Side), "BUY", "SELL") {
		return fmt.Errorf("side must be BUY or SELL")
	}
	if !oneOf(strings.ToUpper(req.Type), "MARKET", "LIMIT", "STOP_LIMIT", "POST_ONLY") {
		return fmt.Errorf("type must be MARKET, LIMIT, STOP_LIMIT, or POST_ONLY")
	}
	if strings.TrimSpace(req.Quantity) == "" || !numericPattern.MatchString(req.Quantity) {
		return fmt.Errorf("quantity must be a numeric string")
	}
	upper := strings.ToUpper(req.Type)
	if upper == "LIMIT" || upper == "STOP_LIMIT" || upper == "POST_ONLY" {
		if strings.TrimSpace(req.Price) == "" || !numericPattern.MatchString(req.Price) {
			return fmt.Errorf("price must be provided and numeric for %s orders", upper)
		}
	}
	if upper == "STOP_LIMIT" {
		if strings.TrimSpace(req.StopPrice) == "" {
			return fmt.Errorf("stopPrice is required for STOP_LIMIT orders")
		}
		if !numericPattern.MatchString(req.StopPrice) {
			return fmt.Errorf("stopPrice must be numeric")
		}
	} else if strings.TrimSpace(req.StopPrice) != "" {
		return fmt.Errorf("stopPrice is only supported for STOP_LIMIT orders")
	}
	if req.TimeInForce != "" && !oneOf(strings.ToUpper(req.TimeInForce), "GTC", "IOC", "FOK") {
		return fmt.Errorf("timeInForce must be GTC, IOC, or FOK")
	}
	if req.PositionMode != "" && !oneOf(strings.ToUpper(req.PositionMode), "HEDGE", "ONEWAY") {
		return fmt.Errorf("positionMode must be HEDGE or ONEWAY")
	}
	return nil
}

func validateLeverageRequest(req LeverageRequest) error {
	if strings.TrimSpace(req.Symbol) == "" {
		return errors.New("symbol is required")
	}
	if strings.TrimSpace(req.Leverage) == "" || !numericPattern.MatchString(req.Leverage) {
		return errors.New("leverage must be a numeric string")
	}
	return nil
}

func validateMarginModeRequest(req MarginModeRequest) error {
	if strings.TrimSpace(req.Symbol) == "" {
		return errors.New("symbol is required")
	}
	if !oneOf(strings.ToUpper(req.MarginMode), "ISOLATED", "CROSS") {
		return errors.New("marginMode must be ISOLATED or CROSS")
	}
	return nil
}

func validatePositionModeRequest(req PositionModeRequest) error {
	if !oneOf(strings.ToUpper(req.PositionMode), "HEDGE", "ONEWAY") {
		return errors.New("positionMode must be HEDGE or ONEWAY")
	}
	return nil
}

func oneOf(value string, allowed ...string) bool {
	for _, v := range allowed {
		if value == v {
			return true
		}
	}
	return false
}
