# Task Tracker CLI

CLI приложение для управления задачами. Задачи хранятся в JSON файле.

## Установка

```bash
go build -o cli ./cmd/cli
```

## Использование

### Добавить задачу
```bash
./cli add "Buy groceries"
```

### Список задач
```bash
./cli list              # все задачи
./cli list todo         # только невыполненные
./cli list in-progress  # в работе
./cli list done         # выполненные
```

### Обновить описание
```bash
./cli update 1 "новое описание"
```

### Изменить статус
```bash
./cli mark-in-progress 1  # перевести в работу
./cli mark-done 1         # отметить как выполненную
```

### Удалить задачу
```bash
./cli delete 1      # удалить задачу с ID 1
./cli delete all    # удалить все задачи
```

## Структура задачи

Каждая задача содержит:
- `id` — уникальный номер
- `description` — текст задачи
- `status` — статус (todo, in-progress, done)
- `createdAt` — время создания
- `updatedAt` — время последнего обновления

## Структура проекта

```
├── cmd/cli/           # точка входа (CLI логика)
├── internal/
│   ├── domain/        # бизнес-логика (сущности, интерфейсы)
│   ├── application/   # use cases (обработка команд)
│   └── infrastructure/ # реализация (работа с JSON)
└── tasks.json         # файл с задачами (создаётся автоматически)
```

## Примеры

```bash
# Добавить две задачи
./cli add "Task 1"
./cli add "Task 2"

# Просмотреть все
./cli list

# Обновить первую
./cli update 1 "Updated Task 1"

# Перевести в работу
./cli mark-in-progress 1

# Завершить вторую
./cli mark-done 2

# Посмотреть по статусам
./cli list in-progress
./cli list done

# Удалить завершённую
./cli delete 2

# Удалить все оставшиеся
./cli delete all
```
