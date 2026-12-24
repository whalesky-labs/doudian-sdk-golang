// Package webhook authenticates DouDian event notifications before decoding them.
package webhook

import (
	"bytes"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"strings"

	"github.com/whalesky-labs/doudian-sdk-golang/internal/callback"
	"github.com/whalesky-labs/doudian-sdk-golang/internal/signature"
	"github.com/whalesky-labs/doudian-sdk-golang/types"
)

var (
	ErrSignature = errors.New("doudian: invalid event signature")
	ErrMessage   = errors.New("doudian: invalid event message")
)

type Service struct{ key, secret string }

func New(key, secret string) *Service { return &Service{key: key, secret: secret} }

// Message keeps data as JSON for application-specific decoding.
type Message struct {
	Event        string          `json:"event"`
	Tag          types.ID        `json:"tag"`
	MessageID    types.ID        `json:"msg_id"`
	ServiceLabel string          `json:"service_label"`
	Data         json.RawMessage `json:"data"`
}

func (m Message) IsVerification() bool {
	return m.Event == "verify_webhook" || (m.Tag == "0" && m.MessageID == "0")
}

// Verify checks the original body, including whitespace, against the app-id and event-sign headers.
func (s *Service) Verify(appID, sign string, body []byte) error {
	if strings.TrimSpace(s.key) == "" || strings.TrimSpace(s.secret) == "" || s.key != appID || !hmac.Equal([]byte(signature.Event(s.key, s.secret, body)), []byte(sign)) {
		return ErrSignature
	}
	return nil
}

// Parse consumes the HTTP body once. The caller owns acknowledgement and deduplication.
func (s *Service) Parse(r *http.Request) ([]Message, error) {
	if r == nil || len(r.Header.Values("App-Id")) != 1 || len(r.Header.Values("Event-Sign")) != 1 {
		return nil, ErrSignature
	}
	raw, err := callback.Body(r)
	if err != nil {
		return nil, err
	}
	if err := s.Verify(r.Header.Get("App-Id"), r.Header.Get("Event-Sign"), raw); err != nil {
		return nil, err
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, ErrMessage
	}
	var messages []Message
	if raw[0] == '{' {
		var msg Message
		if json.Unmarshal(raw, &msg) != nil {
			return nil, ErrMessage
		}
		messages = []Message{msg}
	} else if json.Unmarshal(raw, &messages) != nil || len(messages) == 0 {
		return nil, ErrMessage
	}
	for i := range messages {
		m := &messages[i]
		if m.IsVerification() {
			continue
		}
		if m.Event == "" && m.ServiceLabel == "" && (m.Tag == "" || m.MessageID == "") {
			return nil, ErrMessage
		}
		if len(m.Data) > 0 && m.Data[0] == '"' {
			var encoded string
			if json.Unmarshal(m.Data, &encoded) != nil {
				return nil, ErrMessage
			}
			if !json.Valid([]byte(encoded)) {
				encoded = html.UnescapeString(encoded)
			}
			if !json.Valid([]byte(encoded)) {
				return nil, ErrMessage
			}
			m.Data = json.RawMessage(encoded)
		}
	}
	return messages, nil
}
