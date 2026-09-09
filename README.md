# URL Shortener

A minimal URL shortener written in Go using only the standard library. Built as a
practice project for learning Go's `net/http`, JSON encoding, and hashing packages.

Long URLs are hashed with MD5, and the first 8 hex characters become the short
code. Mappings are kept in an in-memory map, so they are lost when the process
exits.

## Requirements

- Go 1.27 or newer (see `go.mod`)

No third-party dependencies.

## Running

```bash
go run main.go
```

The server listens on port **3000**:

```
Starting URL shortner....
Starting server on port 3000....
```

To build a binary instead:

```bash
go build -o url_shortner
./url_shortner
```

## API

### `GET /`

Health check. Returns the plain text `Hello, world!`.

```bash
curl http://localhost:3000/
```

### `POST /shorten`

Creates a short code for a URL.

Request body:

```json
{ "url": "https://example.com/some/very/long/path" }
```

Response:

```json
{ "short_url": "3f8a1c9d" }
```

```bash
curl -X POST http://localhost:3000/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/some/very/long/path"}'
```

Returns `400 Bad Request` if the body is not valid JSON.

### `GET /redirect/{id}`

Redirects to the original URL with a `302 Found`.

```bash
curl -i http://localhost:3000/redirect/3f8a1c9d
```

Returns `404 Not Found` if the code is unknown.

## Code layout

Everything lives in `main.go`:

| Function | Purpose |
| --- | --- |
| `generateShortURL` | MD5-hashes the original URL and returns the first 8 hex chars |
| `createURL` | Generates a code and stores the `URL` record in `urlDB` |
| `getURL` | Looks up a record by id, returning an error if absent |
| `RootHandler` | Handles `GET /` |
| `ShortUrlHandler` | Handles `POST /shorten` |
| `redirectUrlHandler` | Handles `GET /redirect/{id}` |

The stored record is:

```go
type URL struct {
	ID           string    `json:"id"`
	OriginalURL  string    `json:"original_url"`
	ShortURL     string    `json:"short_url"`
	CreationDate time.Time `json:"creation_date"`
}
```

## Known limitations

This is a learning project, not production code:

- **No persistence** — `urlDB` is an in-memory map; all links vanish on restart.
- **Not concurrency-safe** — the map is written from HTTP handlers without a
  mutex, so concurrent requests can trigger a data race.
- **No input validation** — an empty or non-URL string is accepted and shortened.
- **Debug output** — `generateShortURL` prints the hasher and hash to stdout.
- **MD5 truncation** — 8 hex chars from MD5 invites collisions and is not
  cryptographically meaningful here.
- **Missing `return`** — in `redirectUrlHandler`, `http.Error` is not followed by
  a `return`, so a lookup failure also attempts a redirect to an empty URL.

## Possible next steps

- Swap the map for a real store (SQLite, Redis, Postgres)
- Guard the store with `sync.RWMutex` or use `sync.Map`
- Validate incoming URLs with `net/url.ParseRequestURI`
- Return the full short URL (`http://host/redirect/{id}`) rather than just the code
- Add tests for `generateShortURL`, `createURL`, and the handlers
