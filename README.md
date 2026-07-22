# Цифровая платформа развития оклейщика

Интеграционный монорепозиторий: Next.js frontend, Go API, постоянное хранилище DuckDB и общие обезличенные fixtures.

## Структура

```text
backend/       Go API
data/fixtures/ JSON-данные для раннего API
data/          локальный файл DuckDB (создаётся при первом запуске)
frontend/      Next.js-заглушка четырёх экранов
scripts/       генерация fixtures из согласованных frontend-кейсов
```

## Подготовка данных

```powershell
node .\scripts\export-fixtures.mjs
```

Команда создаёт `employees.json` и `practical-tasks.json` из десяти синтетических сотрудников frontend.

## Запуск backend

1. Скопировать `.env.example` в `.env`.
2. Установить Go 1.26+.
3. Запустить:

```powershell
.\backend\run.ps1
```

Проверка:

```powershell
Invoke-RestMethod http://localhost:8080/health
Invoke-RestMethod http://localhost:8080/api/v1/employees
Invoke-RestMethod 'http://localhost:8080/api/v1/employees?scope=risk'
```

## Запуск frontend

```powershell
cd frontend
pnpm install
pnpm dev
```

По умолчанию frontend использует mock repository. Чтобы подключить четыре экрана и постоянное подтверждение практики к API, задайте в `.env`:

```dotenv
NEXT_PUBLIC_DATA_SOURCE=api
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NEXT_PUBLIC_API_TOKEN=local-master-02-token
```

Актуальный контракт находится в `docs/openapi-v0.2.yaml`; `openapi-v0.1.yaml` сохранён как read-only версия. По умолчанию backend использует `STORAGE_MODE=duckdb`: подтверждение, изменение и отмена практики сохраняются после перезапуска. Изменение задания, проекции сотрудника, запись операции и неизменяемые события аудита фиксируются одной транзакцией. `STORAGE_MODE=fixture` оставлен для быстрых изолированных тестов.

Backend проверяет локальный Bearer-токен и сам определяет ID и роль мастера. Режим `dev_static` предназначен только для локальной интеграции: перед production его необходимо заменить корпоративным SSO/IdP, а `NEXT_PUBLIC_API_TOKEN` нельзя считать секретом, поскольку он попадает в браузерную сборку.
