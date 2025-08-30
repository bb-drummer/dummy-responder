FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY . .
RUN go mod init dummy-responder && \
    go build -o dummy-responder main.go

FROM alpine:3.18 AS default
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/dummy-responder .
EXPOSE 8080
CMD ["./dummy-responder"]
