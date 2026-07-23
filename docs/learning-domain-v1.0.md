# Учебный домен платформы — черновик v1.0

Дата: 23.07.2026  
Основание: материалы VinylStudio Education / Unicraft и согласованные правила проекта.

## Цель

Раздел «Обучение» становится версионируемой базой знаний и основой будущего
учебного контура. Текущая версия работает локально без API. Она не заменяет
Unicraft, не выдаёт допуск и не принимает кадровых или финансовых решений.

## Разделение понятий

| Понятие | Значение |
|---|---|
| `viewed` | Пользователь открыл материал |
| `completed` | Пользователь выполнил обязательные действия материала |
| `passed` | Получен проходной результат проверки знаний |
| `approved` | Уполномоченный сотрудник выдал допуск или подтвердил результат |
| Практический балл | Шкала 0–10, которую ставит назначенный проверяющий |
| Решение по практике | Отдельное значение: `accepted`, `accepted_with_comments` или `not_accepted` |
| Отметка качества | Отдельная экспертная шкала 1–5 по состоянию результата |
| Аттестация | Самостоятельное решение, после которого может измениться коэффициент |

Просмотр, выполнение, успешный тест, подтверждение практики, допуск и аттестация
не должны сворачиваться в один статус.

## Основные сущности

### `learning_course`

- `id`, `slug`, `title`, `category`, `summary`;
- `status`, `sort_order`;
- `source_system`, `source_course_id`;
- `content_version`, `published_at`, `retired_at`;
- `created_by`, `created_at`, `updated_at`.

### `learning_material`

- `id`, `course_id`, `title`, `material_type`;
- `source_material_id`;
- `content`, `extraction_method`;
- `required`, `sort_order`;
- `content_hash`, `source_version`;
- `review_status`, `reviewed_by`, `reviewed_at`.

`material_type`: `text`, `video_summary`, `ocr_document`, `checklist`,
`quality_standard`, `safety_instruction`.

### `employee_learning_progress`

- `employee_id`, `course_id`, `material_id`;
- `status`;
- `viewed_at`, `completed_at`, `passed_at`;
- `test_score`, `attempt_count`;
- `approved_by`, `approved_at`;
- `source_version`, `version`.

Обновление прогресса и запись аудита выполняются одной транзакцией.

### `qualification_level`

- `coefficient`, `title`;
- `anti_gravel_scope`, `vinyl_scope`;
- `experience_requirements`;
- `attestation_required`;
- `valid_from`, `valid_to`, `version`.

Уровни из текущего источника: `1.0`, `1.05`, `1.1`, `1.15`, `1.2`.

### `learning_requirement`

Связывает уровень, учебный материал, практическое доказательство или формат
наставничества:

- `id`, `qualification_level_id`;
- `requirement_type`;
- `course_id`, `practice_criterion_id`;
- `minimum_accepted_tasks`;
- `mandatory`, `rule_version`.

### `quality_criterion`

- `code`, `title`, `severity`;
- `description`, `evidence_required`;
- `source_reference_hours`;
- `version`, `valid_from`, `valid_to`.

Поле `source_reference_hours` сохраняет нормо-часы из учебного источника только
для трассировки. Оно не является суммой удержания и не запускает расчёт.

### `quality_inspection`

- `id`, `practice_attempt_id`, `reviewer_id`;
- `quality_mark` от 1 до 5;
- `defects[]`, `comment`, `evidence[]`;
- `created_at`, `version`.

Практическая попытка продолжает хранить отдельный `score` от 0 до 10.

### `learning_source_version`

- `id`, `source_system`, `source_id`;
- `extracted_at`, `extraction_method`;
- `content_hash`, `document_date`;
- `review_status`, `reviewer_id`, `reviewed_at`;
- `supersedes_id`.

Эта сущность позволяет повторить OCR, сравнить редакции и отозвать устаревший
материал без удаления истории.

## Предлагаемый API

### Чтение

- `GET /api/v1/learning/catalog`
- `GET /api/v1/learning/courses/{courseId}`
- `GET /api/v1/learning/qualification-levels`
- `GET /api/v1/learning/quality-criteria`
- `GET /api/v1/employees/{employeeId}/learning-progress`

### Запись

- `POST /api/v1/employees/{employeeId}/learning-events`
- `POST /api/v1/employees/{employeeId}/learning-tests`
- `POST /api/v1/employees/{employeeId}/learning-approvals`

Запросы записи содержат `expectedVersion` и `Idempotency-Key`. Роль и ID автора
backend получает из токена, а не из тела запроса.

## Роли

| Действие | Сотрудник | Мастер | HR | Охрана труда / администратор |
|---|---:|---:|---:|---:|
| Читать опубликованный материал | Да | Да | Да | Да |
| Фиксировать личное ознакомление | Да | Да | Да | Да |
| Оценить практическое задание | Нет | Если назначен проверяющим | Если назначен проверяющим | По назначению |
| Подтвердить допуск по безопасности | Нет | По регламенту | Просмотр | Да |
| Изменить коэффициент после аттестации | Нет | Инициировать | Подтвердить по регламенту | Нет |
| Публиковать новую редакцию | Нет | Рецензировать | Рецензировать | Да |

Окончательная матрица требует согласования с заказчиком и безопасником.

## Защитные ограничения

1. AI и OCR предлагают текст, но публикация медицинской инструкции требует
   проверки ответственным специалистом.
2. Денежные значения, проценты и нормо-часы из документов 2023–2024 годов не
   применяются автоматически.
3. Подозрение на нарушение не равно подтверждённому факту.
4. Система не формирует увольнение, удержание или наказание.
5. Коэффициент изменяется только после успешной аттестации и отдельной
   транзакционной команды.
6. Финальная оценка практики неизменяема; изменение результата возможно только
   будущим отдельным комиссионным процессом.
7. Оценка практики сама не создаёт новую попытку и не меняет риск. Эти действия
   требуют отдельного согласованного процесса.

## Следующий технический шаг

1. Согласовать редакции учебных документов и владельца контента.
2. Добавить таблицы источников, курсов, материалов и прогресса в DuckDB.
3. Реализовать read-only endpoints каталога.
4. Добавить транзакционное событие ознакомления.
5. Только после утверждения ролей подключить тесты, допуски и квалификационные
   требования.
