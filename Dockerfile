FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download 

COPY . . 

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/bin/payment-api ./cmd 

FROM alpine:3.23

WORKDIR /app

RUN apk add --no-cache ca-certificates && addgroup -S payment-api && adduser -S -D -H payment-api -G payment-api

COPY --from=builder --chmod=0755 /app/bin/payment-api /app/payment-api

USER payment-api
EXPOSE 18080

CMD ["./payment-api"]
