# Образ планировщика задач (веб-сервер + SQLite).
#
# Сборка образа:
#   docker build -t scheduler .
#
# Запуск с БД на хосте (каталог ./data на хосте → /data в контейнере):
#   docker run -p 7540:7540 -v "$(pwd)/data:/data" scheduler
#
# С паролем (TODO_PASSWORD) и своим портом:
#   docker run -p 8080:8080 -e TODO_PORT=8080 -e TODO_PASSWORD=secret -v "$(pwd)/data:/data" scheduler
#
# На Windows (PowerShell) монтирование каталога: -v "${PWD}/data:/data"
#
# Сборка исполняемого файла для Linux (требуется Go из go.mod, например 1.25+)
FROM golang:latest AS builder
WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o scheduler .

# Финальный образ с планировщиком
FROM ubuntu:latest

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /build/scheduler .
COPY --from=builder /build/web ./web

ENV TODO_PORT=7540 \
    TODO_DBFILE=/data/scheduler.db

EXPOSE 7540

CMD ["./scheduler"]
