# Требования: настройки сайта и аналитика админа (v1.0)

| Поле | Значение |
| --- | --- |
| Версия | 1.0 |
| Дата | 29.07.2026 |
| Статус | **ПРИНЯТО К РЕАЛИЗАЦИИ** |
| Связь | Admin-контур `/admin/*`; audit `tenant_settings` / `settings_updated` |
| Базис в коде | `backend/internal/fixture/settings.go`, `GET/PATCH /api/v1/settings`, `/admin/settings`, `/admin` |

Легенда: **MUST** / **SHOULD** / **MAY** (RFC 2119).

---

## 1. Область

| Правило | Уровень |
| --- | --- |
| Документ описывает экран `/admin/settings` и `/admin/analytics` для роли `admin` | MUST |
| Вне v1: брендинг (логотип/тема), SMTP, лимиты загрузок, BI/Excel-экспорт, realtime | MUST NOT (в v1) |
| HR и ниже **не** имеют write/read к settings и admin metrics | MUST |

---

## 2. Настройки сайта

### 2.1. Модель (без расширения схемы)

| Поле | Правило |
| --- | --- |
| `tenantName` | обязателен; ≤120 символов; редактируется | MUST |
| `branches[]` | ≥1 и ≤50; у каждого `id`, `title`; `teamId`/`masterId`/`masterName` заполняются | MUST |
| `masters[]` | ≥1 и ≤100; у каждого `id`, `displayName` | MUST |
| `featureFlags` | как минимум: `practiceRequestsBoard`, `learningTests`, `unicraftCatalog` | MUST |
| `version` / `updatedAt` | optimistic concurrency; отображаются в UI | MUST |
| `reason` при PATCH | 10–1000 символов; пишется в audit | MUST |
| `GET /api/v1/feature-flags` | read-only флаги для любой авторизованной роли | MUST |
| `GET /api/v1/org-references` | филиалы/наставники для форм (не полный settings) | MUST |

### 2.2. UI `/admin/settings`

| Правило | Уровень |
| --- | --- |
| Секции: Организация / Филиалы / Наставники / Feature flags / Основание | MUST |
| CRUD филиалов и наставников в форме (добавить / изменить / удалить с валидацией ≥1) | MUST |
| Тумблеры feature flags с русскими подписями | MUST |
| Сохранение через `PATCH /api/v1/settings` с `expectedVersion` | MUST |
| При `version_conflict` — понятное сообщение и перезагрузка актуальных данных | SHOULD |

### 2.3. Persistence

| Правило | Уровень |
| --- | --- |
| При работе через DuckDB-store настройки **переживают рестарт** API | MUST |
| Seed при первом запуске совпадает с дефолтом fixture | MUST |

### 2.4. Проводка в продукт

| Флаг / источник | Поведение при `false` / источник | Уровень |
| --- | --- | --- |
| `learningTests` | скрыть/заглушить админ/обучающие зоны тестов | MUST |
| `practiceRequestsBoard` | скрыть/заглушить доску запросов на практику | MUST |
| `unicraftCatalog` | скрыть/заглушить unicraft-каталог в learning/admin | MUST |
| Филиалы в формах профиля/онбординга | опции из `getSettings().branches`, не только статический список | MUST |

---

## 3. Аналитика админа

### 3.1. Экраны

| Экран | Правило | Уровень |
| --- | --- | --- |
| `/admin` | лёгкий обзор + ссылка на подробную аналитику | MUST |
| `/admin/analytics` | KPI + графики; пункт в admin-навигации | MUST |
| Доступ | только `admin`; иначе Access Denied / 403 API | MUST |

### 3.2. API

`GET /api/v1/admin/metrics?from=&to=` — только admin.

| Блок ответа | Содержание | Уровень |
| --- | --- | --- |
| `period` | `{ from, to }` в ISO/дате дня | MUST |
| `kpis` | usersTotal, usersByRole, studentsByStage, materialsDraft, materialsReviewed, newsActive, practiceOpen, practiceAwaitingReview, employeesRisk, employeesOverdue | MUST |
| `series.activityByDay` | `{ date, events }[]` из audit за период | MUST |
| `series.actionsTop` | топ audit-actions за период (до 10) | MUST |
| `series.usersByRole` / `studentsByStage` / `practiceByStatus` | массивы `{ key, label, value }` для столбцов/pie | MUST |
| `series.learningTests` | attempts / passed по тестам или дням (если store доступен) | SHOULD |

Невалидный период → `400 validation_error`. Без токена admin → `401/403`.

### 3.3. UI графиков

| Элемент | Уровень |
| --- | --- |
| Фильтр периода: 7 / 30 / 90 дней | MUST |
| KPI-плитки | MUST |
| Линейный график активности (audit по дням) | MUST |
| Столбцы: роли пользователей и/или этапы студентов | MUST |
| Pie/столбцы: практика по статусам | MUST |
| Бар/таблица: топ действий аудита | MUST |
| Библиотека: Recharts | MUST |

---

## 4. Acceptance (локально)

| # | Шаг | Ожидание |
| --- | --- | --- |
| S1 | Admin открывает `/admin/settings`, меняет название + флаг, сохраняет с reason | успех; version↑; событие в `/audit` |
| S2 | Рестарт API (DuckDB mode) | настройки сохранены |
| S3 | Выключить `learningTests`, обновить UI зон тестов | зона скрыта/заглушка |
| A1 | Admin открывает `/admin/analytics` | KPI и графики за 30 дней |
| A2 | Смена периода 7/90 | series пересчитываются |
| A3 | Employee/HR открывает `/admin/analytics` или `GET /admin/metrics` | Access Denied / 403 |

См. также дополнение в [`local-api-acceptance-v0.9.md`](local-api-acceptance-v0.9.md).

---

## 5. Вне scope v1

- Экспорт графиков в Excel/PDF  
- Сравнение филиалов на карте, когортный retention  
- Расширение JSON settings (логотип, SMTP, лимиты)  
,