// Package woocommerce is a WooCommerce REST API v3 client for Laravel for Go: products,
// variations, categories, tags, orders, order notes, refunds, customers, coupons, webhooks,
// taxes, payment gateways, shipping zones, reports, system status and batch writes.
package woocommerce

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from WOOCOMMERCE_* env vars.
type Config struct {
	// BaseURL (WOOCOMMERCE_BASE_URL) is the store URL: https://shop.example.com.
	BaseURL string
	// ConsumerKey (WOOCOMMERCE_CONSUMER_KEY, ck_...) is the basic-auth user.
	ConsumerKey string
	// ConsumerSecret (WOOCOMMERCE_CONSUMER_SECRET, cs_...) is the basic-auth password.
	ConsumerSecret string
	// Namespace (WOOCOMMERCE_NAMESPACE), default wp-json/wc/v3.
	Namespace string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{Namespace: "wp-json/wc/v3"} }

// APIError is a call WooCommerce refused: its message and code (like
// woocommerce_rest_product_invalid_id), the HTTP status and the whole body.
type APIError struct {
	Status  int
	Code    string
	Message string
	Body    any
}

func (e *APIError) Error() string { return e.Message }

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads WOOCOMMERCE_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.BaseURL = env.String("WOOCOMMERCE_BASE_URL", "")
	cfg.ConsumerKey = env.String("WOOCOMMERCE_CONSUMER_KEY", "")
	cfg.ConsumerSecret = env.String("WOOCOMMERCE_CONSUMER_SECRET", "")
	if ns := env.String("WOOCOMMERCE_NAMESPACE", ""); ns != "" {
		cfg.Namespace = ns
	}
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

func (c *Client) send(ctx context.Context, method, path string, query url.Values, body any) (any, error) {
	base := strings.TrimRight(c.config.BaseURL, "/") + "/" + strings.Trim(c.config.Namespace, "/")
	req := httpclient.BaseURL(base).BasicAuth(c.config.ConsumerKey, c.config.ConsumerSecret).AcceptJSON()
	if len(query) > 0 {
		req = req.Query(query)
	}
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[any]()
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("WooCommerce API error (HTTP %d).", res.Status), Body: data}
		if m, ok := data.(map[string]any); ok {
			e.Code, _ = m["code"].(string)
			if msg, ok := m["message"].(string); ok {
				e.Message = msg
			}
		}
		return nil, e
	}
	return data, nil
}

// Get sends GET path (relative to the namespace) with query filters (per_page, page, status,
// search, after, ...).
func (c *Client) Get(ctx context.Context, path string, filters url.Values) (any, error) {
	return c.send(ctx, http.MethodGet, path, filters, nil)
}

func (c *Client) Post(ctx context.Context, path string, body any) (any, error) {
	return c.send(ctx, http.MethodPost, path, nil, body)
}

func (c *Client) Put(ctx context.Context, path string, body any) (any, error) {
	return c.send(ctx, http.MethodPut, path, nil, body)
}

func (c *Client) Delete(ctx context.Context, path string, params url.Values) (any, error) {
	return c.send(ctx, http.MethodDelete, path, params, nil)
}

func object(data any, err error) (map[string]any, error) {
	m, _ := data.(map[string]any)
	return m, err
}

func list(data any, err error) ([]map[string]any, error) {
	if err != nil {
		return nil, err
	}
	items, _ := data.([]any)
	rows := []map[string]any{}
	for _, item := range items {
		if row, ok := item.(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

// Resource is one collection (/products, /orders/12/notes, ...).
type Resource struct {
	client *Client
	path   string
}

func (c *Client) resource(path string) Resource { return Resource{client: c, path: path} }

func (c *Client) Products() Resource          { return c.resource("/products") }
func (c *Client) ProductCategories() Resource { return c.resource("/products/categories") }
func (c *Client) ProductTags() Resource       { return c.resource("/products/tags") }
func (c *Client) Orders() Resource            { return c.resource("/orders") }
func (c *Client) Customers() Resource         { return c.resource("/customers") }
func (c *Client) Coupons() Resource           { return c.resource("/coupons") }
func (c *Client) Webhooks() Resource          { return c.resource("/webhooks") }
func (c *Client) Taxes() Resource             { return c.resource("/taxes") }
func (c *Client) ShippingZones() Resource     { return c.resource("/shipping/zones") }

// PaymentGateways is got and updated by gateway id (bacs, stripe, ...).
func (c *Client) PaymentGateways() Resource { return c.resource("/payment_gateways") }

func (c *Client) Variations(productID int) Resource {
	return c.resource(fmt.Sprintf("/products/%d/variations", productID))
}

func (c *Client) OrderNotes(orderID int) Resource {
	return c.resource(fmt.Sprintf("/orders/%d/notes", orderID))
}

func (c *Client) Refunds(orderID int) Resource {
	return c.resource(fmt.Sprintf("/orders/%d/refunds", orderID))
}

func (r Resource) List(ctx context.Context, filters url.Values) ([]map[string]any, error) {
	return list(r.client.Get(ctx, r.path, filters))
}

// Get returns one item; id is a number or a string id (payment gateways).
func (r Resource) Get(ctx context.Context, id any) (map[string]any, error) {
	return object(r.client.Get(ctx, fmt.Sprint(r.path, "/", id), nil))
}

func (r Resource) Create(ctx context.Context, attributes map[string]any) (map[string]any, error) {
	return object(r.client.Post(ctx, r.path, attributes))
}

func (r Resource) Update(ctx context.Context, id any, attributes map[string]any) (map[string]any, error) {
	return object(r.client.Put(ctx, fmt.Sprint(r.path, "/", id), attributes))
}

// Delete removes an item; force deletes it for good instead of moving it to the trash
// (required by categories, tags, notes, refunds, webhooks, taxes, customers).
func (r Resource) Delete(ctx context.Context, id any, force bool) (map[string]any, error) {
	return object(r.client.Delete(ctx, fmt.Sprint(r.path, "/", id), url.Values{"force": {strconv.FormatBool(force)}}))
}

func (c *Client) AddOrderNote(ctx context.Context, orderID int, note string, customerNote bool) (map[string]any, error) {
	return c.OrderNotes(orderID).Create(ctx, map[string]any{"note": note, "customer_note": customerNote})
}

// DeleteCustomer deletes a customer for good, giving their posts to reassign (0 = none).
func (c *Client) DeleteCustomer(ctx context.Context, id, reassign int) (map[string]any, error) {
	params := url.Values{"force": {"true"}}
	if reassign != 0 {
		params.Set("reassign", strconv.Itoa(reassign))
	}
	return object(c.Delete(ctx, fmt.Sprintf("/customers/%d", id), params))
}

// CreateWebhook creates a webhook for topic (order.created, product.updated, ...); attributes
// may hold name, secret, status.
func (c *Client) CreateWebhook(ctx context.Context, topic, deliveryURL string, attributes map[string]any) (map[string]any, error) {
	body := map[string]any{}
	for k, v := range attributes {
		body[k] = v
	}
	body["topic"], body["delivery_url"] = topic, deliveryURL
	return c.Webhooks().Create(ctx, body)
}

func (c *Client) ShippingZoneMethods(ctx context.Context, zoneID int) ([]map[string]any, error) {
	return list(c.Get(ctx, fmt.Sprintf("/shipping/zones/%d/methods", zoneID), nil))
}

// SalesReport takes period (week, month, last_month, year) or date_min/date_max.
func (c *Client) SalesReport(ctx context.Context, filters url.Values) ([]map[string]any, error) {
	return list(c.Get(ctx, "/reports/sales", filters))
}

func (c *Client) TopSellersReport(ctx context.Context, filters url.Values) ([]map[string]any, error) {
	return list(c.Get(ctx, "/reports/top_sellers", filters))
}

func (c *Client) SystemStatus(ctx context.Context) (map[string]any, error) {
	return object(c.Get(ctx, "/system_status", nil))
}

// Batch sends POST <resource>/batch with {"create": [...], "update": [...], "delete": [ids]};
// resource like products or products/12/variations.
func (c *Client) Batch(ctx context.Context, resource string, payload map[string]any) (map[string]any, error) {
	return object(c.Post(ctx, "/"+strings.Trim(resource, "/")+"/batch", payload))
}
