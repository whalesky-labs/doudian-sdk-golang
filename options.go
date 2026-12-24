package doudian

import (
	"net/http"
	"time"

	"github.com/whalesky-labs/doudian-sdk-golang/internal/api"
)

// Option configures a new client.
type Option = api.Option

// WithTimeout bounds the whole request, including reading the response (default 12s).
func WithTimeout(timeout time.Duration) Option { return api.WithTimeout(timeout) }

// WithHTTPClient reuses the supplied transport without modifying the original client.
func WithHTTPClient(client *http.Client) Option { return api.WithHTTPClient(client) }
