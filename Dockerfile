FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY . .
COPY ./config.example.yml ./config.yml
RUN go build -o dummy-responder ./cmd/dummy-responder

FROM alpine:3.18 AS default
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/dummy-responder .
EXPOSE 8080
CMD ["./dummy-responder"]
