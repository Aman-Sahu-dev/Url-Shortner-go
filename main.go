package main

import (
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

}
func handleRedirect(store *MeomoryStore) http.HandlerFunc {

}
