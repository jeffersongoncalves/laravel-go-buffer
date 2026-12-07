package buffer_test

import (
	"errors"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-buffer"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{buffer.New()}}, laraveltest.Env(map[string]string{
		"BUFFER_ACCESS_TOKEN": "tok",
	}))
	return client, httpclienttest.New(client)
}

func TestCallsTheAPI(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"success": true}))
	ctx := client.Context()
	b := buffer.From(ctx)
	if _, err := b.Profiles().List(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Updates().Pending(ctx, "p1", buffer.Page{Count: 5}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Updates().Create(ctx, buffer.NewUpdate{ProfileIDs: []string{"p1", "p2"}, Text: "Hello", Now: true}); err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	if sent[0].URL != "https://api.bufferapp.com/1/profiles.json" || sent[0].Header.Get("Authorization") != "Bearer tok" {
		t.Errorf("profiles = %s %v", sent[0].URL, sent[0].Header)
	}
	if sent[1].URL != "https://api.bufferapp.com/1/profiles/p1/updates/pending.json?count=5" {
		t.Errorf("pending = %s", sent[1].URL)
	}
	if sent[2].URL != "https://api.bufferapp.com/1/updates/create.json" ||
		string(sent[2].Body) != "now=true&profile_ids%5B%5D=p1&profile_ids%5B%5D=p2&text=Hello" {
		t.Errorf("create = %s %s", sent[2].URL, sent[2].Body)
	}
}

func TestReportsErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"error": "Permission denied"}).WithStatus(403))
	ctx := client.Context()
	var apiErr *buffer.APIError
	if _, err := buffer.From(ctx).Updates().Share(ctx, "u1"); !errors.As(err, &apiErr) || apiErr.Status != 403 || apiErr.Message != "Permission denied" {
		t.Errorf("share = %v", err)
	}
}
