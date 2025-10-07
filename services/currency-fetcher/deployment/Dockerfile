FROM golang:1.24-alpine AS builder
WORKDIR /app
# Установим инструменты, необходимые для загрузки модулей напрямую (без Google proxy)
RUN apk add --no-cache git ca-certificates
ENV GOPROXY=direct
ENV GOSUMDB=off
# Скопируем go.mod и go.sum для кеширования зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Скопируем весь проект и соберём бинарник
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /currency-fetcher ./services/currency-fetcher/cmd

FROM alpine:3.20
WORKDIR /

# Установка необходимых утилит
RUN apk --no-cache add \
    ca-certificates \
    busybox-extras \
    curl

# Копируем бинарник и конфиги
COPY --from=builder /currency-fetcher /currency-fetcher
COPY configs /configs

ENV CONFIG_PATH=/configs/config.yaml
USER 65532:65532
ENTRYPOINT ["/currency-fetcher"]