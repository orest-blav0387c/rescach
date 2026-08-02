package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "rescach: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("rescach", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("dir", "cache", "cache directory")
	ttl := fs.Duration("ttl", 10*time.Minute, "entry lifetime")
	key := fs.String("key", "", "request key")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: rescach [flags] put|get|sweep|keys")
	}
	cache, err := NewCache(*dir, *ttl)
	if err != nil {
		return err
	}
	switch fs.Arg(0) {
	case "put":
		body, err := io.ReadAll(stdin)
		if err != nil {
			return err
		}
		entry, err := cache.Put(*key, body)
		if err != nil {
			return err
		}
		return emit(stdout, entry)
	case "get":
		entry, err := cache.Get(*key)
		if err != nil {
			return err
		}
		_, err = stdout.Write(append(entry.Body, '\n'))
		return err
	case "sweep":
		res, err := cache.Sweep()
		if err != nil {
			return err
		}
		return emit(stdout, res)
	case "keys":
		keys, err := cache.Keys()
		if err != nil {
			return err
		}
		for _, k := range keys {
			fmt.Fprintln(stdout, k)
		}
		return nil
	default:
		return fmt.Errorf("unknown command %q", fs.Arg(0))
	}
}

func emit(w io.Writer, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(raw))
	return err
}
