# Notes Service

Простой сервис для управления заметками, написанный на Go с использованием Gin и Redis.

## Архитектура

Проект следует принципам чистой архитектуры:

```
├── internal/
│   ├── app/          # Основное приложение
│   ├── config/       # Конфигурация
│   ├── handler/      # HTTP хендлеры
│   ├── models/       # Модели данных
│   ├── repository/   # Слой доступа к данным
│   └── service/      # Бизнес-логика
├── main.go           # Точка входа
├── Dockerfile        # Контейнеризация
└── docker-compose.yml # Оркестрация
```

## Технологии

- **Go 1.21** - основной язык
- **Gin** - веб-фреймворк
- **Redis** - база данных
- **Docker** - контейнеризация

## API Endpoints

### Health Check
- `GET /api/v1/health` - проверка состояния сервиса

### Notes
- `POST /api/v1/notes/` - создание заметки
- `GET /api/v1/notes/` - получение всех заметок
- `GET /api/v1/notes/:id` - получение заметки по ID
- `PUT /api/v1/notes/:id` - обновление заметки
- `DELETE /api/v1/notes/:id` - удаление заметки

## Запуск с Docker

1. Клонируйте репозиторий
2. Запустите приложение:
```bash
docker-compose up --build
```

Приложение будет доступно по адресу: http://localhost:8081

## Локальная разработка

1. Установите Go 1.21+
2. Установите Redis
3. Скачайте зависимости:
```bash
go mod download
```

4. Запустите Redis:
```bash
redis-server
```

5. Запустите приложение:
```bash
go run main.go
```

## Переменные окружения

Создайте файл `.env` со следующими переменными:

```
SERVER_PORT=8080
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

## Примеры использования

### Создание заметки
```bash
curl -X POST http://localhost:8081/api/v1/notes/ \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Моя первая заметка",
    "content": "Содержание заметки"
  }'
```

### Получение всех заметок
```bash
curl http://localhost:8081/api/v1/notes/
```

### Получение заметки по ID
```bash
curl http://localhost:8081/api/v1/notes/{note_id}
```

### Обновление заметки
```bash
curl -X PUT http://localhost:8081/api/v1/notes/{note_id} \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Обновленный заголовок",
    "content": "Обновленное содержание"
  }'
```

### Удаление заметки
```bash
curl -X DELETE http://localhost:8081/api/v1/notes/{note_id}
```
