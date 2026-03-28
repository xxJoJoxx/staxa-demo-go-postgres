# Build stage
FROM golang:1-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o server .

# Final stage
FROM alpine:3.19

RUN apk add --no-cache ca-certificates \
    && adduser -D -h /app appuser

WORKDIR /app

COPY --from=builder /app/server .

USER appuser

CMD ["./server"]
