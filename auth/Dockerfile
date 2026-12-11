FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags "-s -w" -o /out/auth ./cmd/auth

FROM alpine:3.22

RUN adduser -D -u 10001 app
WORKDIR /app
COPY --from=builder /out/auth /app/auth

USER app
EXPOSE 50052
ENTRYPOINT ["/app/auth"]
