# Stage 1: Build
FROM golang:1.23-alpine AS builder

ENV GOTOOLCHAIN=auto

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o backend_go ./cmd/main.go

# Stage 2
FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/backend_go .

COPY .env.example .env

EXPOSE 8080

CMD ["./backend_go"]
