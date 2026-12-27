package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

func postShorten(body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	ShortUrlHandler(rec, httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(body)))
	return rec
}

func getRedirect(code string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	redirectUrlHandler(rec, httptest.NewRequest(http.MethodGet, "/redirect/"+code, nil))
	return rec
}

// shorten returns the code for url, failing the test on any other outcome.
func shorten(t *testing.T, url string) string {
	t.Helper()

	rec := postShorten(fmt.Sprintf(`{"url":%q}`, url))
	var res struct {
		ShortURL string `json:"short_url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || rec.Code != http.StatusOK {
		t.Errorf("shorten %s: status %d, body %q", url, rec.Code, rec.Body)
	}

	return res.ShortURL
}

func resetDB(t *testing.T) {
	t.Helper()
	clear(urlDB)
	t.Cleanup(func() { clear(urlDB) })
}

func TestConcurrentShortenAndRedirect(t *testing.T) {
	resetDB(t)
	var wg sync.WaitGroup

	for client := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 100 {
				url := fmt.Sprintf("https://example.com/%d/%d", client, i)
				if got := getRedirect(shorten(t, url)).Header().Get("Location"); got != url {
					t.Errorf("redirect = %q, want %q", got, url)
				}
			}
		}()
	}
	wg.Wait()
}

// takenBy stores another URL under code, which forces a collision.
func takenBy(code string) {
	urlDB[code] = URL{ID: code, OriginalURL: "https://other.example", ShortURL: code}
}

func md5Hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestCollisionUsesLongerCode(t *testing.T) {
	resetDB(t)
	const url = "https://example.com/mine"
	hash := md5Hex(url)
	takenBy(hash[:8])
	takenBy(hash[:9])

	code := shorten(t, url)

	if code != hash[:10] {
		t.Errorf("code = %q, want %q", code, hash[:10])
	}
	if got := getRedirect(hash[:8]).Header().Get("Location"); got != "https://other.example" {
		t.Errorf("first owner now redirects to %q", got)
	}
	if got := getRedirect(code).Header().Get("Location"); got != url {
		t.Errorf("new code redirects to %q", got)
	}
	if again := shorten(t, url); again != code {
		t.Errorf("same URL got %q then %q", code, again)
	}
}

func TestEveryPrefixTakenAnswers500(t *testing.T) {
	resetDB(t)
	const url = "https://example.com/mine"
	hash := md5Hex(url)
	for n := 8; n <= len(hash); n++ {
		takenBy(hash[:n])
	}

	rec := postShorten(`{"url":"` + url + `"}`)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, body %q; want 500", rec.Code, rec.Body)
	}
}

func TestUnknownCodeWritesOnlyThe404(t *testing.T) {
	resetDB(t)

	rec := getRedirect("missing")

	if rec.Code != http.StatusNotFound || rec.Body.String() != "Invalid request\n" {
		t.Errorf("status %d, body %q", rec.Code, rec.Body)
	}
	if got := rec.Header().Get("Location"); got != "" {
		t.Errorf("Location = %q, want none", got)
	}
}

func TestRequestsPrintNothing(t *testing.T) {
	resetDB(t)
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = write
	defer func() { os.Stdout = stdout }()

	getRedirect(shorten(t, "https://example.com"))
	write.Close()

	if out, err := io.ReadAll(read); err != nil || len(out) != 0 {
		t.Errorf("stdout = %q, %v; want nothing", out, err)
	}
}

func TestShortenRejectsBadInput(t *testing.T) {
	bodies := map[string]string{
		"empty body":       ``,
		"not JSON":         `nope`,
		"null":             `null`,
		"missing url":      `{}`,
		"wrong type":       `{"url":5}`,
		"empty url":        `{"url":""}`,
		"relative":         `{"url":"/path"}`,
		"no scheme":        `{"url":"example.com"}`,
		"javascript":       `{"url":"javascript:alert(1)"}`,
		"ftp":              `{"url":"ftp://example.com"}`,
		"no host":          `{"url":"http://"}`,
		"port only":        `{"url":"http://:80"}`,
		"opaque":           `{"url":"http:example.com"}`,
		"newline":          `{"url":"http://example.com/\r\nX: y"}`,
		"oversized":        `{"url":"https://example.com/` + strings.Repeat("a", 1<<20) + `"}`,
		"oversized suffix": `{"url":"https://example.com"}` + strings.Repeat(" ", 1<<20),
	}

	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			resetDB(t)

			rec := postShorten(body)

			if rec.Code != http.StatusBadRequest || len(urlDB) != 0 {
				t.Errorf("status %d, %d links stored; want 400 and none", rec.Code, len(urlDB))
			}
		})
	}
}

func TestShortenAcceptsAbsoluteHTTPURLs(t *testing.T) {
	urls := []string{
		"http://example.com",
		"HTTPS://example.com/a?b=c&d='e'#f",
		"http://[::1]:8080/",
		"https://example.com/héllo/世界",
	}

	for _, url := range urls {
		resetDB(t)
		if code := shorten(t, url); len(code) != 8 {
			t.Errorf("%s: code %q, want 8 characters", url, code)
		}
	}
}
