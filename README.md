Стек: Go, Fiber, GORM, Postgres, Kafka (Producer), Docker.

## Запуск

1. **Запуск (Postgres, Kafka):**
   ```bash
   docker-compose up -d
   ```
    * Postgres: `localhost:5432`
    * Kafka: `localhost:9092`

2. **Запуск приложения (Локально):**
   ```bash
   go run cmd/api/main.go
   ```
   Сервис будет доступен по адресу `http://localhost:3002`.

3. **Остановка:**
   ```bash
   docker-compose down
   ```


## API и примеры (Postman / Curl)

### 1. Регистрация репозитория
POST `/repos`

```bash
curl -X POST http://localhost:3002/repos \
  -H "Content-Type: application/json" \
  -d '{
    "owner": "marakyiaaa",
    "name": "L0"
  }'
```

### 2. Список репозиториев
GET `/repos`

```bash
curl http://localhost:3002/repos
```

### 3. Синхронизация issues
POST `/repos/:id/sync`

```bash
curl -X POST http://localhost:3002/repos/1/sync
```

### 4. Получение issues с фильтрами
GET `/repos/:id/issues`

Параметры:
- `state`: `open`/ `closed`
- `label`: поиск по названию метки
- `from`: дата начала (RFC3339)
- `to` : дата конца

Примеры:

**Все issues:**
```bash
curl http://localhost:3002/repos/1/issues
```

**Открытые issues:**
```bash
curl "http://localhost:3002/repos/1/issues?state=open"
```

**С фильтром по метке и дате:**
```bash
curl "http://localhost:3002/repos/1/issues?label=bug&from=2025-01-01T00:00:00Z"
```

## Kafka События

Сервис отправляет события в топик `repo-events`.
Формат:
```json
{
  "repo_id": 1,
  "event_type": "repo_registered", 
  "timestamp": "2025-01-01T12:00:00Z",
  "payload": null
}
```
Типы событий:
- `repo_registered`: Репозиторий добавлен.
- `issues_loaded`: Issues загружены при регистрации.
- `sync_success`: Ручная синхронизация завершена.