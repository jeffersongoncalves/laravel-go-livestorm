package livestorm_test

import (
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-livestorm"
)

func client() *livestorm.Client {
	cfg := livestorm.DefaultConfig()
	cfg.APIToken = "tok"
	return livestorm.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{livestorm.New()}})
	http := httpclienttest.New(app).
		Respond("*/events?*", httpclienttest.JSON(map[string]any{"data": []any{map[string]any{"id": "e1"}, map[string]any{"id": "e2"}}, "meta": map[string]any{}})).
		Respond("*", httpclienttest.JSON(map[string]any{"data": map[string]any{"id": "p1", "type": "people"}}))
	ctx := app.Context()
	c := client()

	if events, err := c.Events(ctx, "Demo", livestorm.Page{}); err != nil || len(events) != 2 {
		t.Fatalf("events = %v, %v", events, err)
	}
	if person, err := c.RegisterToSession(ctx, "s1", "ann@acme.com", "Ann", ""); err != nil || person["id"] != "p1" {
		t.Fatalf("person = %v, %v", person, err)
	}
	if err := c.UnregisterFromSession(ctx, "s1", "ann@acme.com"); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	if sent[0].URL != "https://api.livestorm.co/v1/events?filter%5Btitle%5D=Demo&page%5Bnumber%5D=1&page%5Bsize%5D=25" ||
		!sent[0].HasHeader("Authorization", "Bearer tok") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	body, _ := sent[1].JSON[map[string]any]()
	if !sent[1].HasHeader("Content-Type", "application/vnd.api+json") || !reflect.DeepEqual(body, map[string]any{"data": map[string]any{
		"type": "people", "attributes": map[string]any{"fields": map[string]any{"email": "ann@acme.com", "first_name": "Ann"}}}}) {
		t.Errorf("sent[1] = %v %v", sent[1].Header, body)
	}
	if sent[2].Method != "DELETE" || sent[2].URL != "https://api.livestorm.co/v1/sessions/s1/people?filter%5Bemail%5D=ann%40acme.com" {
		t.Errorf("sent[2] = %s %s", sent[2].Method, sent[2].URL)
	}
}

func TestErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).
		Respond("*/ping", httpclienttest.Status(401)).
		Respond("*", httpclienttest.JSON(map[string]any{"errors": []any{map[string]any{"title": "Not Found", "detail": "Event not found"}}}).WithStatus(404))
	ctx := app.Context()
	c := client()

	if _, err := c.Ping(ctx); !errors.Is(err, livestorm.ErrAuthentication) {
		t.Errorf("ping err = %v", err)
	}
	_, err := c.Event(ctx, "nope")
	var api *livestorm.APIError
	if !errors.As(err, &api) || api.Status != 404 || api.Message != "Event not found" {
		t.Errorf("err = %v", err)
	}
}
