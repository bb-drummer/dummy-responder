FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY . .

COPY ./config.example.yml ./config.yml
RUN go build -o dummy-responder ./cmd/dummy-responder

FROM alpine:3.18 AS default

RUN apk --no-cache add ca-certificates
RUN apk add --update --no-cache bind-tools dnscache musl-nscd

RUN addgroup -g 1000 dummy-responder \
    && adduser -G dummy-responder -u 1000 dummy-responder -D
RUN mkdir /lib64 && \
    ln -s /lib/libc.musl-x86_64.so.1 /lib64/ld-linux-x86-64.so.2

WORKDIR /app

COPY --from=builder /app/dummy-responder .
RUN chmod +x /app/dummy-responder

USER dummy-responder

EXPOSE 8080
CMD ["./dummy-responder"]
