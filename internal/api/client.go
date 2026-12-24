// Package api implements shared request handling for generated services.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/whalesky-labs/doudian-sdk-golang/internal/signature"
)

const (
	gateway = "https://openapi-fxg.jinritemai.com"
	maxBody = 32 << 20
)

type Client struct {
	key, secret string
	http        *http.Client
	invalid     string
}

type config struct {
	http    *http.Client
	timeout time.Duration
	invalid string
}

type Option func(*config)

func WithTimeout(timeout time.Duration) Option {
	return func(c *config) {
		if timeout <= 0 {
			c.invalid = "timeout"
		}
		c.timeout = timeout
	}
}

func WithHTTPClient(client *http.Client) Option {
	return func(c *config) {
		if client == nil {
			c.invalid = "HTTP client"
		}
		c.http = client
	}
}

func New(key, secret string, options ...Option) *Client {
	var cfg config
	for _, opt := range options {
		if opt != nil {
			opt(&cfg)
		}
	}
	if strings.TrimSpace(key) == "" || strings.TrimSpace(secret) == "" {
		cfg.invalid = "application credentials"
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if cfg.http != nil {
		client.Transport = cfg.http.Transport
		client.Timeout = cfg.http.Timeout
		client.Jar = cfg.http.Jar
	}
	if cfg.timeout > 0 {
		client.Timeout = cfg.timeout
	}
	if client.Timeout <= 0 {
		client.Timeout = 12 * time.Second
	}
	return &Client{key: key, secret: secret, http: client, invalid: cfg.invalid}
}

// Service binds a generated service to its application's shared HTTP client.
// Its private field keeps construction inside the SDK.
type Service struct{ client *Client }

func (c *Client) Service() *Service { return &Service{client: c} }

// Call encodes and signs one logical request. Write operations are never retried by the SDK.
func Call[T, P any](ctx context.Context, service *Service, path, token string, params *P) (*T, error) {
	if service == nil || service.client == nil {
		return nil, &ValidationError{Field: "client"}
	}
	c := service.client
	if c.invalid != "" {
		return nil, &ValidationError{Field: c.invalid}
	}
	if ctx == nil {
		return nil, &ValidationError{Field: "context"}
	}
	if params == nil {
		return nil, &ValidationError{Field: "params"}
	}
	if strings.TrimSpace(token) == "" && path != "/token/create" && path != "/token/refresh" {
		return nil, &ValidationError{Field: "access_token"}
	}
	if err := ctx.Err(); err != nil {
		return nil, &TransportError{cause: err}
	}
	raw, err := json.Marshal(params)
	if err != nil {
		return nil, &ValidationError{Field: "params"}
	}
	body, err := signature.Object(raw, false)
	if err != nil {
		return nil, &ValidationError{Field: "params"}
	}
	data, err := c.post(ctx, path, token, body)
	if err != nil {
		return nil, err
	}
	return decode[T](data)
}

func (c *Client) post(ctx context.Context, path, token string, body []byte) ([]byte, error) {
	stamp := strconv.FormatInt(time.Now().Unix(), 10)
	method := strings.ReplaceAll(strings.TrimPrefix(path, "/"), "/", ".")
	q := url.Values{
		"app_key": {c.key}, "method": {method}, "timestamp": {stamp}, "v": {"2"},
		"sign_method": {"hmac-sha256"}, "sign": {signature.API(c.key, c.secret, method, stamp, body)},
	}
	if token != "" {
		q.Set("access_token", token)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, gateway+path+"?"+q.Encode(), bytes.NewReader(body))
	if err != nil {
		return nil, &ValidationError{Field: "request"}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("from", "sdk")
	req.Header.Set("sdk-type", "golang")
	req.Header.Set("sdk-version", SourceVersion)
	req.Header.Set("x-open-no-old-err-code", "1")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, transportError(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &HTTPError{StatusCode: resp.StatusCode}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, transportError(ctx, err)
	}
	if len(data) > maxBody {
		return nil, &DecodeError{Field: "body exceeds 32 MiB"}
	}
	return data, nil
}

func transportError(ctx context.Context, err error) error {
	// net/http wraps transport errors with the full signed URL.
	cause := ctx.Err()
	if cause == nil && errors.Is(err, context.DeadlineExceeded) {
		cause = context.DeadlineExceeded
	}
	if cause == nil && errors.Is(err, context.Canceled) {
		cause = context.Canceled
	}
	return &TransportError{cause: cause}
}
