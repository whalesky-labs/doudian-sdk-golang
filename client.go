package doudian

import "github.com/whalesky-labs/doudian-sdk-golang/types"

// Ptr distinguishes an explicit zero, false or empty string from an absent field.
func Ptr[T any](v T) *T { return &v }

// ID is a lossless identifier on API responses.
type ID = types.ID
