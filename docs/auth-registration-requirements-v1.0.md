# Требования: регистрация, аккаунты, пароли, безопасность, конкурентность (v1.0)

| Поле | Значение |
| --- | --- |
| Версия | 1.0 |
| Дата | 29.07.2026 |
| Статус | **ПРЕДЛАГАЕТСЯ** — требования к реализации; не замена глоссария |
| Связь | [`student-pipeline-qa-v1.0.md`](student-pipeline-qa-v1.0.md) §4 (продуктовый поток регистрации студента) |
| Базис в коде | `backend/internal/auth`, `backend/internal/fixture/users.go`, optimistic `expectedVersion` в write-API |

Документ фиксирует **нефункциональные и security-требования** к контуру учёток и регистрации. Продуктовый happy path (pending → HR approve → кабинет студента) описан в пайплайне студента; здесь — обязательные правила хранения, доступа, гонок и асинхронности.

Легенда приоритета требований: **MUST** / **SHOULD** / **MAY** (RFC 2119).

---

## 1. Регистрация

### 1.1. Область

| Правило | Уровень |
| --- | --- |
| Публичная саморегистрация создаёт только заявку на роль **student** (не employee/master/HR/admin) | MUST |
| До approve HR заявитель **не** получает доступ к кабинету (`/my-program`, `/learning`, …) | MUST |
| Endpoint регистрации публичный: `POST /api/v1/auth/register` (без Bearer) | MUST |
| Approve / reject — только HR или admin | MUST |
| При approve обязательно указать `curatorId` (как при `POST /students`) | MUST |
| Ручной enroll через `POST /students` (без self-register) остаётся допустимым для HR/admin | SHOULD |
| Email verification / invite-link | MAY (вне минимального контура; решение заказчика) |

### 1.2. Входные данные регистрации

| Поле | Правило |
| --- | --- |
| email | обязателен; нормализация `trim` + lowercase для уникальности; формат RFC-подобного локального паттерна проекта |
| fullName / displayName | обязателен; 1–120 символов Unicode |
| phone | опционален; если передан — базовая нормализация, без хранения «как есть» с лишними пробелами |
| password | обязателен; передаётся **только** в теле register/login по HTTPS; никогда не логируется и не пишется в audit payload |
| role | клиент **не** выбирает; сервер фиксирует `student` |

### 1.3. Исходы регистрации

| Исход | HTTP | Поведение |
| --- | --- | --- |
| Успех | 201 | создаётся запись `pending`; в ответе **нет** password/passwordHash; сообщение «ожидает одобрения HR» |
| Дубликат email (active/pending/blocked) | 409 `already_exists` | одинаковый текст для active и pending, чтобы не раскрывать статус существующей учётки **SHOULD** |
| Валидация | 400 `validation_error` | без утечки внутренних деталей |
| Rate limit превышен | 429 | см. §5 |

### 1.4. Жизненный цикл заявки / учётки

```
register → pending
pending + HR approve → active (+ StudentAccount theory/in_progress)
pending + HR reject  → rejected
active  + admin/HR block → blocked
blocked + unblock        → active (только если не rejected-заявка без повторного approve)
```

| Правило | Уровень |
| --- | --- |
| Повторный approve уже `active` — идемпотентный успех **или** 409 без второго StudentAccount | MUST |
| Reject требует непустой `reason` (лимит длины, напр. 500) | MUST |
| Политика повторной регистрации после reject | **ТРЕБУЕТ УТВЕРЖДЕНИЯ** заказчика (запрет того же email / cooldown / ручная разблокировка HR) |

---

## 2. Хранение паролей

### 2.1. Запреты

| Правило | Уровень |
| --- | --- |
| Пароль в открытом виде в БД, логах, audit `before`/`after`, ответах API, фронтовых `localStorage` как «password» | MUST NOT |
| Хранение только SHA-256 / MD5 / plain Base64 от пароля | MUST NOT |
| Передача пароля в query string или URL path | MUST NOT |

### 2.2. Алгоритм (целевой)

| Правило | Уровень |
| --- | --- |
| Хранить **password hash** через adaptive KDF: **Argon2id** (предпочтительно) или **bcrypt** cost ≥ 12 | MUST |
| Уникальная соль на запись (встроена в argon2/bcrypt encoding) | MUST |
| Параметры KDF (memory/time/parallelism или cost) — в конфигурации сервера, не в клиенте | MUST |
| При логине: verify через библиотечный `Compare` / `argon2.IDKey` + `subtle.ConstantTimeCompare` на фиксированном результате | MUST |
| Миграция hash при повышении параметров (rehash on successful login) | SHOULD |
| Demo-контур (`demoAuth.js` plaintext в репозитории) **не** является моделью продакшена; при появлении register API demo-пароли заменяются на hash-хранилище | MUST (для ENV≠dev) |

### 2.3. Политика пароля (минимум до решения ИБ заказчика)

| Правило | Уровень |
| --- | --- |
| Длина 8–128 символов | MUST |
| Запрет пустого и из одних пробелов | MUST |
| Проверка на совпадение с email / displayName | SHOULD |
| Сложность (цифра/буква/символ) | MAY — согласовать с заказчиком |
| Смена пароля / reset по email | MAY — отдельный эпик |

### 2.4. Секреты в ответе и на клиенте

| Правило | Уровень |
| --- | --- |
| JSON list/get user/registration **никогда** не включает `password`, `passwordHash`, salt | MUST |
| После login клиент хранит только session token / opaque session id, не пароль | MUST |
| Текущий demo session в `localStorage` допустим только для local demo; для продакшена — httpOnly Secure cookie **или** короткий access token | SHOULD |

---

## 3. Аккаунты

### 3.1. Модель статусов (целевая)

Расширение относительно текущего `users` (`active` \| `blocked`):

| status | Смысл | Логин в кабинет |
| --- | --- | --- |
| `pending` | заявка на рассмотрении HR | запрещён |
| `active` | доступ разрешён по роли | разрешён |
| `rejected` | заявка отклонена | запрещён |
| `blocked` | заблокирован admin/HR после активации | запрещён |

### 3.2. Инварианты

| Правило | Уровень |
| --- | --- |
| Email уникален case-insensitive среди всех статусов (или явно задокументированное исключение для rejected — см. §1.4) | MUST |
| Роль `student` связана с `StudentAccount` после approve (один user → один student program record) | MUST |
| Admin CRUD `/api/v1/users` не подменяет очередь регистраций: создание admin-ом сразу `active` остаётся отдельным путём | MUST |
| HR не управляет admin-учётками; HR управляет approve/reject регистраций студентов и кадровыми employee-карточками | MUST |
| Optimistic concurrency: write-операции с `expectedVersion`; при рассинхроне — `version_conflict` (как в students/users сейчас) | MUST |
| Любое изменение статуса учётки / approve / reject / block пишет audit с actor, без секретов | MUST |
| `linkedEmployeeId` для студента до hire — пустой; заполнение после hire — по решению §7 пайплайна студента | SHOULD |

### 3.3. Поля, видимые по ролям

| Поле | Self (student) | HR | Admin |
| --- | --- | --- | --- |
| id, email, displayName, status, role | да | да | да |
| rejectReason | свой при rejected | да | да |
| passwordHash | нет | нет | нет |
| список всех pending | нет | да | да |

---

## 4. Многопоточность и конкурентный доступ

Опирается на текущий паттерн backend: `sync.RWMutex` / `sync.Mutex` в fixture-stores и `expectedVersion` на мутациях.

### 4.1. MUST

| ID | Требование |
| --- | --- |
| C1 | Все мутации registration/user/student в одном use-case (approve = user active + create StudentAccount + audit) выполняются **атомарно** в рамках одного store-lock **или** одной DB-транзакции (DuckDB/SQL). Частичный успех запрещён. |
| C2 | Уникальность email проверяется и фиксируется под той же блокировкой/транзакцией, что и insert — защита от double-submit двух параллельных `POST /register`. |
| C3 | Параллельные `approve` / `reject` одной заявки: ровно один победитель; второй получает `version_conflict` или `already_exists` / «уже обработана». |
| C4 | Параллельный submit одного practicum-task: `expectedVersion` + запрет повторного submit в статусе `submitted`. |
| C5 | In-memory fixture: `RWMutex` на store; не отдавать наружу указатели на внутренние map-значения без копирования snapshot. |
| C6 | Persistent mode: транзакции + unique index на `lower(email)`. |

### 4.2. SHOULD

| ID | Требование |
| --- | --- |
| C7 | Не держать HTTP-клиентские вызовы (email, внешние API) внутри DB-транзакции / под мьютексом store. |
| C8 | Read-path list registrations использует read-lock / snapshot isolation, не блокируя register надолго. |
| C9 | Нагрузочный тест: N параллельных register одного email → ровно одна 201, остальные 409. |

### 4.3. Запреты

| Правило | Уровень |
| --- | --- |
| Check-then-act по email без синхронизации (TOCTOU) | MUST NOT |
| «Пожарная» запись audit после commit без гарантии доставки в том же атомарном контуре при падении процесса — для approve/reject audit MUST быть в той же транзакции | MUST |

---

## 5. Безопасность

### 5.1. Аутентификация и авторизация

| Правило | Уровень |
| --- | --- |
| Write API (кроме public register) требует Bearer / session; неизвестный токен → единый `unauthorized` без различия «нет токена» vs «неверный» на публичных timing-sensitive путях где возможно | MUST |
| Сравнение секретов — constant-time (как `subtle.ConstantTimeCompare` в `auth.go`) | MUST |
| `ENV=production` запрещает `dev_static` токены (уже в backend README) | MUST |
| Ролевые границы: student не видит `/hr/registrations`, list students чужих, чужие submissions | MUST |
| IDOR: доступ к `/students/{id}` только self / assigned curator / HR / admin | MUST |
| CORS: явный `AllowedOrigin`; credentials только для доверенного origin | MUST |

### 5.2. Публичный register / login

| Правило | Уровень |
| --- | --- |
| HTTPS only в staging/production | MUST |
| Rate limit по IP (+ опционально по email): register и login | MUST |
| Uniform error на неудачный login («неверный email или пароль»), без раскрытия pending vs active vs missing | SHOULD |
| Задержка / backoff после N неудачных login | SHOULD |
| CAPTCHA / proof-of-work при злоупотреблениях | MAY |
| Заголовки безопасности фронта: не кэшировать страницы login/register с Cache-Control sensitive | SHOULD |

### 5.3. Данные и аудит

| Правило | Уровень |
| --- | --- |
| PII (email, phone, FIO) — минимально необходимый доступ; phone не в публичных списках без нужды | SHOULD |
| Audit: кто approve/reject/block, когда, entity id; **без** password и полных копий hash | MUST |
| Admin audit-контур регистраций виден admin; HR видит operational approve/reject своего контура | SHOULD (согласовать с правилами `/audit`) |

### 5.4. Клиент

| Правило | Уровень |
| --- | --- |
| Пароль в controlled input `type=password`; не писать в analytics/error-reporting | MUST |
| XSS: не вставлять user-generated HTML из ФИО/reason без escape | MUST |
| CSRF: для cookie-session — SameSite + CSRF token; для Bearer из memory — меньший риск, но не класть токен в URL | MUST |

---

## 6. Асинхронность

Разделение: **синхронный критический путь** (auth, register, approve) vs **асинхронные побочные эффекты**.

### 6.1. Синхронно (MUST завершиться до ответа клиенту)

| Операция | Почему |
| --- | --- |
| Валидация + hash пароля + запись pending | клиент должен получить однозначный 201/4xx |
| Approve/reject + создание StudentAccount + audit | без «одобрено, но студента нет» |
| Login verify + проверка status ∈ {active} | гейтинг кабинета |

Хеширование Argon2id на register/login выполняется синхронно в goroutine запроса; при росте RPS — пул / ограничение concurrent hash **SHOULD**, чтобы не исчерпать CPU.

### 6.2. Асинхронно (SHOULD / MAY, после commit)

| Операция | Уровень | Правило |
| --- | --- | --- |
| Email «заявка принята» / «одобрено» / «отклонено» | MAY | только **после** успешного commit; retry с идемпотентным outbox; сбой email **не** откатывает approve |
| In-app notification HR о новой заявке | SHOULD | после commit; at-least-once допустим |
| Пересчёт поискового индекса / embeddings | не относится к register | не блокировать register |

### 6.3. Модель доставки побочных эффектов

| Правило | Уровень |
| --- | --- |
| Transactional outbox **или** «запись notification job в той же транзакции» | SHOULD |
| Воркеры идемпотентны по `operationId` / `registrationId`+eventType | MUST (если async включён) |
| Frontend не polling-штормит: для очереди HR — ручной refresh или интервал ≥ N секунд / SSE позже | SHOULD |
| Длинные операции (AI chat, embed) не разделяют мьютекс с user store | MUST |

### 6.4. Таймауты

| Правило | Уровень |
| --- | --- |
| HTTP-таймаут register/login с учётом стоимости KDF (например 5–15 s) | SHOULD |
| Клиент показывает pending-состояние кнопки; повторный клик не шлёт второй register без отмены первого (UI debounce) | SHOULD |

---

## 7. Соответствие текущей реализации (gaps)

| Требование | Сейчас |
| --- | --- |
| Self-register + pending | нет |
| Password hash store | нет (demo plaintext / static Bearer) |
| User status pending/rejected | нет (только active/blocked) |
| Optimistic version на users/students | есть |
| Store mutex / fixture concurrency | есть |
| Constant-time token compare | есть (Bearer) |
| Production запрет dev_static | задокументирован |
| Rate limit register/login | нет |
| Async outbox уведомлений | нет (синхронные notifications API отдельно) |

---

## 8. Критерии приёмки (выдержка для QA)

1. Два параллельных `POST /register` с одним email → одна 201, одна 409; в БД одна pending.
2. `password` / `passwordHash` отсутствуют во всех GET и audit JSON.
3. Login pending → отказ без входа в кабинет; текст не раскрывает лишнего **SHOULD**.
4. Approve под конкуренцией двух HR → один StudentAccount, один audit approve.
5. Argon2id/bcrypt verify проходит; plaintext в таблице секретов отсутствует.
6. Student token не открывает `/api/v1/registrations`.
7. Email-уведомление (если включено) при падении SMTP не откатывает уже одобренную заявку.

---

## История

| Версия | Дата | Изменение |
| --- | --- | --- |
| 1.0 | 29.07.2026 | Первый выпуск: регистрация, пароли, аккаунты, конкурентность, security, async |
