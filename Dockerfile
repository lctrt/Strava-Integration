FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN GOOS=linux go build -o cmd ./cmd

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/
COPY --from=builder /app/cmd .
COPY ./internal/db/schema.sql ./internal/db/schema.sql

EXPOSE 8080

ENTRYPOINT ["./cmd"]
