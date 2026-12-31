# Zapiski
Сервис, который упрощает обучение новому.

# Планируется сделать
1. Создание конспектов
2. Сохранение конспектов
3. Создание опросников(квизов) для закрепления информации
4. Лидерборд, общая статистика пользователей.

# Запуск

## Что нужно

- Go 1.26+
- Node.js 24+ и npm
- PostgreSQL 18 и Redis 8 либо Docker с `docker compose`

## Переменные окружения

```bash
cp .env.example .env
```

Минимум, что нужно заполнить в `.env`:

- `POSTGRES_*` и `REDIS_*` — доступ к БД и кэшу;
- `AUTH_JWT_SECRET` и `ENCRYPTION_SECRET` — секреты SSO;
- `SMTP_*` — для отправки кода подтверждения при регистрации;
- `SMARTAPI_SECRET_KEY` — ключ LLM для чата и генерации квизов.
  `SMARTAPI_MODEL` по умолчанию `deepseek-v4-flash`.

Для локального запуска без Docker адреса должны указывать на localhost:

```env
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
REDIS_ADDR=localhost:6379

SSO_GRPC_PORT=50051
AGENT_GRPC_PORT=5678
USER_GRPC_PORT=50053
GOAL_GRPC_PORT=50054

GATEWAY_HOST=0.0.0.0
GATEWAY_API_HTTP_ADDR=:8080
GATEWAY_SSO_GRPC_ADDR=127.0.0.1:50051
GATEWAY_AGENT_GRPC_ADDR=127.0.0.1:5678
GATEWAY_GOAL_GRPC_ADDR=127.0.0.1:50054
GATEWAY_USER_GRPC_ADDR=127.0.0.1:50053

# Для локального Redis и RabbitMQ из Docker
REDIS_ADDR=localhost:6379
RABBITMQ_URL=amqp://zapiski:rabbitpass@localhost:5672/
TELEGRAM_BOT_TOKEN=<токен вашего Telegram-бота>
```

`REDIS_PASSWORD` — это пароль пользователя `REDIS_USER`, а не пароль
пользователя `default`.

Напоминания в Telegram работают, когда одновременно заданы:
`RABBITMQ_URL`, `TELEGRAM_BOT_TOKEN` и подтверждённый Telegram ID
пользователя. На странице «Цели» укажите свой Telegram ID, получите код и
отправьте его Telegram-боту (`go run ./bot/cmd`) — после этого напоминания
будут приходить в Telegram. Планировщик напоминаний живёт в сервисе целей,
а их отправку в Telegram выполняет бот. Если RabbitMQ не настроен, сервис
целей и бот продолжают работать, а напоминания отключаются с
предупреждением в логах.

## Вариант 1: инфраструктура в Docker

```bash
task docker-up-infra   # PostgreSQL + Redis + RabbitMQ
task migrate-up        # миграции

# SSO, agent, user, goal (и RabbitMQ)
docker compose up -d --build zapiski-sso zapiski-agent zapiski-user zapiski-goal

# API gateway в compose не входит — запускаем локально
task run-api
```

## Вариант 2: всё локально

Поднимите PostgreSQL и Redis, создайте базу и примените миграции:

```bash
set -a; . ./.env; set +a
export PGPASSWORD="$POSTGRES_PASSWORD"

for f in migrations/*.up.sql; do
  psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" \
    -d "$POSTGRES_DB" -v ON_ERROR_STOP=1 -f "$f" || exit 1
done
```

Для чистой базы этого достаточно. Если база уже применяла старую нумерацию
миграций (`000005_quiz`/`000005_quizzes`), пересоздайте её
(`dropdb`/`createdb`) и повторите цикл.

Затем соберите и запустите сервисы:

```bash
task build
task run   # api, sso, agent, user, goal
```

`task run` передаёт переменные из `.env` всем процессам. Бинарники тоже
читают `.env` из текущего каталога, поэтому их можно запускать по отдельности:

```bash
./bin/api
./bin/sso
./bin/agent
./bin/user
./bin/goal
```

## Фронтенд

```bash
cd web
npm install
npm run dev
```

Откройте http://localhost:5173. Vite проксирует `/api` на
`http://localhost:8080`.

## Вход через Google (OAuth)

На странице входа доступна кнопка «Продолжить с Google». Фронтенд
использует PKCE и возвращается на маршрут `/auth/oauth/callback`.

Чтобы OAuth работал:

- `OAUTH_GOOGLE_CLIENT_ID` и `OAUTH_GOOGLE_CLIENT_SECRET` должны быть
  заполнены ключами Google OAuth-клиента;
- `OAUTH_GOOGLE_REDIRECT_URI` должен указывать на
  `<origin>/auth/oauth/callback` и быть добавлен в Google Cloud Console
  в список Authorized redirect URIs (для Vite dev это
  `http://localhost:5173/auth/oauth/callback`, для сборки на API —
  `http://localhost:8080/auth/oauth/callback`);
- `AUTH_OAUTH_ALLOWED_REDIRECT_URIS` должен содержать тот же адрес
  (несколько адресов можно перечислить через запятую).

## Порты

| Сервис | Порт |
| --- | --- |
| API gateway | 8080 |
| SSO | 50051 |
| Agent | 5678 |
| User | 50053 |
| Goal | 50054 |
| Web (Vite) | 5173 |
| PostgreSQL | 5432 |
| Redis | 6379 |
| RabbitMQ | 5672 / 15672 |

## Проверка

Gateway отвечает без токена `401`, значит связка с SSO работает:

```bash
curl -i http://localhost:8080/api/v1/notes
```

Регистрация требует подтверждения email. Если SMTP не настроен, код
подтверждения можно посмотреть в Redis (ключ `verification:email:<email>`).
