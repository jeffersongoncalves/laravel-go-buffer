// Package buffer is a Buffer API client for Laravel for Go: user, profiles and schedules, pending
// and sent updates, and creating, editing, sharing, deleting and shuffling posts.
package buffer

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// APIError is a refused call: error (or message), the HTTP status and the whole JSON body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return "buffer: " + e.Message }

// Result is an API answer.
type Result = map[string]any

// Config holds the package settings.
type Config struct {
	// AccessToken is BUFFER_ACCESS_TOKEN, sent as a bearer token.
	AccessToken string
	// BaseURL is BUFFER_BASE_URL, default https://api.bufferapp.com/1.
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{BaseURL: "https://api.bufferapp.com/1"} }

// Page pages pending/sent updates; zero fields aren't sent.
type Page struct {
	Page, Count int
	// Since is a Unix timestamp.
	Since int64
}

// NewUpdate is a new post for Updates.Create.
type NewUpdate struct {
	ProfileIDs []string
	Text       string
	// ScheduledAt is ISO 8601 or a Unix timestamp.
	ScheduledAt       string
	Now, Top, Shorten bool
}

// Buffer is the API client.
type Buffer struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Buffer {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Buffer{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Buffer { return &Buffer{config: cfg} }

// Register reads BUFFER_*.
func (b *Buffer) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.AccessToken = env.String("BUFFER_ACCESS_TOKEN", "")
	cfg.BaseURL = env.String("BUFFER_BASE_URL", cfg.BaseURL)
	for _, c := range b.configure {
		c(&cfg)
	}
	b.config = cfg
	app.Services(b)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Buffer { return laravel.ServicesOf[*Buffer](ctx) }

func (b *Buffer) http() *httpclient.Client {
	return httpclient.BaseURL(strings.TrimRight(b.config.BaseURL, "/")).Token(b.config.AccessToken).AcceptJSON()
}

func decode(res *httpclient.Response, err error) (Result, error) {
	if err != nil {
		return nil, err
	}
	var body Result
	_ = json.Unmarshal(res.Body, &body)
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("Buffer API error (HTTP %d).", res.Status), Body: body}
		if m, ok := body["error"].(string); ok {
			e.Message = m
		} else if m, ok := body["message"].(string); ok {
			e.Message = m
		}
		return nil, e
	}
	return body, nil
}

// Get reads a path.
func (b *Buffer) Get(ctx context.Context, path string, query url.Values) (Result, error) {
	return decode(b.http().Query(query).Get(ctx, path))
}

// Post posts a form body.
func (b *Buffer) Post(ctx context.Context, path string, form url.Values) (Result, error) {
	return decode(b.http().Form(form).Post(ctx, path))
}

// Info returns /info/configuration.json.
func (b *Buffer) Info(ctx context.Context) (Result, error) {
	return b.Get(ctx, "/info/configuration.json", nil)
}

// User returns the token's user.
func (b *Buffer) User(ctx context.Context) (Result, error) { return b.Get(ctx, "/user.json", nil) }

// Deauthorize revokes the token.
func (b *Buffer) Deauthorize(ctx context.Context) (Result, error) {
	return b.Post(ctx, "/user/deauthorize.json", nil)
}

// Profiles reads social profiles.
func (b *Buffer) Profiles() Profiles { return Profiles{b} }

// Updates manages posts ("updates").
func (b *Buffer) Updates() Updates { return Updates{b} }

// Profiles reads social profiles.
type Profiles struct{ b *Buffer }

// List lists profiles.
func (p Profiles) List(ctx context.Context) (Result, error) {
	return p.b.Get(ctx, "/profiles.json", nil)
}

// Get returns one profile.
func (p Profiles) Get(ctx context.Context, id string) (Result, error) {
	return p.b.Get(ctx, "/profiles/"+id+".json", nil)
}

// Schedules returns a profile's posting schedules.
func (p Profiles) Schedules(ctx context.Context, id string) (Result, error) {
	return p.b.Get(ctx, "/profiles/"+id+"/schedules.json", nil)
}

// Updates manages posts.
type Updates struct{ b *Buffer }

func (p Page) query() url.Values {
	q := url.Values{}
	if p.Page != 0 {
		q.Set("page", strconv.Itoa(p.Page))
	}
	if p.Count != 0 {
		q.Set("count", strconv.Itoa(p.Count))
	}
	if p.Since != 0 {
		q.Set("since", strconv.FormatInt(p.Since, 10))
	}
	return q
}

// Get returns one update.
func (u Updates) Get(ctx context.Context, id string) (Result, error) {
	return u.b.Get(ctx, "/updates/"+id+".json", nil)
}

// Pending lists a profile's queued updates.
func (u Updates) Pending(ctx context.Context, profileID string, page Page) (Result, error) {
	return u.b.Get(ctx, "/profiles/"+profileID+"/updates/pending.json", page.query())
}

// Sent lists a profile's sent updates.
func (u Updates) Sent(ctx context.Context, profileID string, page Page) (Result, error) {
	return u.b.Get(ctx, "/profiles/"+profileID+"/updates/sent.json", page.query())
}

// Create creates a post on one or more profiles.
func (u Updates) Create(ctx context.Context, update NewUpdate) (Result, error) {
	form := url.Values{"profile_ids[]": update.ProfileIDs, "text": {update.Text}}
	if update.ScheduledAt != "" {
		form.Set("scheduled_at", update.ScheduledAt)
	}
	for key, on := range map[string]bool{"now": update.Now, "top": update.Top, "shorten": update.Shorten} {
		if on {
			form.Set(key, "true")
		}
	}
	return u.b.Post(ctx, "/updates/create.json", form)
}

// Update edits a post's text (and schedule when scheduledAt isn't empty).
func (u Updates) Update(ctx context.Context, id, text, scheduledAt string) (Result, error) {
	form := url.Values{"text": {text}}
	if scheduledAt != "" {
		form.Set("scheduled_at", scheduledAt)
	}
	return u.b.Post(ctx, "/updates/"+id+"/update.json", form)
}

// Share publishes a post now.
func (u Updates) Share(ctx context.Context, id string) (Result, error) {
	return u.b.Post(ctx, "/updates/"+id+"/share.json", nil)
}

// Destroy deletes a post.
func (u Updates) Destroy(ctx context.Context, id string) (Result, error) {
	return u.b.Post(ctx, "/updates/"+id+"/destroy.json", nil)
}

// Shuffle shuffles a profile's queue.
func (u Updates) Shuffle(ctx context.Context, profileID string) (Result, error) {
	return u.b.Post(ctx, "/profiles/"+profileID+"/updates/shuffle.json", nil)
}
