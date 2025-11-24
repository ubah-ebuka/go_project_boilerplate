FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git gcc musl-dev \
    && go install github.com/pressly/goose/v3/cmd/goose@latest

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the binary from root (assuming your main is in ./main.go or ./cmd/... – adjust if needed)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app .

FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /go_project_boilerplate

COPY --from=builder /app /go_project_boilerplate/app
COPY --from=builder /build/database/migrations /go_project_boilerplate/migrations
COPY --from=builder /go/bin/goose /usr/local/bin/goose

CMD ["./app"]