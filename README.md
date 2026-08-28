# rescach

Repeated JSON GETs burn time upstream and on the client. This keeps the
response body on disk under a hash of the request key, so the second lookup is
a file read. TTL is per entry; eviction is lazy on read plus explicit.

## How it behaves

- request key is hashed with SHA-256, first 32 hex chars name the entry file
- `--ttl` bounds entry lifetime, default `10m`, must be positive
- bodies are checked with `encoding/json` before anything hits disk
- writes land in `<digest>.json.tmp` then rename into place
- `get` drops an expired entry on the way out and reports a miss
- `sweep` walks the directory once and removes every entry past its deadline
- `keys` prints live keys, sorted, one per line

## Usage

    rescache --dir cache --ttl 10m --key "GET /api/items?page=2" put < body.json
    rescache --dir cache --ttl 10m --key "GET /api/items?page=2" get > body.json
    rescache --dir cache --ttl 10m sweep
    rescache --dir cache keys

`put` echoes stored entry metadata as JSON. `get` writes the cached body to
stdout. A miss prints `rescach: cache miss` and exits 1.

## Caveats

- no locking: two writers on one key race on the rename, last wins
- TTL is not refreshed on read; entries are written once and age out
- the directory is trusted, so a hand-edited entry can serve anything
- no size cap; run `sweep` from cron if the key space is unbounded

## Tests

    go test ./...
