FROM golang:1.24 AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o producer-app ./cmd/producer/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/producer-app .
COPY --from=builder /app/data ./data
COPY --from=builder /app/configs ./configs
RUN chmod +x ./producer-app
CMD ["./producer-app"]
