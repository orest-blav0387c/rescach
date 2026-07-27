package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SweepResult summarises one eviction pass.
type SweepResult struct {
	Scanned int `json:"scanned"`
	Removed int `json:"removed"`
	Kept    int `json:"kept"`
}

// Sweep removes expired entries and reports what it touched.
func (c *Cache) Sweep() (SweepResult, error) {
	var res SweepResult
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return res, err
	}
	now := c.now().UTC()
	for _, de := range entries {
		if de.IsDir() || !strings.HasSuffix(de.Name(), ".json") {
			continue
		}
		res.Scanned++
		path := filepath.Join(c.dir, de.Name())
		entry, err := readEntry(path)
		if err != nil || entry.Expired(now) {
			_ = os.Remove(path)
			res.Removed++
			continue
		}
		res.Kept++
	}
	return res, nil
}

// Keys lists live request keys in lexical order.
func (c *Cache) Keys() ([]string, error) {
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return nil, err
	}
	now := c.now().UTC()
	keys := make([]string, 0, len(entries))
	for _, de := range entries {
		if de.IsDir() || !strings.HasSuffix(de.Name(), ".json") {
			continue
		}
		entry, err := readEntry(filepath.Join(c.dir, de.Name()))
		if err != nil || entry.Expired(now) {
			continue
		}
		keys = append(keys, entry.Key)
	}
	sort.Strings(keys)
	return keys, nil
}

func readEntry(path string) (Entry, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Entry{}, err
	}
	var entry Entry
	if err := json.Unmarshal(raw, &entry); err != nil {
		return Entry{}, err
	}
	return entry, nil
}
