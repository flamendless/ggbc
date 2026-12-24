# syntax=docker/dockerfile:1

FROM golang:1.26-bookworm AS build
RUN apt-get update && apt-get install -y --no-install-recommends gcc libc6-dev && rm -rf /var/lib/apt/lists/*
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=1
ENV GOFLAGS=-tags=sqlite_fts5
RUN ./scripts/run.sh generate && go build -ldflags "-s -w" -o /out/ggbc-server ./cmd/server

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/ggbc-server /app/ggbc-server
ENV ENV=production
ENV PORT=8080
EXPOSE 8080
VOLUME ["/app/data", "/app/data/uploads"]
ENTRYPOINT ["/app/ggbc-server"]