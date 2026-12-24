package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"

	"github.com/whalesky-labs/doudian-sdk-golang/types"
)

type envelope struct {
	Code    json.Number     `json:"code"`
	ErrNo   json.Number     `json:"err_no"`
	SubCode types.ID        `json:"sub_code"`
	LogID   types.ID        `json:"log_id"`
	Msg     string          `json:"msg"`
	Message string          `json:"message"`
	SubMsg  string          `json:"sub_msg"`
	Data    json.RawMessage `json:"data"`
}

func decode[T any](raw []byte) (*T, error) {
	var res envelope
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, &DecodeError{Field: "envelope"}
	}
	hasErrNo := res.ErrNo != "" && res.ErrNo != "0"
	if hasErrNo {
		res.Code = res.ErrNo
	}
	code, err := res.Code.Int64()
	if err != nil {
		return nil, &DecodeError{Field: "code"}
	}
	if code != 10000 || hasErrNo {
		if res.Msg == "" {
			res.Msg = res.Message
		}
		return nil, &APIError{Code: code, SubCode: string(res.SubCode), LogID: string(res.LogID), Message: res.Msg, SubMessage: res.SubMsg}
	}
	var data T
	if len(res.Data) == 0 || bytes.Equal(res.Data, []byte("null")) {
		// Some successful write endpoints declare an empty response and omit data.
		typ := reflect.TypeFor[T]()
		if typ.Kind() == reflect.Struct && typ.NumField() == 0 {
			return &data, nil
		}
		return nil, &DecodeError{Field: "data"}
	}
	if err := json.Unmarshal(res.Data, &data); err != nil {
		field := "data"
		var mismatch *json.UnmarshalTypeError
		if errors.As(err, &mismatch) && mismatch.Field != "" {
			field += "." + mismatch.Field
		}
		return nil, &DecodeError{Field: field}
	}
	return &data, nil
}
