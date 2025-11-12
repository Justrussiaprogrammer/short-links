# short-links

Простой сервис для сокращения ссылок на Go с использованием PostgreSQL

## Запуск проекта

1. Скачайте проект

2. Настройте PostgreSQL:

   Создайте пользователя и базу данных:

   ```
   CREATE USER shortuser WITH PASSWORD 'secret';
   CREATE DATABASE shortlinksdb OWNER shortuser;
   ```
   
   Убедитесь, что сервер PostgreSQL запущен и доступен на localhost:5432.

4. Запустите сервер:

   go run ./cmd/server

5. Проверьте, что сервер работает:

   Откройте http://localhost:8080/healthz — должно отобразиться ok

## Основные возможности

- Принимает длинный URL и создаёт короткий вариант.
- Переход по короткой ссылке перенаправляет на исходный адрес.
- Настраиваемая длина кода и алфавит символов.
- Проверка валидности URL и допустимости символов.
- Поддержка PostgreSQL для хранения данных.
- Возможность очистки базы от ссылок.

## API

POST /api/shorten - cоздаёт короткую ссылку

Примеры запросов на сервер:

```
curl -s -X POST http://localhost:8080/api/shorten \
   -H "Content-Type: application/json" \
   -d '{"url": "https://example.com"}'
```

```
curl -s -X POST http://localhost:8080/api/shorten \
   -H "Content-Type: application/json" \
   -d {"url": "https://example.com/long/page",
      "length": 8,
      "allowed_chars": "abcdefghijklmnopqrstuvwxyz0123456789-_"}
```

Примеры ответов:

```
{
   "short_url": "http://localhost:8080/r/abc123",
   "code": "abc123"
}
```

```
{
   "short_url": "http://localhost:8080/r/Ab3dE1fG",
   "code": "Ab3dE1fG"
}
```

GET /r/{code}
Перенаправляет на оригинальный адрес.

## Запуск Docker

Для запуска необходимо выполонить команду:

```
cp .env.example .env.docker && sudo docker compose up --build
```
