package order_test

import (
	"errors"
	"testing"

	doudian "github.com/whalesky-labs/doudian-sdk-golang"
	"github.com/whalesky-labs/doudian-sdk-golang/services/order"
)

func TestUninitializedService(t *testing.T) {
	for _, service := range []*order.Service{nil, {}} {
		result, err := service.Detail(t.Context(), "fixture", &order.DetailParams{ShopOrderID: "42"})
		var invalid *doudian.ValidationError
		if result != nil || !errors.As(err, &invalid) || invalid.Field != "client" {
			t.Fatalf("expected a client validation error, got %v", err)
		}
	}
}
