package bullish

import "fmt"

type APIError struct {
	StatusCode int
	Code       int64
	CodeName   string
	Message    string
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Code != 0 || e.CodeName != "" {
		return fmt.Sprintf("bullish api error: status=%d code=%d name=%s message=%s", e.StatusCode, e.Code, e.CodeName, e.Message)
	}
	return fmt.Sprintf("bullish api error: status=%d message=%s", e.StatusCode, e.Message)
}
