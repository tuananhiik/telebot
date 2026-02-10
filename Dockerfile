FROM golang:1.25.7-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 go build -o telebot ./

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/telebot /app/telebot

# App writes sqlite DB and cookies file relative to working directory.
VOLUME ["/app/data"]

ENV TELEBOT_DB_PATH=/app/data/telebot.db
ENV COOKIES_FILE=/app/data/netflix.cookies.json

CMD ["/app/telebot"]
