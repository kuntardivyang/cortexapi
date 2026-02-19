FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /cortexapi ./cmd/cortexapi

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /cortexapi /usr/local/bin/cortexapi
COPY cortexapi.example.yaml /app/cortexapi.yaml
RUN mkdir -p /app/data
EXPOSE 8080 9090 9100
CMD ["cortexapi"]
