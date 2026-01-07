FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy all source files
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o order-system main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/order-system .

EXPOSE 8080

CMD ["./order-system"]