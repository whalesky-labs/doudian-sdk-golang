// Package spi verifies DouDian service-provider calls and decodes typed parameters.
package spi

import (
	"crypto/hmac"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/whalesky-labs/doudian-sdk-golang/internal/callback"
	"github.com/whalesky-labs/doudian-sdk-golang/internal/signature"
)

var (
	ErrSignature = errors.New("doudian: invalid SPI signature")
	ErrParams    = errors.New("doudian: invalid SPI parameters")
)

type Service struct{ key, secret string }

func New(key, secret string) *Service { return &Service{key: key, secret: secret} }

// Response is the SPI reply envelope. Code zero indicates success.
type Response[T any] struct {
	Code    int64  `json:"code"`
	Message string `json:"message"`
	Data    *T     `json:"data,omitempty"`
}

func parse[T any](s *Service, r *http.Request) (*T, error) {
	if r == nil || r.URL == nil || strings.TrimSpace(s.key) == "" || strings.TrimSpace(s.secret) == "" {
		return nil, ErrSignature
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || q.Get("app_key") != s.key || q.Get("timestamp") == "" || (q.Get("sign") == "" && q.Get("sign_v2") == "") {
		return nil, ErrSignature
	}
	for _, k := range []string{"app_key", "timestamp", "sign_method", "sign", "sign_v2", "param_json"} {
		if len(q[k]) > 1 {
			return nil, ErrSignature
		}
	}
	raw := []byte(q.Get("param_json"))
	if len(raw) > callback.MaxBytes {
		return nil, ErrParams
	}
	if len(raw) == 0 {
		raw, err = callback.Body(r)
		if err != nil {
			return nil, err
		}
	}
	// Both legacy HTML-escaped JSON and literal UTF-8 occur in provider signatures.
	for _, escape := range []bool{false, true} {
		body, err := signature.Object(raw, escape)
		if err != nil {
			return nil, ErrParams
		}
		expected := signature.SPI(s.key, s.secret, q.Get("sign_method"), q.Get("timestamp"), body)
		if expected == "" {
			return nil, ErrSignature
		}
		if hmac.Equal([]byte(expected), []byte(q.Get("sign"))) || hmac.Equal([]byte(expected), []byte(q.Get("sign_v2"))) {
			var params T
			if json.Unmarshal(body, &params) != nil {
				return nil, ErrParams
			}
			return &params, nil
		}
	}
	return nil, ErrSignature
}
