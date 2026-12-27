# URL Shortener

A minimal URL shortener written in Go using only the standard library. Built as a
practice project for learning Go's `net/http`, JSON encoding, and hashing packages.

Long URLs are hashed with MD5, and the first 8 hex characters become the short
code. If another URL already holds that code, a longer slice of the hash is used,
so a code can be longer than 8 characters. The same URL always gets the same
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
{ "short_url": "0e4b9d4e" }
```

```bash
curl -X POST http://localhost:3000/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/some/very/long/path"}'
```

Returns `400 Bad Request` if the body is not valid JSON, is larger than 16 KiB,
or `url` is not an absolute `http` or `https` URL. If other URLs hold every possible
code of a URL, the answer is `500`, which practically never happens.

### `GET /redirect/{id}`

Redirects to the original URL with a `302 Found`.

```bash
curl -i http://localhost:3000/redirect/0e4b9d4e
```

Returns `404 Not Found` if the code is unknown.

## Code layout

Everything lives in `main.go`:

| Function | Purpose |
| --- | --- |
| `hashURL` | MD5-hashes the original URL and returns the hex digest |
| `createURL` | Picks a free code and stores the `URL` record in `urlDB` |
| `decodeURL` | Reads and validates the body of `POST /shorten` |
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
- **MD5** — used only to derive short codes; it is not a security measure, and
  codes can be predicted from the URL.
- **No settings** — the port is fixed at 3000.
- **Loose routing** — the handlers don't check the request method, and every
  unknown path answers `Hello, world!`.

## Tests

```bash
go test -race ./...
```

They cover many requests at the same time, two URLs that want the same short code,
unknown codes, and good and bad input. `-race` needs a C compiler. Without one, run
`go test ./...`.

## Possible next steps

- Swap the map for a real store (SQLite, Redis, Postgres)
- Return the full short URL (`http://host/redirect/{id}`) rather than just the code
