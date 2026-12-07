![Laravel Go WooCommerce](banners/laravel-go-woocommerce.png)

# Laravel Go WooCommerce

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-woocommerce?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-woocommerce/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-woocommerce/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-woocommerce/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-woocommerce?style=flat-square)](LICENSE.md)

[WooCommerce REST API v3](https://woocommerce.github.io/woocommerce-rest-api-docs/) client for [Laravel for Go](https://go.laravel.com): products, variations, categories, tags, orders, order notes, refunds, customers, coupons, webhooks, taxes, payment gateways, shipping zones, reports, system status and batch writes.

Go port of [jeffersongoncalves/laravel-woocommerce](https://github.com/jeffersongoncalves/laravel-woocommerce).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-woocommerce
```

```go
import woocommerce "github.com/jeffersongoncalves/laravel-go-woocommerce"

laravel.Options{
	Packages: []laravel.Package{woocommerce.New()},
}
```

| Env | Default | |
|---|---|---|
| `WOOCOMMERCE_BASE_URL` | | Store URL: `https://shop.example.com` |
| `WOOCOMMERCE_CONSUMER_KEY` | | `ck_...`, sent as the basic-auth user |
| `WOOCOMMERCE_CONSUMER_SECRET` | | `cs_...`, sent as the basic-auth password |
| `WOOCOMMERCE_NAMESPACE` | `wp-json/wc/v3` | REST namespace |

## Usage

```go
woo := woocommerce.From(ctx)

orders, err := woo.Orders().List(ctx, url.Values{"status": {"processing"}, "per_page": {"50"}})
woo.Products().Get(ctx, 12)
woo.Products().Create(ctx, map[string]any{"name": "Mug", "regular_price": "9.90"})
woo.Variations(12).Update(ctx, 34, map[string]any{"regular_price": "9.90"})
woo.Products().Delete(ctx, 12, false) // false: to the trash; true: for good
woo.PaymentGateways().Get(ctx, "bacs")

// ProductCategories, ProductTags, OrderNotes(id), Refunds(id), Customers, Coupons,
// Webhooks, Taxes and ShippingZones are resources too.

woo.AddOrderNote(ctx, 99, "Shipped", true)
woo.DeleteCustomer(ctx, 7, 1) // reassign their posts to user 1
woo.CreateWebhook(ctx, "order.created", "https://app.test/hooks/woo", map[string]any{"secret": "s3cret"})
woo.ShippingZoneMethods(ctx, 1)
woo.SalesReport(ctx, url.Values{"period": {"month"}})
woo.TopSellersReport(ctx, nil)
woo.SystemStatus(ctx)
woo.Batch(ctx, "products", map[string]any{"delete": []int{1, 2}})

woo.Get(ctx, "/data/currencies", nil) // any other endpoint: Get, Post, Put, Delete
```

Errors come back as `error`: `*APIError` with WooCommerce's message, code (`woocommerce_rest_product_invalid_id`), status and body, or the HTTP error. `woocommerce.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
