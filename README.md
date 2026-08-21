# Title Matcher

A tiny demo built for the Full-Stack Software Engineer role at BuddeMusic.

**The idea:** sub-publishers around the world send royalty statements from
their own systems, and titles never come back spelled exactly the way your
catalog has them ("Paper Citiez" vs "Paper Cities"). This is a small service
that takes a title as typed on a statement and finds the closest match in a
catalog, with a confidence score - so you know when to trust the match and
when a human should look at it.

Deliberately small and self-contained: one Go file for the backend
(standard library only, no database), one Vue component for the frontend.
The Go binary embeds the built frontend (`go:embed`) and serves both the
page and the API from a single process on a single port - no separate
frontend host, no CORS to configure in production, one thing to deploy.

## How the matching works

1. Normalize both the input and every catalog title: lowercase, strip
   punctuation, expand `&` to `and`.
2. If they're identical after normalization, that's a confidence-1.0 match.
3. Otherwise, score similarity by Levenshtein (edit) distance, turned into
   a 0-1 ratio.
4. Return the top 3 candidates. A match only counts as "confident" above an
   80% threshold - below that, it's reported as no match rather than
   guessed, since a wrong auto-match misroutes royalties.

## Running it

```bash
# backend
cd backend
go run .
# -> serves on :8080

# frontend, in another terminal
cd frontend
npm install
npm run dev
# -> http://localhost:5173
```

Try typing `Paper Citiez`, `Glass and Gasoline`, or `Low Lite` - each has a
one-letter-off or reworded version in the catalog. Type something unrelated
and it'll correctly report no confident match.

**Or, run the single combined binary** (what actually gets deployed - the
frontend build is already committed under `backend/web/dist/`, so no `npm
run build` step is required unless you've changed `App.vue`):

```bash
cd backend
go run .
# -> http://localhost:8080 serves both the page and the API
```

## Deploying

The repo root `Dockerfile` builds the frontend, embeds it into the Go
binary, and produces a single small image. Any host that builds from a
Dockerfile works (Railway, Fly.io, Render, ...); no separate frontend
service or environment wiring needed.

## Testing

```bash
cd backend
go test ./... -v
```

Four table-driven tests cover normalization, a typo that should still
match, an exact match after normalization, and an unrelated title that
should score below the confidence threshold.

## Why Go and Vue, when my production experience is Python/React

Both are new to me - I wanted to show what I can build with them rather
than just claim I'm willing to learn. This is intentionally small: idiomatic
`net/http` routing (no framework needed for three endpoints), and a single
Vue 3 `<script setup>` component with typed API calls. My production
experience is Python/Django/FastAPI and React, most recently a
contract-processing pipeline at Bearlocal that normalizes scanned PDFs from
8 different providers into one schema - the same underlying problem as
matching titles from different sub-publishers' export formats.
