package main

import (
	"os"
	"strings"
	"testing"
)

func TestRenderServiceLayout(t *testing.T) {
	groups := map[string][]endpoint{
		"Order": {
			{
				Group: "Order", Method: "SearchList", Path: "/order/searchList",
				Params: "SearchListParams", Result: "SearchListResult",
				Types: "type SearchListResult struct{ OrderID types.ID }",
			},
			{
				Group: "Order", Method: "SetSKUShipTime", Path: "/order/setSkuShipTime",
				Params: "SetSKUShipTimeParams", Result: "SetSKUShipTimeResult",
			},
		},
		"Auth": {{Group: "Auth", Method: "Create", Path: "/token/create", Params: "CreateParams", Result: "CreateResult"}},
		"SPI":  {{Group: "SPI", Method: "DemoSPI", SPI: true, Params: "DemoSPIParams", Result: "DemoSPIResult"}},
	}
	files, err := render(groups)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"services/order/service_gen.go":           "// Package order",
		"services/order/search_list_gen.go":       module + "/types",
		"services/order/set_sku_ship_time_gen.go": "func (s *Service) SetSKUShipTime(",
		"client_gen.go":                           module + "/services/order",
		"auth/create_gen.go":                      "Create(ctx context.Context, params *CreateParams)",
		"spi/demo_spi_gen.go":                     "DemoSPI(r *http.Request)",
		"docs/api.md":                             "../services/order/search_list_gen.go",
	} {
		if !strings.Contains(string(files[name]), want) {
			t.Errorf("%s missing %q", name, want)
		}
	}
	if strings.Contains(string(files["services/order/set_sku_ship_time_gen.go"]), module+"/types") {
		t.Fatal("a sibling endpoint introduced an unused import")
	}
	groups["Order"] = append(groups["Order"], groups["Order"][0])
	if _, err := render(groups); err == nil {
		t.Fatal("expected duplicate output error")
	}
}

func TestSyncStaleMethods(t *testing.T) {
	t.Chdir(t.TempDir())
	const stale = "services/order/deleted_gen.go"
	const custom = "services/order/custom_gen.go"
	if err := writeFile(stale, []byte(header+"package order\n")); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(custom, []byte("package order\n")); err != nil {
		t.Fatal(err)
	}
	if err := syncFiles(map[string][]byte{}, true); err == nil || !strings.Contains(err.Error(), stale) {
		t.Fatalf("expected stale output in check mode, got %v", err)
	}
	if _, err := os.Stat(stale); err != nil {
		t.Fatal(err)
	}
	if err := syncFiles(map[string][]byte{}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatal("stale file still present")
	}
	if data, err := os.ReadFile(custom); err != nil || string(data) != "package order\n" {
		t.Fatal("modified a file not owned by sdkgen")
	}
}
