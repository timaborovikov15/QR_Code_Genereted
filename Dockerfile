# Этап 1: Сборка бинарного файла
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Копируем настройки модулей и всю папку с зависимостями
COPY go.mod ./
COPY vendor/ ./vendor/

# Копируем исходный код сервера
COPY main.go ./

# Компилируем приложение, используя локальные зависимости (-mod=vendor)
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -o /qr-app

# Этап 2: Финальный минимальный образ для запуска
FROM alpine:latest

WORKDIR /

COPY --from=builder /qr-app /qr-app

EXPOSE 8080

CMD ["/qr-app"]
