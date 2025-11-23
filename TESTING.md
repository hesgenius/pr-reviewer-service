# Руководство по тестированию

## Запуск сервиса

### С помощью Docker Compose (рекомендуется)

```bash
# Запуск сервиса и базы данных
docker-compose up

# Или в фоновом режиме
docker-compose up -d

# Просмотр логов
docker-compose logs -f app

# Остановка
docker-compose down

# Полная очистка (включая данные)
docker-compose down -v
```

Сервис будет доступен на `http://localhost:8080`

### Проверка работоспособности

```bash
# Health check
curl http://localhost:8080/health
# Ожидаемый ответ: {"status":"ok"}
```

## Базовый сценарий тестирования

### 1. Создание команды

```bash
curl -X POST http://localhost:8080/team/add \
  -H "Content-Type: application/json" \
  -d '{
    "team_name": "backend",
    "members": [
      {"user_id": "u1", "username": "Alice", "is_active": true},
      {"user_id": "u2", "username": "Bob", "is_active": true},
      {"user_id": "u3", "username": "Charlie", "is_active": true},
      {"user_id": "u4", "username": "Dave", "is_active": true}
    ]
  }'
```

Ожидаемый статус: `201 Created`

### 2. Получение команды

```bash
curl http://localhost:8080/team/get?team_name=backend
```

Должны увидеть всех 4 участников.

### 3. Создание PR с автоматическим назначением ревьюверов

```bash
curl -X POST http://localhost:8080/pullRequest/create \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001",
    "pull_request_name": "Add user authentication",
    "author_id": "u1"
  }'
```

Ожидаемый результат:
- Статус: `201 Created`
- PR создан со статусом `OPEN`
- Назначено до 2 ревьюверов из команды (u2, u3, u4), но не автор (u1)

### 4. Проверка назначенных PR для ревьювера

```bash
# Проверяем PR для одного из назначенных ревьюверов
curl http://localhost:8080/users/getReview?user_id=u2
```

Должен вернуться список с pr-1001 (если u2 был назначен).

### 5. Деактивация пользователя

```bash
curl -X POST http://localhost:8080/users/setIsActive \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "u2",
    "is_active": false
  }'
```

Пользователь u2 теперь неактивен.

### 6. Переназначение ревьювера

```bash
curl -X POST http://localhost:8080/pullRequest/reassign \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001",
    "old_user_id": "u2"
  }'
```

Ожидаемый результат:
- Статус: `200 OK`
- u2 заменен на другого активного участника команды backend
- Поле `replaced_by` содержит ID нового ревьювера

### 7. Создание второго PR

```bash
curl -X POST http://localhost:8080/pullRequest/create \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1002",
    "pull_request_name": "Fix bug in payment",
    "author_id": "u3"
  }'
```

Ревьюверы назначаются из активных участников, исключая u2 (неактивен) и u3 (автор).

### 8. Merge PR

```bash
curl -X POST http://localhost:8080/pullRequest/merge \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001"
  }'
```

Ожидаемый результат:
- Статус: `200 OK`
- Status изменен на `MERGED`
- Поле `mergedAt` содержит timestamp

### 9. Идемпотентность merge (повторный вызов)

```bash
# Повторный merge того же PR
curl -X POST http://localhost:8080/pullRequest/merge \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001"
  }'
```

Должен вернуться тот же результат без ошибки (200 OK).

### 10. Попытка переназначить ревьювера после merge (ошибка)

```bash
curl -X POST http://localhost:8080/pullRequest/reassign \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001",
    "old_user_id": "u3"
  }'
```

Ожидаемый результат:
- Статус: `409 Conflict`
- Код ошибки: `PR_MERGED`
- Сообщение: "cannot reassign on merged PR"

## Тестирование граничных случаев

### Команда с одним активным участником (кроме автора)

```bash
# Создаем команду с 2 участниками
curl -X POST http://localhost:8080/team/add \
  -H "Content-Type: application/json" \
  -d '{
    "team_name": "small-team",
    "members": [
      {"user_id": "s1", "username": "Sam", "is_active": true},
      {"user_id": "s2", "username": "Sarah", "is_active": true}
    ]
  }'

# Создаем PR от s1
curl -X POST http://localhost:8080/pullRequest/create \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-2001",
    "pull_request_name": "Small team PR",
    "author_id": "s1"
  }'
```

Ожидается: назначен только 1 ревьювер (s2).

### Команда без доступных ревьюверов

```bash
# Создаем команду с 1 участником
curl -X POST http://localhost:8080/team/add \
  -H "Content-Type: application/json" \
  -d '{
    "team_name": "solo-team",
    "members": [
      {"user_id": "solo1", "username": "Solo", "is_active": true}
    ]
  }'

# Создаем PR
curl -X POST http://localhost:8080/pullRequest/create \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-3001",
    "pull_request_name": "Solo PR",
    "author_id": "solo1"
  }'
```

Ожидается: PR создан с пустым списком ревьюверов.

### Попытка создать дубликат команды

```bash
# Создаем команду
curl -X POST http://localhost:8080/team/add \
  -H "Content-Type: application/json" \
  -d '{
    "team_name": "duplicate",
    "members": [
      {"user_id": "d1", "username": "Dan", "is_active": true}
    ]
  }'

# Пытаемся создать снова
curl -X POST http://localhost:8080/team/add \
  -H "Content-Type: application/json" \
  -d '{
    "team_name": "duplicate",
    "members": [
      {"user_id": "d2", "username": "Dana", "is_active": true}
    ]
  }'
```

Ожидается:
- Статус: `400 Bad Request`
- Код ошибки: `TEAM_EXISTS`

### Попытка создать дубликат PR

```bash
# Создаем PR дважды с одним ID
curl -X POST http://localhost:8080/pullRequest/create \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-duplicate",
    "pull_request_name": "First",
    "author_id": "u1"
  }'

curl -X POST http://localhost:8080/pullRequest/create \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-duplicate",
    "pull_request_name": "Second",
    "author_id": "u2"
  }'
```

Ожидается:
- Первый запрос: `201 Created`
- Второй запрос: `409 Conflict`, код `PR_EXISTS`

### Переназначение несуществующего ревьювера

```bash
curl -X POST http://localhost:8080/pullRequest/reassign \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1002",
    "old_user_id": "u1"
  }'
```

Если u1 не был назначен ревьювером на pr-1002:
- Статус: `409 Conflict`
- Код ошибки: `NOT_ASSIGNED`

### Нет кандидатов для переназначения

```bash
# Создаем команду с 2 участниками
curl -X POST http://localhost:8080/team/add \
  -H "Content-Type: application/json" \
  -d '{
    "team_name": "two-team",
    "members": [
      {"user_id": "t1", "username": "Tom", "is_active": true},
      {"user_id": "t2", "username": "Tim", "is_active": true}
    ]
  }'

# Создаем PR от t1 (t2 станет ревьювером)
curl -X POST http://localhost:8080/pullRequest/create \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-4001",
    "pull_request_name": "Two team PR",
    "author_id": "t1"
  }'

# Деактивируем t1
curl -X POST http://localhost:8080/users/setIsActive \
  -H "Content-Type: application/json" \
  -d '{"user_id": "t1", "is_active": false}'

# Пытаемся переназначить t2
curl -X POST http://localhost:8080/pullRequest/reassign \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-4001",
    "old_user_id": "t2"
  }'
```

Ожидается:
- Статус: `409 Conflict`
- Код ошибки: `NO_CANDIDATE`
- Нет активных участников для замены (t1 автор и неактивен, t2 уже назначен)

## Проверка NOT_FOUND ошибок

```bash
# Несуществующая команда
curl http://localhost:8080/team/get?team_name=nonexistent
# Ожидается: 404, код NOT_FOUND

# Несуществующий пользователь
curl -X POST http://localhost:8080/users/setIsActive \
  -H "Content-Type: application/json" \
  -d '{"user_id": "nonexistent", "is_active": true}'
# Ожидается: 404, код NOT_FOUND

# Несуществующий PR
curl -X POST http://localhost:8080/pullRequest/merge \
  -H "Content-Type: application/json" \
  -d '{"pull_request_id": "nonexistent"}'
# Ожидается: 404, код NOT_FOUND

# PR от несуществующего автора
curl -X POST http://localhost:8080/pullRequest/create \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-5001",
    "pull_request_name": "Invalid author",
    "author_id": "nonexistent"
  }'
# Ожидается: 404, код NOT_FOUND
```

## Проверка логов

```bash
# Просмотр логов в реальном времени
docker-compose logs -f app

# Логи должны содержать:
# - Успешное подключение к БД
# - Логи HTTP запросов с временем выполнения
# - Старт сервера на порту 8080
```

## Очистка и повторный запуск

```bash
# Остановка и удаление всех данных
docker-compose down -v

# Повторный запуск с чистой БД
docker-compose up
```

## Производительность

Для проверки времени ответа можно использовать curl с флагом `-w`:

```bash
curl -X POST http://localhost:8080/team/add \
  -H "Content-Type: application/json" \
  -d '{"team_name":"perf-test","members":[{"user_id":"p1","username":"Perf","is_active":true}]}' \
  -w "\nTime: %{time_total}s\n"
```

Время должно быть значительно меньше 300 мс для указанных объемов данных.
