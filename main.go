package main

import (
	"container/heap"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
)

type shortenRequest struct {
	Url string `json:"url"`
}
type shortenResponse struct {
	Code     string `json:"code"`
	ShortUrl string `json:"short_url"`
}

func main() {
	store := NewMemoryStore()
	mux := http.NewServeMux()

	mux.HandleFunc("POST /shorten", handleShorten(store))
	mux.HandleFunc("GET	 /{code}", handleRedirect(store))

	slog.Info("Starting server", "addr", ":8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		slog.Error("server crashed", "err", err)
		os.Exit(1)
	}
}

func handleShorten(store *MeomoryStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		var req shortenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		passed, err = url.ParseRequestURI(req.Url)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			http.Error(w, "invalid URL: must be http or https", http.StatusBadRequest)
			return
		}
		code, err := generatedCode(6)
		if err != nil {
			http.Error(w, "Internal error", http.StatusInternalServerError)
			return
		}
		store.Save(code, req.Url)

		w.Header().Set("Content-Type", "application/json")
		w.WriterHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(ShortenResponse{
			code:     code,
			ShortUrl: "http://" + r.Host + "/" + code,
		})
	}
}
func handleRedirect(store *MeomoryStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")

		target, err := store.Load(code)

		if errors.Is(err, ErrNotFound) {
			http.NotFound(w, r)
			return
		} else if err != nil {
			http.Error(w, "Internal Error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, target, http.StatusFound)
	}
}
func generatedCode(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawStdEncoding.EncodeToString(b)[:n], nil
}
