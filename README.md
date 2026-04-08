#### Руководство пользователя

Веб-приложение для управления задачами команды.

Стек:

- Go (net/http, layered architecture)
- PostgreSQL
- Docker / Docker Compose
- HTML5, CSS3, JavaScript (адаптивный интерфейс)

#### Руководство при установке

1. Установить Docker и Docker Compose.
2. Выполнить `docker compose up --build`.
3. Проверить доступность:
   - Web: `http://localhost:8080`
   - DB: `localhost:5432`
4. Настроить переменные окружения при необходимости:
   - `APP_PORT`
   - `DATABASE_URL`

5. Откройте приложение в браузере.
6. Заполните форму и нажмите "Создать задачу".
7. Для изменения статуса выберите новое значение и нажмите "Сохранить".
8. Для удаления нажмите "Удалить".

#### Спецификация программных модулей / API

- `GET /api/tasks` — получить список задач.
- `POST /api/tasks` — создать задачу.
- `PUT /api/tasks/{id}` — обновить задачу.
- `DELETE /api/tasks/{id}` — удалить задачу.

**Формат задачи (JSON):**

```json
{
  "id": 1,
  "title": "Подготовить отчёт",
  "description": "Собрать результаты тестирования",
  "status": "todo",
  "created_at": "2026-04-09T10:00:00Z",
  "updated_at": "2026-04-09T10:00:00Z"
}
```

## Структура

- `cmd/server` — точка входа
- `internal/config` — конфигурация
- `internal/domain` — доменные модели
- `internal/repository` — доступ к данным
- `internal/service` — бизнес-логика
- `internal/http` — HTTP-слой
- `web` — шаблоны и статические файлы интерфейса
- `migrations` — SQL-миграции
- `docs/project-report.md` — документация по этапам практики
