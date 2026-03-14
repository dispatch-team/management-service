FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /app/bin/service ./delivery/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/bin/service .
RUN touch .env

EXPOSE 8080

CMD ["./service"]
