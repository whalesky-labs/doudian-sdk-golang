// Package doudian provides a concurrent Go client for the DouDian Open Platform.
// Create one client per application and pass the shop token on each API call.
package doudian

import (
	"net/http"
	"time"

	"github.com/whalesky-labs/doudian-sdk-golang/internal/api"
	"github.com/whalesky-labs/doudian-sdk-golang/types"
)

// Option configures a new client.
type Option = api.Option

// WithTimeout bounds the whole request, including reading the response (default 12s).
func WithTimeout(timeout time.Duration) Option { return api.WithTimeout(timeout) }

// WithHTTPClient reuses the supplied transport without modifying the original client.
func WithHTTPClient(client *http.Client) Option { return api.WithHTTPClient(client) }

// Ptr distinguishes an explicit zero, false or empty string from an absent field.
func Ptr[T any](v T) *T { return &v }

// ID is a lossless identifier on API responses.
type ID = types.ID

// Use errors.As to inspect these failures.
type (
	APIError        = api.APIError
	HTTPError       = api.HTTPError
	TransportError  = api.TransportError
	ValidationError = api.ValidationError
	DecodeError     = api.DecodeError
)
