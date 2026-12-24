package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractReachableSchemas(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "order_orderDetail")
	req := `package request
 type OrderRequest struct { Base; Param *Query }
 func (*OrderRequest) GetUrlPath() string {return "/order/orderDetail"}
 type Query struct { ShopOrderId string; Optional *int64; Items []Line }
 type Line struct { Active *bool }
 `
	res := `package response
 type OrderResponse struct { Base; Data *Data }
 type Data struct { Lines map[string][]SkuListItem }
 type Sku_ListItem struct { Obsolete string }
 type SkuListItem struct { OrderId int64 ` + "`json:\"order_id\"`" + ` }
 `
	for side, code := range map[string]string{"request": req, "response": res} {
		path := filepath.Join(dir, side)
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "types.go"), []byte(code), 0644); err != nil {
			t.Fatal(err)
		}
	}
	e, err := readEndpoint(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	if e.Group != "Order" || e.Method != "Detail" || strings.Contains(e.Types, "Obsolete") {
		t.Fatal("incorrect naming or unused type")
	}
	for _, fragment := range []string{"ShopOrderID string", "Optional,omitzero", "map[string][]DetailResultSKUListItem", "OrderID types.ID"} {
		if !strings.Contains(e.Types, fragment) {
			t.Errorf("missing %s", fragment)
		}
	}
}
