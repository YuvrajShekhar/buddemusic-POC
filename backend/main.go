// Command title-matcher is a tiny demo service: given a messy song title
// (the way a sub-publisher's own system might spell it), it finds the
// closest title in a small in-house catalog and reports how confident the
// match is.
//
// Deliberately small: one file, standard library only, no database. The
// interesting part is the matching logic, not the plumbing around it.
package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"unicode"
)

//go:embed all:web/dist
var webFS embed.FS

// --- catalog -----------------------------------------------------------

type Work struct {
	Title  string `json:"title"`
	Writer string `json:"writer"`
	ISWC   string `json:"iswc"`
}

var catalog = []Work{
	{"Midnight Static", "Anna Voss", "T-070123456-1"},
	{"Paper Cities", "Jonas Krieger", "T-070234567-2"},
	{"Low Light", "Malin Ostergaard", "T-070345678-3"},
	{"Everyday Machines", "Dez Adeyemi", "T-070456789-4"},
	{"Glass & Gasoline", "Sofia Reyes", "T-070567890-5"},
	{"The Slow Fade", "Anna Voss", "T-070678901-6"},
	{"Nine Lives", "Priya Chandran", ""},
	{"Amber Season", "Jonas Krieger", "T-070789012-7"},
}

// --- matching ------------------------------------------------------------
//
// Sub-publishers export titles from their own systems, so exact string
// matching is unreliable ("Paper Citiez" vs "Paper Cities"). Normalize
// aggressively, then score similarity by edit distance. A match below the
// confidence threshold is reported as "no confident match" rather than
// guessed - a wrong auto-match is worse than one a human has to check.

const confidenceThreshold = 0.80

func normalize(title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		case r == '&':
			b.WriteString(" and ")
		default:
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func levenshtein(a, b []rune) int {
	la, lb := len(a), len(b)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			curr[j] = min3(prev[j]+1, curr[j-1]+1, prev[j-1]+cost)
		}
		prev, curr = curr, prev
	}
	return prev[lb]
}

func min3(a, b, c int) int {
	m := a
	if b < m {
		m = b
	}
	if c < m {
		m = c
	}
	return m
}

func similarity(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	maxLen := len(ra)
	if len(rb) > maxLen {
		maxLen = len(rb)
	}
	if maxLen == 0 {
		return 1
	}
	return 1 - float64(levenshtein(ra, rb))/float64(maxLen)
}

type Candidate struct {
	Work       Work    `json:"work"`
	Confidence float64 `json:"confidence"`
}

// rankMatches scores every catalog entry against the input and returns the
// top 3 candidates, best first.
func rankMatches(rawTitle string) []Candidate {
	needle := normalize(rawTitle)

	out := make([]Candidate, 0, len(catalog))
	for _, w := range catalog {
		score := similarity(needle, normalize(w.Title))
		out = append(out, Candidate{Work: w, Confidence: round3(score)})
	}
	// simple insertion sort descending by confidence - catalog is tiny,
	// no need for sort.Slice ceremony
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Confidence > out[j-1].Confidence; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	if len(out) > 3 {
		out = out[:3]
	}
	return out
}

func round3(f float64) float64 {
	return float64(int(f*1000+0.5)) / 1000
}

// --- HTTP ------------------------------------------------------------

type matchRequest struct {
	Title string `json:"title"`
}

type matchResponse struct {
	Query               string      `json:"query"`
	Candidates          []Candidate `json:"candidates"`
	ConfidentMatch      bool        `json:"confidentMatch"`
	ConfidenceThreshold float64     `json:"confidenceThreshold"`
}

func handleMatch(w http.ResponseWriter, r *http.Request) {
	var req matchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title is required"})
		return
	}

	candidates := rankMatches(req.Title)
	confident := len(candidates) > 0 && candidates[0].Confidence >= confidenceThreshold

	writeJSON(w, http.StatusOK, matchResponse{
		Query:               req.Title,
		Candidates:          candidates,
		ConfidentMatch:      confident,
		ConfidenceThreshold: confidenceThreshold,
	})
}

func handleCatalog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, catalog)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path)
	})
}

// staticHandler serves the embedded Vue build. Because it's a single-page
// app with client-side routing, any path that doesn't match a real file
// (and isn't under /api/) falls back to index.html rather than 404ing.
func staticHandler() http.Handler {
	sub, err := fs.Sub(webFS, "web/dist")
	if err != nil {
		slog.Error("embedded frontend missing - was `npm run build` run before `go build`?", "error", err)
		os.Exit(1)
	}
	fileServer := http.FileServer(http.FS(sub))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := fs.Stat(sub, strings.TrimPrefix(r.URL.Path, "/")); err != nil {
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("GET /api/catalog", handleCatalog)
	mux.HandleFunc("POST /api/match", handleMatch)
	mux.Handle("/", staticHandler())

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	slog.Info("title-matcher listening", "port", port)
	if err := http.ListenAndServe(":"+port, withLogging(withCORS(mux))); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
