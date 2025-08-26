FROM golang:1.24 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api-server ./cmd/server/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/api-server .
RUN chmod +x ./api-server
EXPOSE 8080
CMD ["./api-server"]