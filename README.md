# Цифровая платформа развития оклейщика

Интеграционный монорепозиторий: Next.js frontend, Go API, постоянное хранилище DuckDB и общие обезличенные fixtures.

## Структура

```text
backend/       Go API
data/fixtures/ JSON-данные для раннего API
data/          локальный файл DuckDB (создаётся при первом запуске)
data/uploads/  локальные фотографии практики (не добавляются в Git)
frontend/      Next.js-интерфейс: развитие, HR, практика и база обучения
docs/          архитектура, контракты и версионируемые источники предметной области
scripts/       генерация fixtures из согласованных frontend-кейсов
```

## Проектные источники

Действующий глоссарий проекта хранится в
`docs/project-source/2026-07-23/glossary-v0.2.docx`. Он используется как
канонический источник терминов, ролей, статусов и бизнес-правил при изменении
API, схемы БД, интерфейсов и тестов. Порядок приоритета источников и правила
версионирования описаны в `docs/project-source/README.md`.

Новое явно согласованное решение заказчика имеет приоритет над глоссарием.
Глоссарий имеет приоритет над старой реализацией. Материалы Unicraft остаются
источником предметных знаний и учебного контента, но не заменяют продуктовые
решения заказчика.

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

По умолчанию frontend использует mock repository. Чтобы подключить экраны и постоянные write-операции к API, задайте в `.env`:

```dotenv
NEXT_PUBLIC_DATA_SOURCE=api
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NEXT_PUBLIC_API_TOKEN=local-master-02-token
NEXT_PUBLIC_HR_API_TOKEN=local-hr-01-token
NEXT_PUBLIC_EMPLOYEE_API_TOKEN=local-employee-02-token
```

Раздел `/learning` работает без сетевых запросов и использует версионируемый
справочник `frontend/lib/learningContent.js`. Конспекты и OCR-результаты хранятся
в `docs/unicraft-text-materials-v1.0.md`, а предлагаемая модель API и БД —
в `docs/learning-domain-v1.0.md`. Исходная выгрузка текстов, PDF, изображений,
логотипов, реестров и каталога материалов от 23.07.2026 находится в
`docs/learning-source/unicraft/2026-07-23/` и используются как версионируемый
источник предметных данных при дальнейшей разработке.

Актуальный контракт v0.8 находится в `docs/openapi-v0.2.yaml`; `openapi-v0.1.yaml` сохранён как read-only версия. По умолчанию backend использует `STORAGE_MODE=duckdb`: создание сотрудника, назначение этапа и практики, отправка фотографий, проверка, аттестация и изменение коэффициента сохраняются после перезапуска. Изменение сущности, запись операции и неизменяемое событие аудита фиксируются одной транзакцией. Просроченная дата назначенного этапа автоматически создаёт сигнал `stage_overdue`. `STORAGE_MODE=fixture` оставлен для быстрых изолированных тестов.

Backend проверяет локальные Bearer-токены и сам определяет ID и роль мастера, HR или сотрудника. Режим `dev_static` предназначен только для локальной интеграции: перед production его необходимо заменить корпоративным SSO/IdP, а `NEXT_PUBLIC_*_API_TOKEN` нельзя считать секретами, поскольку они попадают в браузерную сборку.
