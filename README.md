# Auth Service

Этот сервис реализует HTTP endpoint `/auth` на базе Go kit. Хранение данных производится в PostgreSQL, доступ к которому осуществляется через утилиту `psql`. При успешной аутентификации возвращаются данные в формате:

```json
{
  "token_string": "eyJhbGciOiJSUzI1NiIsInR5cCIgOiAiSldUIiwia2lk",
  "username": "admin",
  "fullname": "admin",
  "role": "admin"
}
```

## Конфигурация

Настройки считываются из переменных окружения:

- `HTTP_ADDR` — адрес HTTP сервера (по умолчанию `:8080`).
- `DATABASE_URL` — строка подключения к PostgreSQL (по умолчанию `postgres://postgres:postgres@localhost:5432/auth?sslmode=disable`).

Для работы сервиса требуется установленная и доступная в `PATH` утилита `psql` (обычно входит в пакет `postgresql-client`).

## Миграции

Миграции находятся в каталоге [`migrations`](migrations) и выполняются автоматически при старте сервиса. Первая миграция создаёт таблицу пользователей и добавляет администратора с логином `admin`, паролем `asdf76GH41@p`, ролью `admin` и заранее заготовленным токеном.

## Запуск

1. Поднимите PostgreSQL и создайте базу данных `auth` (или используйте свою строку подключения через `DATABASE_URL`).
2. Убедитесь, что утилита `psql` установлена и доступна в `PATH`.
3. Запустите сервис:

   ```bash
   go run ./cmd/auth-service
   ```

4. Отправьте запрос:

   ```bash
   curl -X POST \
     -H "Content-Type: application/json" \
     -d '{"login":"admin","password":"asdf76GH41@p"}' \
     http://localhost:8080/auth
   ```

   В ответ вы получите JSON с токеном, именем пользователя, полным именем и ролью.
