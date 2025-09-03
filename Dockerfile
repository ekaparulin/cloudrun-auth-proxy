FROM golang:1.24.6-alpine AS builder
RUN apk add --no-cache git ca-certificates
WORKDIR /app

COPY src/ .
RUN go build -o /cloudrun-auth-proxy ./main.go


FROM alpine:latest
RUN apk add --no-cache ca-certificates
WORKDIR /
COPY --from=builder /cloudrun-auth-proxy .
ENV LISTEN_PORT=8080
EXPOSE 8080
CMD ["/cloudrun-auth-proxy"]