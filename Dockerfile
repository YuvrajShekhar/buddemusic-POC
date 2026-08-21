# --- stage 1: build the Vue frontend ---
FROM node:22-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# --- stage 2: build the Go binary, embedding the frontend build output ---
FROM golang:1.22-alpine AS backend
WORKDIR /src/backend
COPY backend/go.mod ./
COPY backend/ ./
COPY --from=frontend /src/frontend/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/server .

# --- stage 3: minimal run image ---
FROM alpine:3.20
RUN adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=backend /out/server ./server
USER appuser

ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["./server"]
