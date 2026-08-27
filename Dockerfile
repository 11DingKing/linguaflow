# Multi-stage build for the LinguaFlow server.
# Stage 1 compiles the Go binary; stage 2 produces a minimal runtime image.
FROM golang:1.26 AS build
WORKDIR /app

# Copy dependency files first to leverage Docker layer caching.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /bin/linguaflow ./cmd/server

FROM alpine:3.20
RUN adduser -D -u 10001 app
WORKDIR /app
RUN mkdir -p /app/data && chown -R app:app /app
COPY --from=build /bin/linguaflow /usr/local/bin/linguaflow
USER app
EXPOSE 8080
ENV LINGUAFLOW_DB_PATH=/app/data/linguaflow.db
ENTRYPOINT ["linguaflow"]
