package doudian

import "github.com/whalesky-labs/doudian-sdk-golang/internal/api"

// APIError reports a platform rejection with its code, subcode and log ID.
type APIError = api.APIError

// HTTPError reports an HTTP status other than 200.
type HTTPError = api.HTTPError

// TransportError wraps cancellation and deadline errors without exposing the signed URL.
type TransportError = api.TransportError

// ValidationError identifies an invalid configuration or request field.
type ValidationError = api.ValidationError

// DecodeError identifies an invalid response field.
type DecodeError = api.DecodeError
