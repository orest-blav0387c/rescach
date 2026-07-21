package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ErrMiss is returned when no live entry exists for a request key.
var ErrMiss = errors.New("cache miss")

// Entry is one cached JSON response plus its retention window.
type Entry struct {
	Key       string    `json:"key"`
	Digest    string    `json:"digest"`
	Body      []byte    `json:"body"`
	StoredAt  time.Time `json:"stored_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Expired reports whether the entry is past its deadline at now.
func (e Entry) Expired(now time.Time) bool {
	return !now.Before(e.ExpiresAt)
}

// Cache stores JSON responses on disk keyed by a request hash.
type Cache struct {
	dir string
	ttl time.Duration
	now func() time.Time
}

// NewCache prepares a cache rooted at dir with the given TTL.
func NewCache(dir string, ttl time.Duration) (*Cache, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("cache dir is required")
	}
	if ttl <= 0 {
		return nil, errors.New("ttl must be positive")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Cache{dir: dir, ttl: ttl, now: time.Now}, nil
}

// HashKey derives the on-disk digest for a request key.
func HashKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])[:32]
}

func (c *Cache) pathFor(key string) string {
	return filepath.Join(c.dir, HashKey(key)+".json")
}

// Put validates and stores a JSON body for key.
func (c *Cache) Put(key string, body []byte) (Entry, error) {
	if strings.TrimSpace(key) == "" {
		return Entry{}, errors.New("key is required")
	}
	if !json.Valid(body) {
		return Entry{}, errors.New("body is not valid JSON")
	}
	stamp := c.now().UTC()
	entry := Entry{
		Key:       key,
		Digest:    HashKey(key),
		Body:      body,
		StoredAt:  stamp,
		ExpiresAt: stamp.Add(c.ttl),
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		return Entry{}, err
	}
	path := c.pathFor(key)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return Entry{}, err
	}
	if err := os.Rename(tmp, path); err != nil {
		return Entry{}, err
	}
	return entry, nil
}

// Get returns a live entry, removing it when the TTL has passed.
func (c *Cache) Get(key string) (Entry, error) {
	if strings.TrimSpace(key) == "" {
		return Entry{}, errors.New("key is required")
	}
	path := c.pathFor(key)
	entry, err := readEntry(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Entry{}, ErrMiss
		}
		return Entry{}, err
	}
	if entry.Expired(c.now().UTC()) {
		_ = os.Remove(path)
		return Entry{}, ErrMiss
	}
	return entry, nil
}
