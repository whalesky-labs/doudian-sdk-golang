package api

import "fmt"

// APIError reports a platform rejection. Error omits provider text which can contain request values.
type APIError struct {
	Code       int64
	SubCode    string
	LogID      string
	Message    string
	SubMessage string
}

func (e *APIError) Error() string { return fmt.Sprintf("doudian: API error %d", e.Code) }

// HTTPError reports a non-200 status. Redirects are never followed.
type HTTPError struct{ StatusCode int }

func (e *HTTPError) Error() string { return fmt.Sprintf("doudian: HTTP status %d", e.StatusCode) }

// TransportError hides the signed URL and preserves context cancellation and timeouts.
type TransportError struct{ cause error }

func (e *TransportError) Error() string { return "doudian: transport failed" }
func (e *TransportError) Unwrap() error { return e.cause }

// ValidationError identifies invalid configuration or input without echoing the value.
type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "doudian: invalid " + e.Field }

// DecodeError identifies malformed JSON and incompatible response shapes.
type DecodeError struct{ Field string }

func (e *DecodeError) Error() string { return "doudian: invalid response field " + e.Field }
