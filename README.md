# qa_simple_api

Простой API-сервис для вопросов и ответов на Go с использованием net/http и GORM.

---

## 📦 Структура проекта

qa_simple_api/
├── cmd/app/main.go # точка входа
├── internal/
│ ├── config/ # конфиг
│ ├── db/ # работа с БД
│ ├── handler/ # HTTP-хендлеры
│ ├── models/ # модели Question/Answer
│ ├── repo/ # репозитории для БД
│ └── service/ # бизнес-логика
├── tests/integration/ # интеграционные тесты
├── migrations/ # миграции goose
├── docker-compose.yml
└── config/config.yml # конфиг приложения

```yaml
## ⚙️ Требования
- Go >= 1.20
- Docker + docker-compose
- PostgreSQL (локально или через Docker)
```

Настройка config/config.yml (пример):

```yaml
server:
  port: "8080"

database:
  dsn: "postgres://user:password@localhost:5433/qa_db?sslmode=disable"
```

Запуск PostgreSQL через Docker:

```bash
docker-compose up -d db
```


Применение миграций:

```bash
goose -dir migrations postgres "postgres://user:password@localhost:5433/qa_db?sslmode=disable" up
```

Запуск сервера:

```bash
go run cmd/app/main.go
```

Сервер будет слушать http://localhost:8080.

🚀 API
Вопросы (Questions)
GET /questions/ — список всех вопросов

POST /questions/ — создать новый вопрос

```json
{
  "text": "Что такое REST?"
}
```

GET /questions/{id} — получить вопрос и все ответы на него
DELETE /questions/{id} — удалить вопрос (вместе с ответами)

Ответы (Answers)
POST /questions/{id}/answers/ — добавить ответ к вопросу

```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "text": "Это архитектурный стиль API"
}
```

GET /answers/{id} — получить конкретный ответ
DELETE /answers/{id} — удалить ответ

✅ Тесты
Интеграционные тесты лежат в tests/integration.

Запуск:
```bash
go test ./tests/integration
```
