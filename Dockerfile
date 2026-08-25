FROM golang:1.26.6-alpine AS build

ARG GOOSE_VERSION=v3.26.0

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
RUN CGO_ENABLED=0 GOBIN=/out go install github.com/pressly/goose/v3/cmd/goose@${GOOSE_VERSION}

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/api \
    ./cmd

FROM alpine:3.22

RUN addgroup -S app && adduser -S -G app app

WORKDIR /app

COPY --from=build --chown=app:app /out/api /out/goose ./
COPY --chown=app:app internal/adapters/postgresql/migrations ./migrations

USER app

EXPOSE 8080

CMD ["/app/api"]
