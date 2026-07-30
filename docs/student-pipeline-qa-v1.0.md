# Пайплайн роли «Студент» — продуктовая спецификация и QA (v1.0)

| Поле | Значение |
| --- | --- |
| Версия | 1.0 |
| Дата | 29.07.2026 |
| Статус | Аналитический / QA-источник; **не** замена глоссария |
| Канон терминов | [`project-source/2026-07-23/glossary-v0.2.docx`](project-source/2026-07-23/glossary-v0.2.docx) |
| Связанный код | `frontend/lib/auth/demoAuth.js`, `frontend/components/AppShell.js`, `frontend/app/my-program`, `frontend/components/StudentProgramClient.js`, `frontend/components/CuratorQueueClient.js`, `backend/internal/fixture/students.go`, `backend/internal/handler/students.go` |

## Назначение

Документ фиксирует полный технический пайплайн преднаймовой роли **Студент** для:

1. продуктового проектирования (в т.ч. саморегистрация и апрув HR);
2. полного QA / приёмочного прогона;
3. честной карты gaps «спека ↔ текущая реализация».

### Легенда статусов правил

| Метка | Значение |
| --- | --- |
| **ЗАФИКСИРОВАНО** | Правило из глоссария или однозначно реализовано в коде |
| **ПРЕДЛАГАЕТСЯ** | Целевое правило для QA и последующей реализации; не исполняемая логика до решения заказчика |
| **ТРЕБУЕТ УТВЕРЖДЕНИЯ** | Термин/правило глоссария; нельзя закреплять в БД/бизнес-логике до решения заказчика |

Термин **«Студент»** в глоссарии помечен **ТРЕБУЕТ УТВЕРЖДЕНИЯ**. До утверждения заказчиком спорные правила в этом документе помечены как **ПРЕДЛАГАЕТСЯ**.

---

## 1. Роль и границы доступа

### 1.1. Определение (глоссарий)

**Студент** — участник предварительной теоретической программы или практикума, ещё не принятый в штат. Это продуктовый статус для отделения обучения от найма. Коэффициент 0 не должен автоматически делать человека студентом.

- Создаёт / изменяет: HR или администратор обучения присваивает после зачисления; меняет при завершении, отказе или трудоустройстве.
- Доступ: студент, HR, куратор и назначенные проверяющие.

Смежные роли:

| Роль | Статус в глоссарии | Зона относительно студента |
| --- | --- | --- |
| Кандидат | УТОЧНЕНО | Человек до трудоустройства; может пересекаться с отбором |
| Куратор | ЗАФИКСИРОВАНО | Сопровождение потока, учебные задания |
| Практикум | ЗАФИКСИРОВАНО | Групповой этап ~4–7 дней |
| Стажёр | ТРЕБУЕТ УТВЕРЖДЕНИЯ | Уже в штате после приёма |
| Сотрудник | ЗАФИКСИРОВАНО | Принят в штат |

### 1.2. Текущий кабинет студента (реализация)

Демо-вход: `student@wrapper.local` / `Student2026!` → id `STUDENT-01`, роль `student`, home `/my-program`.

| Маршрут | В боковом меню | Назначение |
| --- | --- | --- |
| `/my-program` | да | Этап, куратор, задания практикума |
| `/learning` | да | Теоретическая часть / каталог материалов |
| `/assistant` | да | AI-наставник по учебным материалам |
| `/news` | нет (shell) | Лента новостей |
| `/profile` | нет (shell) | Профиль |

**Запрещены** для роли `student` (ожидается Access Denied): `/hr/*`, `/admin/*`, `/audit`, `/curator`, `/my-stage`, `/my-practice`, `/practice`, `/reviews`, `/team`, `/practice-requests`.

### 1.3. Матрица RACI (целевая для QA)

| Действие | Студент | Куратор | HR | Admin |
| --- | --- | --- | --- | --- |
| Саморегистрация заявки | R | — | I | I |
| Approve / reject регистрации | — | — | A/R | A/R |
| Enroll в программу (без self-register) | — | C | A/R | A/R |
| Назначить / сменить куратора | — | — | A/R | A/R |
| Просмотр теории `/learning` | R | C | C | C |
| AI-наставник | R | R | R | R |
| Смена stage (theory→practicum→decision) | — | R | A/R | A/R |
| Назначить учебное задание | — | R | R | R |
| Сдать evidence задания | R | — | — | — |
| Review задания (passed / needs_rework / failed) | — | R | R | R |
| Hire / reject / withdraw | — | — | A/R | A/R |
| Новости / профиль | R | R | R | R |
| CRUD учёток `/admin/users` | — | — | — | A/R |

R = выполняет, A = отвечает, C = консультирует / видит, I = информируется, — = нет доступа.

---

## 2. Целевой end-to-end пайплайн

```mermaid
flowchart TD
  Register["POST register / UI /register"]
  Pending["Учётка pending"]
  LoginDenied["Логин в кабинет запрещён"]
  HrQueue["HR /hr/registrations"]
  Approve["Approve + curatorId"]
  Reject["Reject + reason"]
  Active["User active + StudentAccount theory/in_progress"]
  Theory["Теория: /learning + /assistant"]
  Practicum["Stage practicum + tasks"]
  Decision["Stage decision"]
  Hired["status hired"]
  Rejected["status rejected/withdrawn"]
  PostHire["Post-hired: ТРЕБУЕТ УТВЕРЖДЕНИЯ"]

  Register --> Pending --> LoginDenied
  Pending --> HrQueue
  HrQueue --> Approve --> Active
  HrQueue --> Reject
  Active --> Theory --> Practicum --> Decision
  Decision --> Hired --> PostHire
  Decision --> Rejected
```

### Шаги happy path

| # | Шаг | Актор | UI | API (цель / факт) | Ожидаемый статус | Аудит |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | Саморегистрация | Кандидат | `/register` | **ПРЕДЛАГАЕТСЯ** `POST /api/v1/auth/register` | заявка / user `pending`, роль student | `registration_submitted` |
| 2 | Гейтинг | Система | экран «ожидает одобрения» | логин отклоняет pending | нет сессии кабинета | — |
| 3 | Approve | HR | `/hr/registrations` | **ПРЕДЛАГАЕТСЯ** `POST .../approve` | user `active` + `StudentAccount` stage=`theory`, status=`in_progress`, curator задан | `registration_approved` + `student_enrolled` |
| 3b | Reject | HR | там же | **ПРЕДЛАГАЕТСЯ** `POST .../reject` | `rejected` / без доступа | `registration_rejected` |
| 4 | Логин студента | Студент | `/login` → `/my-program` | demo auth сейчас; целевой — active user | сессия role=student | — |
| 5 | Теория | Студент | `/learning`, `/assistant` | materials / AI chat | материалы `reviewed` видимы | AI — по наличию ключей |
| 6 | Практикум | Куратор/HR | `/curator` | `PATCH /api/v1/students/{id}` stage=`practicum` | stage practicum | `student_stage_advanced` |
| 7 | Задания | Куратор → Студент → Куратор | curator queue / my-program | create / submit / review practicum-tasks | цикл ≤3 попыток | `student_task_*` |
| 8 | Decision | Куратор/HR | `/curator` advance | `PATCH` stage=`decision` | stage decision | `student_stage_advanced` |
| 9 | Решение о найме | HR | **ПРЕДЛАГАЕТСЯ** UI; API есть | `PATCH` status=`hired`\|`rejected`\|`withdrawn` | финальный статус | `student_hired` / `_rejected` / `_withdrawn` |
| 10 | После hired | HR | — | **ТРЕБУЕТ УТВЕРЖДЕНИЯ** | см. §7 | — |

### Доменные статусы программы (реализация)

**Stage:** `theory` → `practicum` → `decision`

**Student status:** `in_progress` | `hired` | `rejected` | `withdrawn`

**Task status:** `assigned` → `submitted` → (`assigned` при needs_rework и attempt&lt;3) → `reviewed`

**Review result:** `passed` | `needs_rework` | `failed`

**Попытки:** до 3 (`maxStudentTaskAttempts = 3`), согласовано с глоссарием «Попытка» (ЗАФИКСИРОВАНО: до трёх попыток в основном цикле).

---

## 3. Матрица БЗ-кейсов для QA

Формат: **ID** | приоритет | тип | предусловия | шаги | ожидаемый результат.

Легенда готовности: `[now]` — проверяемо на текущем demo; `[after]` — после реализации регистрации / HR UI.

### A. Auth и регистрация — целевое `[after]`

| ID | P | Тип | Предусловия | Шаги | Ожидание |
| --- | --- | --- | --- | --- | --- |
| A1 | P0 | UI/API | `/register` доступна | пустые поля; невалидный email; слабый пароль; дубликат email | validation_error; дубликат → already_exists |
| A2 | P0 | UI/API | нет учётки с email | валидная форма → submit | создаётся pending; сообщение об ожидании HR |
| A3 | P0 | UI | есть pending | логин тем же email/паролем | отказ; текст «ожидает одобрения HR»; кабинет недоступен |
| A4 | P0 | UI/API | pending в очереди | HR approve + curatorId | user active; StudentAccount theory/in_progress; логин → `/my-program` |
| A5 | P0 | UI/API | pending | HR reject + reason | нет доступа; повторная регистрация: **ПРЕДЛАГАЕТСЯ** запрет тем же email до ручной очистки / новый email |
| A6 | P1 | API | уже approved | повторный approve | идемпотентный успех или конфликт; без второго StudentAccount |
| A7 | P0 | security | сессии student/master/employee | открыть `/hr/registrations`, вызвать registrations API | 403 / Access Denied |

### B. Навигация и изоляция роли `[now]`

| ID | P | Тип | Предусловия | Шаги | Ожидание |
| --- | --- | --- | --- | --- | --- |
| B1 | P0 | UI | login student | проверить нав | «Моя программа», «Обучение», «AI-наставник»; доступны news/profile |
| B2 | P0 | UI | login student | открыть `/hr`, `/admin`, `/curator`, `/my-stage`, `/practice`, `/reviews` | Access Denied |
| B3 | P0 | UI | login student | после логина | redirect `/my-program` |
| B4 | P0 | API | token student STUDENT-01 | `GET /students/STUDENT-01` ок; чужой id | self 200; чужой → forbidden/not visible |

### C. Моя программа `[now]` (с оговоркой hardcode STUDENT-01)

| ID | P | Тип | Предусловия | Шаги | Ожидание |
| --- | --- | --- | --- | --- | --- |
| C1 | P0 | UI | student с куратором | открыть `/my-program` | видны ФИО/этап/статус/куратор; степпер theory/practicum/decision |
| C2 | P0 | UI | есть tasks | список заданий | статус, «Попытка N из 3», skillTag/dueAt при наличии |
| C3 | P0 | UI/API | task `assigned` | пустой comment; валидный submit | пустой → ошибка; успех → `submitted`, форма скрыта |
| C4 | P0 | e2e | needs_rework, attempt&lt;3 | куратор needs_rework → студент снова сдаёт | status снова `assigned`, attempt+1, evidence очищен |
| C5 | P0 | e2e | attempt=3 или failed | needs_rework на 3-й / failed | status `reviewed`, повторная сдача недоступна |
| C6 | P0 | security | stage decision | студент пытается PATCH status hired | forbidden; UI нет кнопок hire |

### D. Обучение и AI `[now]`

| ID | P | Тип | Предусловия | Шаги | Ожидание |
| --- | --- | --- | --- | --- | --- |
| D1 | P0 | UI | student | `/learning` | каталог/материалы доступны; нет HR-админ вкладок публикации |
| D2 | P1 | UI/API | ключи AI или fallback | вопрос по материалу / вне базы | ответ с источниками или честный отказ к куратору/наставнику |
| D3 | P1 | UI | успешный ответ AI | клик по источнику | переход на материал |

### E. Куратор (смежные e2e) `[now]`

| ID | P | Тип | Предусловия | Шаги | Ожидание |
| --- | --- | --- | --- | --- | --- |
| E1 | P0 | UI | employee с isCurator / curator workspace | `/curator` | только студенты своего потока |
| E2 | P0 | UI/API | студент в потоке | create task; review passed/needs_rework/failed | audit `student_task_assigned` / `student_task_reviewed` |
| E3 | P0 | UI | student theory | «Перевести на практикум», затем на «Решение» | stage обновлён; audit `student_stage_advanced` |
| E4 | P0 | API | curator token | PATCH status=hired | forbidden: «Решение о найме… только HR» |

### F. HR (программа + регистрации)

| ID | P | Тип | Готовность | Предусловия | Шаги | Ожидание |
| --- | --- | --- | --- | --- | --- | --- |
| F1 | P0 | UI/API | API `[now]`, UI `[after]` | HR token | `POST /students` с curator; UI enroll | StudentAccount theory/in_progress; audit `student_enrolled` |
| F2 | P0 | UI/API | `[after]` | pending queue | approve/reject | см. A4/A5 |
| F3 | P0 | API `[now]`, UI `[after]` | student на decision | PATCH hired/rejected/withdrawn | статус + audit `student_hired` и т.д. |
| F4 | P1 | API `[now]` | HR | PATCH curatorId | куратор сменён; студент в новой очереди |

### G. Негатив / безопасность / регрессия

| ID | P | Тип | Готовность | Шаги | Ожидание |
| --- | --- | --- | --- | --- | --- |
| G1 | P0 | API | `[now]` | submit чужого task id | forbidden |
| G2 | P0 | API | `[now]` | employee/master token на create student / review | forbidden где предусмотрено |
| G3 | P1 | UI | `[after]` / admin users | blocked учётка студента | логин запрещён |
| G4 | P0 | regression | `[now]` | прогон [`local-api-acceptance-v0.9.md`](local-api-acceptance-v0.9.md) шаги 1–17 | без регрессий employee/master/HR/admin |

---

## 4. Спецификация регистрации и апрува HR (**ПРЕДЛАГАЕТСЯ**)

Нефункциональные требования (пароли, хранение, конкурентность, security, async) вынесены отдельно: [`auth-registration-requirements-v1.0.md`](auth-registration-requirements-v1.0.md).

### 4.1. Зачем отдельно от существующих контуров

| Контур | Что делает | Чего не делает |
| --- | --- | --- |
| Admin `/admin/users` | CRUD учёток `active`/`blocked` | нет pending, нет публичной регистрации |
| HR `/hr/new` | карточка **сотрудника** + план развития | не создаёт login-учётку студента |
| Students API | enroll программы HR/admin | нет self-service заявки |
| **Новый контур** | заявка → pending → HR approve | связывает учётку и StudentAccount |

### 4.2. Модель данных (черновик)

**RegistrationRequest** (или расширение UserAccount):

| Поле | Тип | Примечание |
| --- | --- | --- |
| id | string | |
| email | string | unique, case-insensitive |
| fullName | string | ≤120 |
| phone | string | optional |
| passwordHash | secret | не отдавать в API list |
| role | `student` | по умолчанию только student |
| status | `pending` \| `approved` \| `rejected` | approve создаёт/активирует user |
| rejectReason | string | при reject |
| curatedCuratorId | string | задаётся на approve |
| createdAt / decidedAt / decidedBy | | |

После approve:

1. UserAccount: `status=active`, `role=student` (если отдельная сущность users).
2. StudentAccount: как `CreateStudent` — stage=`theory`, status=`in_progress`, curator обязателен.
3. Связь user.id ↔ student.id (предпочтительно один id или явное `userId` на StudentAccount).

User statuses целевые: `pending` | `active` | `rejected` | `blocked` (сейчас в коде users только `active`/`blocked`).

### 4.3. API (черновик контракта)

| Method | Path | Auth | Описание |
| --- | --- | --- | --- |
| POST | `/api/v1/auth/register` | public | body: email, fullName, phone?, password → 201 pending |
| GET | `/api/v1/registrations?status=pending` | HR/admin | очередь |
| POST | `/api/v1/registrations/{id}/approve` | HR/admin | body: `{ curatorId, curatorName? }` |
| POST | `/api/v1/registrations/{id}/reject` | HR/admin | body: `{ reason }` |

Существующий students API остаётся для ручного enroll без self-register:

| Method | Path | Auth |
| --- | --- | --- |
| GET/POST | `/api/v1/students` | list: curator/HR/admin; create: HR/admin |
| GET/PATCH | `/api/v1/students/{id}` | view: self/curator/HR; patch: curator/HR; hire status: HR only |
| GET/POST | `/api/v1/students/{id}/practicum-tasks` | view card; create: curator/HR |
| POST | `/api/v1/practicum-tasks/{id}/submissions` | только тот студент |
| POST | `/api/v1/practicum-tasks/{id}/reviews` | curator/HR/admin |

### 4.4. UI

| Экран | Роль | Поведение |
| --- | --- | --- |
| `/register` | public | форма; ссылка с `/login` «Зарегистрироваться» |
| post-register / pending login | public | «Заявка на рассмотрении у HR» |
| `/hr/registrations` | HR/admin | список pending; Approve (выбор куратора) / Reject (причина) |
| Sidebar HR | HR | пункт «Регистрации» рядом с «Сотрудники» |

### 4.5. Правила валидации (предложение)

- Email обязателен, unique среди users + registrations.
- Пароль: политика как у demo или согласованный минимум (длина, не пустой).
- Approve без curatorId → validation_error (как у CreateStudent).
- Студент не видит чужие регистрации и admin users.

---

## 5. Карта gaps: спека ↔ код

| Возможность | Спека / цель | Сейчас |
| --- | --- | --- |
| Self-register + pending | §4 | **нет** |
| HR очередь регистраций UI/API | `/hr/registrations` | **нет** |
| HR UI enroll студента | форма зачисления | **нет** (есть `POST /students`) |
| HR UI hire/reject/withdraw | кнопки на decision | **нет** (API PATCH status есть; куратор UI только stage/tasks) |
| `/my-program` от session user.id | свой id | **hardcode `STUDENT-01`** |
| OpenAPI `/students` + register | docs/openapi | **нет** |
| Student в local-api-acceptance | §6 | **нет** |
| siteSearch catalog для STUDENT | разделы кабинета | **пусто** |
| Demo student в root README | credentials | **не указан** (есть в `demoAuth.js`) |
| Кабинеты my-program / learning / assistant | вкладки | **есть** |
| Backend StudentStore + audit | stages/tasks | **есть** |
| Куратор `/curator` | очередь | **есть** |
| Термин «Студент» утверждён | глоссарий | **ТРЕБУЕТ УТВЕРЖДЕНИЯ** |

---

## 6. Acceptance-сценарий (runbook)

Запуск окружения — как в [`local-api-acceptance-v0.9.md`](local-api-acceptance-v0.9.md): fixture backend + frontend `NEXT_PUBLIC_DATA_SOURCE=api`. Добавить `NEXT_PUBLIC_STUDENT_API_TOKEN` и токен куратора/сотрудника-куратора по `.env.example`.

### 6A. Доступно сейчас (demo)

1. Войти `student@wrapper.local` / `Student2026!` → `/my-program` (кейсы B1–B3, C1–C2).
2. Проверить Access Denied на `/hr`, `/admin`, `/curator` (B2).
3. Открыть `/learning` и `/assistant` — smoke (D1–D2).
4. Выйти; войти сотрудником с кураторством (или HR на `/curator` при наличии потока) → назначить задание студенту потока (E2).
5. Под студентом сдать задание с комментарием (C3); под куратором — `needs_rework`, затем повторная сдача (C4); отдельно `passed` / `failed` (E2, C5).
6. Куратор: theory → practicum → decision (E3).
7. API под HR: `PATCH` status=`hired` → audit `student_hired`; под куратором тот же PATCH → forbidden (E4, F3 API).
8. API: чужой submit / list students под student → forbidden (B4, G1).
9. Регрессия: шаги 1–17 из acceptance v0.9 (G4).

### 6B. После реализации регистрации `[after]`

1. `/register` → валидная заявка → pending (A1–A2).
2. Логин pending → отказ с сообщением (A3).
3. HR `/hr/registrations` → approve + curator → логин студента → три вкладки (A4, B1).
4. Reject отдельной заявки → нет доступа (A5).
5. Master/student не открывают очередь (A7).
6. Полный путь theory → tasks → decision → HR hired в UI (F2–F3).
7. `/my-program` показывает данные **текущего** user.id, не hardcode (gap закрыт).

### Правильный результат

- Студент работает только в преднаймовом контуре.
- Куратор ведёт задания и этапы, но не кадрит найм.
- HR (после реализации) контролирует вход на платформу через апрув и финальный статус программы.
- Аудит фиксирует enroll, stage, tasks, hire/reject.

---

## 7. Открытые вопросы заказчика (**ТРЕБУЕТ УТВЕРЖДЕНИЯ** / решения)

Эти пункты **не блокируют** QA текущего demo-контура, но блокируют закрепление в схеме БД и продакшен-логике.

1. **Утверждение термина «Студент»** в глоссарии (сейчас ТРЕБУЕТ УТВЕРЖДЕНИЯ). Если компания использует другое слово — заменить до финализации API/БД.
2. **Область регистрации:** только роль student (принято по умолчанию в §4) или универсальная заявка с выбором роли HR при апруве?
3. **После `hired`:** автосоздание Employee + учётка employee; только статус студента + ручной онбординг `/hr/new`; или переход в «Стажёр» (тоже ТРЕБУЕТ УТВЕРЖДЕНИЯ)?
4. **Уведомления:** email/in-app при approve/reject регистрации и при hire/reject (вне текущего demo-контура уведомлений)?
5. **Повторная регистрация** после reject: тот же email запрещён навсегда / cooldown / разблокировка HR?
6. **Связь Кандидат ↔ Студент:** отдельные сущности или единый жизненный цикл статусов?

---

## 8. Чеклист тест-рана (ID)

Отмечать при прогоне:

**Сейчас:** B1 B2 B3 B4 C1 C2 C3 C4 C5 C6 D1 D2 D3 E1 E2 E3 E4 F1(API) F3(API) F4 G1 G2 G4

**После регистрации:** A1 A2 A3 A4 A5 A6 A7 F1(UI) F2 F3(UI) G3 + §6B

---

## 9. Рекомендуемый порядок реализации (вне scope этого документа)

1. Утвердить §7 п.1–3 с заказчиком.
2. Pending user + `POST /auth/register` + гейтинг логина.
3. HR `/hr/registrations` approve/reject → CreateStudent.
4. Убрать hardcode `STUDENT-01` в `/my-program`.
5. HR UI решения hired/rejected/withdrawn на decision.
6. OpenAPI + acceptance §6B + README demo credentials.
7. siteSearch для STUDENT.

---

## История

| Версия | Дата | Изменение |
| --- | --- | --- |
| 1.0 | 29.07.2026 | Первый выпуск: пайплайн, RACI, БЗ A–G, спека register/HR, gaps, acceptance, вопросы заказчика |
