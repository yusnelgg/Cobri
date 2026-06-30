FROM golang:1.22-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o api ./cmd/api && \
    CGO_ENABLED=0 go build -o listener ./cmd/listener && \
    CGO_ENABLED=0 go build -o webhook ./cmd/webhook

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=builder /build/api /api
COPY --from=builder /build/listener /listener
COPY --from=builder /build/webhook /webhook
EXPOSE 8080
CMD ["/api"]
