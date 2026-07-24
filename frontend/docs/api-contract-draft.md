# Черновой API-контракт frontend ↔ backend

Версия DTO: `development-draft-2026-07-24-v15`. Актуальная read/write версия зафиксирована в `../../docs/openapi-v0.2.yaml`; `openapi-v0.1.yaml` остаётся исторической read-only версией.

## Методы repository и реализованные endpoints

| Метод UI | Предлагаемый endpoint | Назначение |
|---|---|---|
| `getMyDevelopment()` | `GET /api/v1/employees/{id}/current-stage` | Мой этап и следующая практика; временный ID до появления авторизации |
| `getEmployees(filters)` | `GET /api/v1/employees?query=&scope=&includeArchived=` | Список HR и метрики; реализовано |
| `getEmployee(id)` | `GET /api/v1/employees/{id}` | Карточка сотрудника; реализовано |
| `updateEmployeeProfile(id, input)` | `PATCH /api/v1/employees/{id}` | HR изменяет ФИО, филиал, статус и должность; реализовано |
| `deleteEmployee(id, input)` | `DELETE /api/v1/employees/{id}` | HR мягко удаляет (архивирует) карточку; реализовано |
| `getStages()` / `getStage(id)` | `GET /api/v1/stages[/{id}]` | Справочник этапов; реализовано |
| `createStage(input)` | `POST /api/v1/stages` | HR создаёт этап; реализовано |
| `updateStage(id, input)` | `PATCH /api/v1/stages/{id}` | HR редактирует этап; реализовано |
| `archiveStage(id, input)` | `DELETE /api/v1/stages/{id}` | HR архивирует неиспользуемый этап; реализовано |
| `getSkills()` / `getSkill(id)` | `GET /api/v1/skills[/{id}]` | Версионируемый справочник навыков; реализовано |
| `createSkill(input)` | `POST /api/v1/skills` | HR создаёт навык; реализовано |
| `updateSkill(id, input)` | `PATCH /api/v1/skills/{id}` | HR редактирует навык; реализовано |
| `archiveSkill(id, input)` | `DELETE /api/v1/skills/{id}` | HR архивирует навык, не связанный с комплектом или сотрудником; реализовано |
| `getSkillKits()` / `getSkillKit(id)` | `GET /api/v1/skill-kits[/{id}]` | Seed-комплекты К2.1, К3.1, К4, К6 и К6.1; реализовано |
| `getCoefficients()` / `getCoefficient(id)` | `GET /api/v1/coefficients[/{id}]` | Фиксированная шкала 0, 1, 1.05, 1.1, 1.15, 1.2; реализовано |
| `updateCoefficientLabel(id, input)` | `PATCH /api/v1/coefficients/{id}` | HR меняет только название; причина, версия и аудит обязательны |
| `getTeams(filters)` / `getTeam(id)` | `GET /api/v1/teams[/{id}]` | Справочник команд; реализовано |
| `createTeam(input)` | `POST /api/v1/teams` | HR создаёт команду; реализовано |
| `updateTeam(id, input)` | `PATCH /api/v1/teams/{id}` | HR редактирует команду; реализовано |
| `archiveTeam(id, input)` | `DELETE /api/v1/teams/{id}` | HR архивирует неиспользуемую команду; реализовано |
| `createEmployee(input)` | `POST /api/v1/employees` | HR создаёт полную карточку сотрудника |
| `assignDevelopmentPlan(id, input)` | `POST /api/v1/employees/{id}/development-plan-assignments` | HR назначает программу и текущий этап |
| `getAssessmentHistory(id)` | `GET /api/v1/employees/{id}/assessment-history` | История оценок; реализовано |
| `getEmployeeLearningProgress(id)` | `GET /api/v1/employees/{id}/learning-progress` | Уроки и тесты в HR-карточке; read-only, только HR |
| `getPracticalTask(id)` | `GET /api/v1/practical-tasks/{id}` | Данные проверки практики; реализовано |
| `getPracticalTasks(filters)` | `GET /api/v1/practical-tasks?employeeId=&reviewerId=&status=&query=` | Журнал сотрудника и очередь назначенного проверяющего |
| `getAuditEvents(filters)` | `GET /api/v1/audit-events` | Неизменяемый журнал операций; только HR |
| `submitPracticeReview(id, input, actor)` | `POST /api/v1/practical-tasks/{id}/reviews` | Однократная финальная оценка назначенным проверяющим |
| `recordAttestation(employeeId, input, actor)` | `POST /api/v1/employees/{id}/attestations` | Мастер фиксирует результат аттестации |
| `changeCoefficient(employeeId, input, actor)` | `POST /api/v1/employees/{id}/coefficient-changes` | HR изменяет коэффициент |

Каждый mock/API-ответ имеет одинаковую оболочку:

```json
{
  "data": {},
  "meta": {
    "contractVersion": "development-draft-2026-07-24-v14",
    "requestId": "mock-request-0001",
    "generatedAt": "2026-07-22T09:00:00.000Z",
    "source": "mock"
  }
}
```

Реализованный ответ `GET /api/v1/employees` сохраняет эту оболочку:

```json
{
  "data": {
    "items": [],
    "total": 0,
    "summary": {
      "total": 10,
      "risk": 6,
      "overdue": 1,
      "readyAfterAttestation": 1
    }
  },
  "meta": {
    "contractVersion": "development-draft-2026-07-24-v14",
    "requestId": "local-0001",
    "generatedAt": "2026-07-22T09:00:00Z",
    "source": "fixture"
  }
}
```

Поддерживаются `scope=all|risk|ready` и поиск `query` по ID, имени, филиалу, этапу и сценарию.

## Статусы

- этап: `not_started`, `in_progress`, `blocked`, `overdue`, `ready_for_review`, `completed`;
- жизненный цикл практики: `not_required`, `assigned`, `in_progress`, `awaiting_review`, `closed`;
- решение по практике: `accepted`, `accepted_with_comments`, `not_accepted`;
- аттестация: `not_ready`, `ready`, `scheduled`, `passed`, `failed`;
- риск: `no_risk`, `attention_required`, `at_risk`;
- операция UI: `idle`, `loading`, `success`, `empty`, `pending`, `completed`, `failed`, `conflict`.
- навык: `active`, `inactive`, `archived`;
- подтверждение состава комплекта: `confirmed_in_qualification_source`, `confirmed_in_learning_source`, `requires_catalog_owner_review`.
- курс сотрудника: `not_started`, `in_progress`, `completed`;
- урок: `not_started`, `viewed`, `completed`;
- тест: `not_started`, `submitted`, `reviewed`.

Учебный балл отображается как зафиксированный результат без автоматического
`passed`: ключи ответов, проходные баллы и число попыток пока не согласованы.
Учебный тест не выдаёт допуск, не меняет коэффициент и не создаёт риск.

Коды передаются на английском, русские подписи строятся на frontend. Даты передаются в ISO 8601, коэффициенты — числами.

## Финальная оценка практики

Пример запроса:

```json
{
  "decision": "accepted_with_comments",
  "score": 7,
  "criteria": [
    { "id": "safe", "passed": true },
    { "id": "surface", "passed": true },
    { "id": "folds", "passed": false },
    { "id": "edges", "passed": true }
  ],
  "comment": "На правой кромке обнаружен залом.",
  "expectedVersion": 1
}
```

Правила:

1. Задание вручную назначает мастер. Попытку один раз отправляет назначенный сотрудник: обязательный комментарий и 1–5 фотографий JPEG/PNG/WebP до 10 МБ каждая.
2. Решение принимает пользователь, назначенный на конкретное задание. Backend получает ID и роль из Bearer-токена и сверяет оба значения с `assignedReviewer`; жёсткого ограничения на роль мастера в операции оценки нет.
3. Допустимы три решения: `accepted`, `accepted_with_comments`, `not_accepted`.
4. Оценка — целое число от `0` до `10`. Для `accepted` должны быть выполнены все обязательные критерии.
5. Для `accepted_with_comments` и `not_accepted` обязателен непустой комментарий.
6. После любого решения жизненный цикл задания получает статус `closed`, а решение остаётся отдельным полем `currentReview.decision`.
7. Финальная оценка создаётся один раз и не редактируется и не отменяется. Изменение результата относится к будущему отдельному комиссионному процессу.
8. Операция оценки не создаёт следующую попытку и не меняет риск или счётчик неудачных проверок.
9. Финальная запись содержит автора, его роль, время и версию.
10. Результат аттестации фиксирует мастер. Следующий коэффициент доступен только при `attestation.status = passed`, а изменяет его HR.
11. `expectedVersion` защищает от перезаписи чужих изменений. Несовпадение возвращает `409 version_conflict`.
12. Задание, проекция сотрудника, операция и аудит сохраняются в одной транзакции DuckDB.
13. Карточку сотрудника создаёт HR. ID уникален и соответствует `^[A-Z0-9][A-Z0-9_-]{2,31}$`.
14. Программу и этап назначает HR с `expectedVersion`. Если плановая дата раньше текущей даты, этап получает `overdue`, а риск — `at_risk` с источником `stage_overdue`.

Пример успешного результата операции:

```json
{
  "data": {
    "operationId": "mock-operation-0001",
    "status": "completed",
    "entityId": "PT-2026-019",
    "version": 2,
    "effectiveScore": 7,
    "effectiveDecision": "accepted_with_comments"
  },
  "meta": {
    "contractVersion": "development-draft-2026-07-24-v14",
    "requestId": "mock-request-0005",
    "generatedAt": "2026-07-22T09:05:00.000Z",
    "source": "mock"
  }
}
```

## Ошибки

| HTTP | Код | Когда |
|---|---|---|
| `401` | `unauthorized` | Bearer-токен отсутствует или не прошёл проверку |
| `403` | `forbidden` | Пользователь не совпадает с назначенным проверяющим |
| `404` | `not_found` | Сотрудник или задание не найдено |
| `409` | `version_conflict` | Устарела версия карточки |
| `409` | `already_exists` | Сотрудник с таким ID уже существует |
| `409` | `skill_in_use` | Навык связан с активным комплектом или карточкой сотрудника |
| `422` | `validation_error` | Нарушены критерии, диапазон оценки или правило комментария |

Устаревший endpoint отмены финального результата оставлен в backend только для явного ответа `403 forbidden` старому клиенту и не входит в актуальный OpenAPI-контракт. Аттестация и изменение коэффициента создают отдельные записи аудита, а не перезаписывают историю.
