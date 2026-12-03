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
}
