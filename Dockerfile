FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
RUN go build -o turn-monitor .

FROM alpine:latest

WORKDIR /root/
COPY --from=builder /app/turn-monitor .

# Default port for prometheus exporter
EXPOSE 2112

ENTRYPOINT ["./turn-monitor"]
