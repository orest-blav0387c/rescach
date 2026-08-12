package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func newTestCache(t *testing.T) (*Cache, *time.Time) {
	t.Helper()
	c, err := NewCache(t.TempDir(), 10*time.Minute)
	if err != nil {
		t.Fatalf("NewCache: %v", err)
	}
	clock := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return clock }
	return c, &clock
}

func TestPutGetRoundTrip(t *testing.T) {
	c, _ := newTestCache(t)
	if _, err := c.Put("GET /a", []byte(`{"n":1}`)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	entry, err := c.Get("GET /a")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if string(entry.Body) != `{"n":1}` {
		t.Fatalf("body = %s", entry.Body)
	}
	if entry.Digest != HashKey("GET /a") {
		t.Fatalf("digest = %s", entry.Digest)
	}
}

func TestGetExpiresEntry(t *testing.T) {
	c, clock := newTestCache(t)
	if _, err := c.Put("GET /b", []byte(`{}`)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	*clock = clock.Add(11 * time.Minute)
	if _, err := c.Get("GET /b"); err != ErrMiss {
		t.Fatalf("err = %v, want ErrMiss", err)
	}
}

func TestPutRejectsBadInput(t *testing.T) {
	c, _ := newTestCache(t)
	if _, err := c.Put("GET /c", []byte("nope")); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
	if _, err := c.Put("   ", []byte(`{}`)); err == nil {
		t.Fatal("expected error for empty key")
	}
}

func TestKeysSortedAndLive(t *testing.T) {
	c, _ := newTestCache(t)
	for _, k := range []string{"GET /z", "GET /a"} {
		if _, err := c.Put(k, []byte(`1`)); err != nil {
			t.Fatalf("Put(%s): %v", k, err)
		}
	}
	keys, err := c.Keys()
	if err != nil {
		t.Fatalf("Keys: %v", err)
	}
	if strings.Join(keys, ",") != "GET /a,GET /z" {
		t.Fatalf("keys = %v", keys)
	}
}

func TestRunPutThenGet(t *testing.T) {
	dir := t.TempDir()
	base := []string{"--dir", dir, "--ttl", "5m", "--key", "GET /api"}
	var out bytes.Buffer
	put := append(append([]string{}, base...), "put")
	if err := run(put, strings.NewReader(`{"ok":true}`), &out); err != nil {
		t.Fatalf("run put: %v", err)
	}
	out.Reset()
	get := append(append([]string{}, base...), "get")
	if err := run(get, strings.NewReader(""), &out); err != nil {
		t.Fatalf("run get: %v", err)
	}
	if !strings.Contains(out.String(), `"ok":true`) {
		t.Fatalf("stdout = %q", out.String())
	}
}

func TestRunRejectsUnknownCommand(t *testing.T) {
	args := []string{"--dir", t.TempDir(), "nope"}
	if err := run(args, strings.NewReader(""), &bytes.Buffer{}); err == nil {
		t.Fatal("expected error for unknown command")
	}
}
