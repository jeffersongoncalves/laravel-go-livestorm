// Package livestorm is a Livestorm API v1 client for Laravel for Go: organization, events,
// sessions, registrations, people, chat messages, questions, recordings and webhooks (JSON:API).
package livestorm

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

const jsonAPI = "application/vnd.api+json"

// Config is the client config, read from LIVESTORM_* env vars.
type Config struct {
	// APIToken (LIVESTORM_API_TOKEN).
	APIToken string
	// BaseURL (LIVESTORM_BASE_URL), default https://api.livestorm.co/v1.
	BaseURL string
	// Timeout (LIVESTORM_TIMEOUT, seconds), default 8.
	Timeout time.Duration
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{BaseURL: "https://api.livestorm.co/v1", Timeout: 8 * time.Second}
}

// ErrAuthentication is returned when Livestorm answers 401.
var ErrAuthentication = errors.New("Livestorm API authentication failed. Check the LIVESTORM_API_TOKEN credential.")

// APIError is a call Livestorm refused: its first error's detail/title (or message), the HTTP
// status and the whole body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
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

// Register reads LIVESTORM_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIToken = env.String("LIVESTORM_API_TOKEN", "")
	cfg.BaseURL = cmp.Or(env.String("LIVESTORM_BASE_URL", ""), cfg.BaseURL)
	cfg.Timeout = time.Duration(env.Int("LIVESTORM_TIMEOUT", 8)) * time.Second
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

func str(data map[string]any, key string) string {
	s, _ := data[key].(string)
	return s
}

// Request is any call; query may be nil, body is sent as JSON:API when not nil. Returns the whole
// JSON:API document.
func (c *Client) Request(ctx context.Context, method, path string, query url.Values, body any) (map[string]any, error) {
	req := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).Timeout(c.config.Timeout).
		Token(c.config.APIToken).Header("Accept", jsonAPI)
	if len(query) > 0 {
		req = req.Query(query)
	}
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		req = req.Body(raw, jsonAPI)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	if res.Status == http.StatusUnauthorized {
		return nil, ErrAuthentication
	}
	data, _ := res.JSON[map[string]any]()
	if res.Failed() {
		var first map[string]any
		if errs, ok := data["errors"].([]any); ok && len(errs) > 0 {
			first, _ = errs[0].(map[string]any)
		}
		message := cmp.Or(str(first, "detail"), str(first, "title"), str(data, "message"),
			fmt.Sprintf("Livestorm API error (HTTP %d).", res.Status))
		return nil, &APIError{Status: res.Status, Message: message, Body: data}
	}
	return data, nil
}

// Page is JSON:API paging (page[number], page[size]); zero means page 1 of 25.
type Page struct {
	Number, Size int
}

func (p Page) query() url.Values {
	return url.Values{
		"page[number]": {strconv.Itoa(cmp.Or(p.Number, 1))},
		"page[size]":   {strconv.Itoa(cmp.Or(p.Size, 25))},
	}
}

func (c *Client) one(ctx context.Context, path string) (map[string]any, error) {
	return c.write(ctx, http.MethodGet, path, nil)
}

// write returns the data member when it is an object, else the whole document.
func (c *Client) write(ctx context.Context, method, path string, body any) (map[string]any, error) {
	doc, err := c.Request(ctx, method, path, nil, body)
	if err != nil {
		return nil, err
	}
	if data, ok := doc["data"].(map[string]any); ok {
		return data, nil
	}
	return doc, nil
}

func (c *Client) many(ctx context.Context, path string, query url.Values) ([]map[string]any, error) {
	doc, err := c.Request(ctx, http.MethodGet, path, query, nil)
	if err != nil {
		return nil, err
	}
	var items []any
	switch data := doc["data"].(type) {
	case []any:
		items = data
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(data)) {
			items = append(items, data[k])
		}
	}
	rows := []map[string]any{}
	for _, item := range items {
		if row, ok := item.(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func (c *Client) remove(ctx context.Context, path string, query url.Values) error {
	_, err := c.Request(ctx, http.MethodDelete, path, query, nil)
	return err
}

// attributes keeps the non-empty pairs (key, value, key, value, ...).
func attributes(pairs ...string) map[string]any {
	attrs := map[string]any{}
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] != "" {
			attrs[pairs[i]] = pairs[i+1]
		}
	}
	return attrs
}

func (c *Client) Ping(ctx context.Context) (map[string]any, error) { return c.one(ctx, "/ping") }

func (c *Client) Organization(ctx context.Context) (map[string]any, error) {
	return c.one(ctx, "/organization")
}

// Events lists events, filtered by title when not empty.
func (c *Client) Events(ctx context.Context, title string, page Page) ([]map[string]any, error) {
	q := page.query()
	if title != "" {
		q.Set("filter[title]", title)
	}
	return c.many(ctx, "/events", q)
}

func (c *Client) Event(ctx context.Context, id string) (map[string]any, error) {
	return c.one(ctx, "/events/"+id)
}

// NewEvent is CreateEvent's input; empty fields aren't sent.
type NewEvent struct {
	Title, Slug, Description string
	// EstimatedDuration is in minutes.
	EstimatedDuration int
}

func (c *Client) CreateEvent(ctx context.Context, e NewEvent) (map[string]any, error) {
	attrs := attributes("title", e.Title, "slug", e.Slug, "description", e.Description)
	if e.EstimatedDuration > 0 {
		attrs["estimated_duration"] = e.EstimatedDuration
	}
	return c.write(ctx, http.MethodPost, "/events", map[string]any{"data": map[string]any{"type": "events", "attributes": attrs}})
}

// UpdateEvent changes the non-empty fields.
func (c *Client) UpdateEvent(ctx context.Context, id, title, description, slug string) (map[string]any, error) {
	attrs := attributes("title", title, "description", description, "slug", slug)
	return c.write(ctx, http.MethodPatch, "/events/"+id,
		map[string]any{"data": map[string]any{"type": "events", "id": id, "attributes": attrs}})
}

func (c *Client) DeleteEvent(ctx context.Context, id string) error {
	return c.remove(ctx, "/events/"+id, nil)
}

func (c *Client) EventPeople(ctx context.Context, id string, page Page) ([]map[string]any, error) {
	return c.many(ctx, "/events/"+id+"/people", page.query())
}

func (c *Client) Sessions(ctx context.Context, page Page) ([]map[string]any, error) {
	return c.many(ctx, "/sessions", page.query())
}

func (c *Client) Session(ctx context.Context, id string) (map[string]any, error) {
	return c.one(ctx, "/sessions/"+id)
}

// CreateSession adds a session to an event; estimatedStartedAt is ISO 8601, timezone an IANA
// name, empty ones aren't sent.
func (c *Client) CreateSession(ctx context.Context, eventID, estimatedStartedAt, timezone string) (map[string]any, error) {
	attrs := attributes("estimated_started_at", estimatedStartedAt, "timezone", timezone)
	return c.write(ctx, http.MethodPost, "/events/"+eventID+"/sessions",
		map[string]any{"data": map[string]any{"type": "sessions", "attributes": attrs}})
}

func (c *Client) DeleteSession(ctx context.Context, id string) error {
	return c.remove(ctx, "/sessions/"+id, nil)
}

func (c *Client) SessionPeople(ctx context.Context, id string, page Page) ([]map[string]any, error) {
	return c.many(ctx, "/sessions/"+id+"/people", page.query())
}

// RegisterToSession registers email (empty names aren't sent).
func (c *Client) RegisterToSession(ctx context.Context, id, email, firstName, lastName string) (map[string]any, error) {
	fields := attributes("email", email, "first_name", firstName, "last_name", lastName)
	return c.write(ctx, http.MethodPost, "/sessions/"+id+"/people",
		map[string]any{"data": map[string]any{"type": "people", "attributes": map[string]any{"fields": fields}}})
}

func (c *Client) UnregisterFromSession(ctx context.Context, id, email string) error {
	return c.remove(ctx, "/sessions/"+id+"/people", url.Values{"filter[email]": {email}})
}

func (c *Client) SessionChatMessages(ctx context.Context, id string, page Page) ([]map[string]any, error) {
	return c.many(ctx, "/sessions/"+id+"/chat-messages", page.query())
}

func (c *Client) SessionQuestions(ctx context.Context, id string, page Page) ([]map[string]any, error) {
	return c.many(ctx, "/sessions/"+id+"/questions", page.query())
}

func (c *Client) SessionRecordings(ctx context.Context, id string) ([]map[string]any, error) {
	return c.many(ctx, "/sessions/"+id+"/recordings", nil)
}

// People lists people, filtered by email when not empty.
func (c *Client) People(ctx context.Context, email string, page Page) ([]map[string]any, error) {
	q := page.query()
	if email != "" {
		q.Set("filter[email]", email)
	}
	return c.many(ctx, "/people", q)
}

func (c *Client) Person(ctx context.Context, id string) (map[string]any, error) {
	return c.one(ctx, "/people/"+id)
}

func (c *Client) Webhooks(ctx context.Context) ([]map[string]any, error) {
	return c.many(ctx, "/webhooks", nil)
}

// CreateWebhook subscribes targetURL to event: attendance, registration, session.started, ...
func (c *Client) CreateWebhook(ctx context.Context, targetURL, event string) (map[string]any, error) {
	return c.write(ctx, http.MethodPost, "/webhooks", map[string]any{"data": map[string]any{
		"type": "webhooks", "attributes": map[string]any{"target_url": targetURL, "event_name": event}}})
}

func (c *Client) DeleteWebhook(ctx context.Context, id string) error {
	return c.remove(ctx, "/webhooks/"+id, nil)
}
