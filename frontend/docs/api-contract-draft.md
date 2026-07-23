# Черновой API-контракт frontend ↔ backend

Версия DTO: `development-draft-2026-07-23-v6`. Актуальная read/write версия зафиксирована как API v0.8 в `../../docs/openapi-v0.2.yaml`; `openapi-v0.1.yaml` остаётся исторической read-only версией.

## Методы repository и реализованные endpoints

| Метод UI | Предлагаемый endpoint | Назначение |
|---|---|---|
| `getMyDevelopment()` | `GET /api/v1/employees/{id}/current-stage` | Мой этап и следующая практика; временный ID до появления авторизации |
| `getEmployees(filters)` | `GET /api/v1/employees?query=&scope=` | Список HR и метрики; реализовано |
| `getEmployee(id)` | `GET /api/v1/employees/{id}` | Карточка сотрудника; реализовано |
| `createEmployee(input)` | `POST /api/v1/employees` | HR создаёт полную карточку сотрудника |
| `assignDevelopmentPlan(id, input)` | `POST /api/v1/employees/{id}/development-plan-assignments` | HR назначает программу и текущий этап |
| `getAssessmentHistory(id)` | `GET /api/v1/employees/{id}/assessment-history` | История оценок; реализовано |
| `getPracticalTask(id)` | `GET /api/v1/practical-tasks/{id}` | Данные проверки практики; реализовано |
| `submitPracticeReview(id, input, actor)` | `POST /api/v1/practical-tasks/{id}/reviews` | Реализованное подтверждение или непройденная проверка |
| `cancelPracticeConfirmation(id, input, actor)` | `POST /api/v1/practical-tasks/{id}/confirmation-cancellations` | Реализованная аудируемая отмена подтверждения |
| `recordAttestation(employeeId, input, actor)` | `POST /api/v1/employees/{id}/attestations` | Мастер фиксирует результат аттестации |
| `changeCoefficient(employeeId, input, actor)` | `POST /api/v1/employees/{id}/coefficient-changes` | HR изменяет коэффициент |

Каждый mock/API-ответ имеет одинаковую оболочку:

```json
{
  "data": {},
  "meta": {
    "contractVersion": "development-draft-2026-07-23-v6",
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
    "contractVersion": "development-draft-2026-07-22-v2",
    "requestId": "local-0001",
    "generatedAt": "2026-07-22T09:00:00Z",
    "source": "fixture"
  }
}
```

Поддерживаются `scope=all|risk|ready` и поиск `query` по ID, имени, филиалу, этапу и сценарию.

## Статусы

- этап: `not_started`, `in_progress`, `blocked`, `overdue`, `ready_for_review`, `completed`;
- практика: `not_required`, `assigned`, `in_progress`, `awaiting_review`, `confirmed`, `check_failed`;
- аттестация: `not_ready`, `ready`, `scheduled`, `passed`, `failed`;
- риск: `no_risk`, `attention_required`, `at_risk`;
- операция UI: `idle`, `loading`, `success`, `empty`, `pending`, `completed`, `failed`, `conflict`.

Коды передаются на английском, русские подписи строятся на frontend. Даты передаются в ISO 8601, коэффициенты — числами.

## Подтверждение практики

Пример запроса:

```json
{
  "decision": "check_failed",
  "score": 75,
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
2. Решение принимает только мастер, назначенный на конкретное задание. В v0.8 write-запрос содержит локальный Bearer-токен, а backend сам получает из своей конфигурации ID и роль мастера, HR или сотрудника. Режим `dev_static` запрещён при `ENV=production`; промышленная версия должна проверять токен доверенного IdP.
3. Отдельного решения `rejected` нет: допустимы только `confirmed` и `check_failed`.
4. Оценка — целое число от `0` до `100`. Для `confirmed` должны быть выполнены все обязательные критерии.
5. Для `check_failed` обязателен комментарий минимум из 10 символов; текущая попытка закрывается и создаётся новая.
6. Подтверждённую оценку можно изменить; требуется причина, а предыдущая версия сохраняется в аудите.
7. Подтверждение можно отменить с обязательной причиной. Автор, время и отменённая версия остаются в аудите.
8. При нескольких действующих противоречивых оценках итогом считается минимальная.
9. После двух непройденных попыток сотрудник получает статус `at_risk`; успешная следующая попытка снимает риск, созданный неудачами.
10. Результат аттестации фиксирует мастер. Следующий коэффициент доступен только при `attestation.status = passed`, а изменяет его HR.
11. `expectedVersion` защищает от перезаписи чужих изменений. Несовпадение возвращает `409 version_conflict`.
12. Практика, аттестация и коэффициент сохраняются вместе с операцией и неизменяемым аудитом в одной транзакции DuckDB.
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
    "effectiveScore": 75,
    "effectiveDecision": "check_failed",
    "nextAttempt": {
      "id": "PT-2026-019-A3",
      "attemptNumber": 3,
      "status": "assigned"
    }
  },
  "meta": {
    "contractVersion": "development-draft-2026-07-22-v2",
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
| `403` | `forbidden` | Подтверждает не мастер |
| `404` | `not_found` | Сотрудник или задание не найдено |
| `409` | `version_conflict` | Устарела версия карточки |
| `409` | `already_exists` | Сотрудник с таким ID уже существует |
| `422` | `validation_error` | Нарушены критерии, комментарий или причина изменения |

Для проверки практики `403` также возвращается мастеру, который не назначен на это задание. Отмена подтверждения, аттестация и изменение коэффициента должны создавать отдельные записи аудита, а не перезаписывать историю.
