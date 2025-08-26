FROM golang:1.24 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o consumer-app ./cmd/consumer/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/consumer-app .
RUN chmod +x ./consumer-app
CMD ["./consumer-app"]