// Package callback limits incoming Webhook and SPI request bodies.
package callback

import (
	"errors"
	"io"
	"net/http"
)

const MaxBytes = 2 << 20

// Body reads at most one additional byte to distinguish oversized callbacks from valid JSON.
func Body(r *http.Request) ([]byte, error) {
	if r == nil || r.Body == nil {
		return nil, errors.New("doudian: missing request body")
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, MaxBytes+1))
	if err != nil || len(body) > MaxBytes {
		return nil, errors.New("doudian: unreadable or oversized callback")
	}
	return body, nil
}
