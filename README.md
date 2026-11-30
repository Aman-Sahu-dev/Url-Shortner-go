# URL Shortener in Go

A simple, lightweight URL shortener built in Go. I created this project as a hands-on exercise to learn and practice Go fundamentals, including HTTP servers, routing, concurrency safety, and standard library packages.

## Features

- **Shorten URLs**: Accepts a long URL and generates a unique short code.
- **Instant Redirection**: Redirects short links to their original destinations.
- **Zero External Dependencies**: Built entirely using Go's standard library (`net/http`, `encoding/json`, `sync`, etc.).

## Prerequisites

- [Go](https://go.dev) (version 1.21 or higher recommended)

## Getting Started

1. **Clone the repository:**
   ```bash
   git clone git@github.com:Aman-Sahu-dev/Url-Shortner-go.git
   cd Url-Shortner-go
   ```

2. **Run the server:**
   ```bash
   go run main.go
   ```
   The server will start on `http://localhost:8080`.

## Usage

### 1. Shorten a URL
Send a `POST` request with the URL you want to shorten:

```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com"}'
```

**Example Response:**
```json
{
  "short_url": "http://localhost:8080/abc123"
}
```

### 2. Redirect to Original URL
Open the generated short URL in your browser or test it with `curl`:

```bash
curl -i http://localhost:8080/abc123
```

## What I Learned

- Setting up an HTTP server and handling routes with `net/http`
- Encoding and decoding JSON payloads
- Managing shared state safely using maps and mutexes (`sync.RWMutex`)
- Structuring a clean Go module with `go.mod`

## Future Improvements

- [ ] Add persistent storage (SQLite or PostgreSQL)
- [ ] Validate incoming URLs before shortening
- [ ] Add custom short link aliases
- [ ] Track click counts and basic analytics
