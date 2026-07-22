# Цифровая платформа развития оклейщика

Локальная интеграционная заготовка монорепозитория: Next.js frontend, Go API и общие обезличенные fixtures.

## Структура

```text
backend/       Go API
data/fixtures/ JSON-данные для раннего API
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

По умолчанию frontend использует mock repository. Чтобы подключить все четыре экрана к read-only API v0.1, задайте в `.env`:

```dotenv
NEXT_PUBLIC_DATA_SOURCE=api
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```

Контракт находится в `docs/openapi-v0.1.yaml`. В API-режиме операции подтверждения практики заблокированы до согласования авторизации, аудита и write-контрактов.
