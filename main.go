package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type URL struct {
	ID           string    `json:"id"`
	OriginalURL  string    `json:"original_url"`
	ShortURL     string    `json:"short_url"`
	CreationDate time.Time `json:"creation_date"`
}

// urlMu guards urlDB, which every request handler reads or writes.
var (
	urlMu sync.RWMutex
	urlDB = make(map[string]URL)
)

const shortCodeLen = 8

func hashURL(originalURL string) string {
	hasher := md5.New()
	hasher.Write([]byte(originalURL)) // it converts the originalURL string to a byte slice
	fmt.Println("hasher: ", hasher)
	data := hasher.Sum(nil)
	hash := hex.EncodeToString(data)
	fmt.Println("final string: ", hash[:shortCodeLen])
	return hash
}

// createURL stores originalURL under the shortest prefix of its hash that no
// other URL has taken. Links are never removed, so the same URL walks the same
// prefixes and gets the same code back.
func createURL(originalURL string) (string, error) {
	hash := hashURL(originalURL)

	urlMu.Lock()
	defer urlMu.Unlock()

	for n := shortCodeLen; n <= len(hash); n++ {
		code := hash[:n]
		existing, taken := urlDB[code]
		if taken && existing.OriginalURL != originalURL {
			continue
		}
		if !taken {
			urlDB[code] = URL{
				ID:           code, // using the short URL as the ID for simplicity
				OriginalURL:  originalURL,
				ShortURL:     code,
				CreationDate: time.Now(),
			}
		}
		return code, nil
	}

	return "", errors.New("no free short code")
}

func getURL(id string) (URL, error) {
	urlMu.RLock()
	defer urlMu.RUnlock()
	url, ok := urlDB[id]
	if !ok {
		return URL{}, errors.New("URL not found")
	}
	return url, nil
}

func RootHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, world!")
}

func ShortUrlHandler(w http.ResponseWriter, r *http.Request) {
	var data struct {
		URL string `json:"url"`
	}

	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	shortURL_, err := createURL(data.URL)
	if err != nil {
		fmt.Println("Error creating short URL: ", err)
		http.Error(w, "Could not create short URL", http.StatusInternalServerError)
		return
	}
	response := struct {
		ShortURL string `json:"short_url"`
	}{ShortURL: shortURL_}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func redirectUrlHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/redirect/"):]
	url, err := getURL(id)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, url.OriginalURL, http.StatusFound)
}

func main() {
	fmt.Println("Starting URL shortner....")

	// Register the handler function to handle all requests to the root URL ("/")
	http.HandleFunc("/", RootHandler)
	http.HandleFunc("/shorten", ShortUrlHandler)
	http.HandleFunc("/redirect/", redirectUrlHandler)

	// Start the HTTP server on port 8080
	fmt.Println("Starting server on port 3000....")
	err := http.ListenAndServe(":3000", nil)

	if err != nil {
		fmt.Println("Error on starting server: ", err)
	}
}
