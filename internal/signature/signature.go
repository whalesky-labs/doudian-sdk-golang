// Package signature implements the platform's API, SPI and webhook wire formats.
package signature

import (
	"bytes"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
)

// Object preserves JSON numbers while sorting nested object keys for signing.
func Object(raw []byte, escapeHTML bool) ([]byte, error) {
	var obj map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&obj); err != nil || obj == nil || dec.Decode(new(any)) != io.EOF {
		return nil, errors.New("expected a single JSON object")
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(escapeHTML)
	if err := enc.Encode(obj); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte{'\n'}), nil
}

func API(key, secret, method, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	io.WriteString(mac, secret+"app_key"+key+"method"+method+"param_json")
	mac.Write(body)
	io.WriteString(mac, "timestamp"+timestamp+"v2"+secret)
	return hex.EncodeToString(mac.Sum(nil))
}

// Event uses DouDian's event-sign protocol over the exact request bytes.
func Event(key, secret string, body []byte) string {
	sum := md5.New()
	io.WriteString(sum, key)
	sum.Write(body)
	io.WriteString(sum, secret)
	return hex.EncodeToString(sum.Sum(nil))
}

func SPI(key, secret, method, timestamp string, body []byte) string {
	digest := hmac.New(sha256.New, []byte(secret))
	switch method {
	case "hmac-sha256":
	case "md5", "":
		digest = md5.New()
	default:
		return ""
	}
	io.WriteString(digest, secret+"app_key"+key+"param_json")
	digest.Write(body)
	io.WriteString(digest, "timestamp"+timestamp+secret)
	return hex.EncodeToString(digest.Sum(nil))
}
