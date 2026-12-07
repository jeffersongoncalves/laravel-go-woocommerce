package woocommerce_test

import (
	"errors"
	"net/url"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-woocommerce"
)

func woo() *woocommerce.Client {
	cfg := woocommerce.DefaultConfig()
	cfg.BaseURL, cfg.ConsumerKey, cfg.ConsumerSecret = "https://shop.test/", "ck", "cs"
	return woocommerce.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{woocommerce.New()}})
	http := httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{"id": 1}))
	ctx := client.Context()
	w := woo()

	steps := []func() error{
		func() error {
			_, err := w.Orders().List(ctx, url.Values{"status": {"processing"}, "per_page": {"50"}})
			return err
		},
		func() error {
			_, err := w.Variations(12).Update(ctx, 34, map[string]any{"regular_price": "9.90"})
			return err
		},
		func() error { _, err := w.Products().Delete(ctx, 12, false); return err },
		func() error { _, err := w.DeleteCustomer(ctx, 7, 1); return err },
		func() error { _, err := w.AddOrderNote(ctx, 99, "Shipped", true); return err },
		func() error {
			_, err := w.Batch(ctx, "/products/", map[string]any{"delete": []int{1, 2}})
			return err
		},
		func() error { _, err := w.PaymentGateways().Get(ctx, "bacs"); return err },
	}
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
	}

	sent := http.Sent()
	if sent[0].URL != "https://shop.test/wp-json/wc/v3/orders?per_page=50&status=processing" ||
		!sent[0].HasHeader("Authorization", "Basic Y2s6Y3M=") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	if sent[1].Method != "PUT" || sent[1].URL != "https://shop.test/wp-json/wc/v3/products/12/variations/34" {
		t.Errorf("sent[1] = %s %s", sent[1].Method, sent[1].URL)
	}
	want := []string{
		2: "https://shop.test/wp-json/wc/v3/products/12?force=false",
		3: "https://shop.test/wp-json/wc/v3/customers/7?force=true&reassign=1",
		5: "https://shop.test/wp-json/wc/v3/products/batch",
		6: "https://shop.test/wp-json/wc/v3/payment_gateways/bacs",
	}
	for i, u := range want {
		if u != "" && sent[i].URL != u {
			t.Errorf("sent[%d] = %s, want %s", i, sent[i].URL, u)
		}
	}
	note, _ := sent[4].JSON[map[string]any]()
	if !reflect.DeepEqual(note, map[string]any{"note": "Shipped", "customer_note": true}) {
		t.Errorf("note = %v", note)
	}
}

func TestReportsErrors(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{
		"code": "woocommerce_rest_product_invalid_id", "message": "Invalid ID.", "data": map[string]any{"status": 404}}).WithStatus(404))

	_, err := woo().Products().Get(client.Context(), 1)
	var api *woocommerce.APIError
	if !errors.As(err, &api) || api.Status != 404 || api.Code != "woocommerce_rest_product_invalid_id" || api.Message != "Invalid ID." {
		t.Errorf("err = %v", err)
	}
}
