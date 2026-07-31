# Пилотный контур: постоянная база и реальные учётные записи

## Что меняется

- `STORAGE_MODE=duckdb` сохраняет операционные данные после перезапуска.
- `AUTH_MODE=local_accounts` переносит проверку email и пароля на backend.
- Учётные записи и хэши паролей хранятся в DuckDB раздельно.
- Пароли обрабатываются PBKDF2-SHA256 с индивидуальной солью и не попадают в API, аудит или frontend-сборку.
- Backend выдаёт короткоживущую подписанную сессию в cookie `wrapper_session` с флагом `HttpOnly`.
- Заблокированная администратором учётная запись немедленно перестаёт проходить проверку сессии.

## Первый запуск

1. Скопируйте `.env.pilot.example` в `.env.pilot`.
2. Замените все значения `CHANGE_ME`.
3. Не переносите `NEXT_PUBLIC_*_API_TOKEN` в пилотную frontend-конфигурацию.
4. В `frontend/.env.local` задайте:

   ```dotenv
   NEXT_PUBLIC_DATA_SOURCE=api
   NEXT_PUBLIC_AUTH_MODE=api_session
   NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
   BACKEND_API_ORIGIN=http://localhost:8080
   ```

5. Проверьте конфигурацию без запуска API:

   ```powershell
   .\backend\run-pilot.ps1 -CheckOnly
   ```

6. Запустите API:

   ```powershell
   .\backend\run-pilot.ps1
   ```

При первой и только первой инициализации пустой базы создаётся администратор из
`BOOTSTRAP_ADMIN_*`. При следующих запусках эти значения не перезаписывают существующую
учётную запись. После входа создавайте остальных пользователей в разделе
`Администрирование → Пользователи`.

## Требования к паролям

- 12–256 символов;
- строчная и заглавная буквы;
- цифра;
- специальный символ.

Созданный администратором пользователь сразу получает постоянную учётную запись.
Поле временного пароля отображается только при `NEXT_PUBLIC_AUTH_MODE=api_session`.

## Проверка пилота

1. Войти под bootstrap-администратором.
2. Создать сотрудника и связанную учётную запись сотрудника.
3. Перезапустить backend.
4. Убедиться, что обе записи сохранились и вход сотрудника работает.
5. Заблокировать учётную запись и проверить, что её сессия перестала работать.
6. Проверить аудит создания и блокировки пользователя.

## Резервное копирование

DuckDB рассчитан на один процесс-писатель. Для согласованной файловой копии:

1. остановите backend;
2. скопируйте файл из `DATABASE_PATH` и каталог `UPLOAD_DIRECTORY`;
3. сохраните копии в отдельном защищённом хранилище;
4. периодически проверяйте восстановление на отдельном пути.

Пример после остановки API:

```powershell
$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
Copy-Item -LiteralPath '.\data\pilot\wrapper.duckdb' -Destination ".\backups\wrapper-$stamp.duckdb"
Copy-Item -LiteralPath '.\data\pilot\uploads' -Destination ".\backups\uploads-$stamp" -Recurse
```

## Перед доступом из интернета

- включить `ENV=production`;
- использовать HTTPS и внешний reverse proxy;
- установить `ALLOWED_ORIGIN` в точный HTTPS-адрес frontend;
- задать `REGISTRATION_INVITE_CODE` (обязателен для `pilot`/`production`) и раздавать его только целевым пользователям; ротация — смена env + рестарт API;
- для Google-входа: OAuth 2.0 Client ID (Web) в Google Cloud Console, Authorized JavaScript origins = HTTPS URL фронта; один ID в `GOOGLE_OAUTH_CLIENT_ID` и `NEXT_PUBLIC_GOOGLE_OAUTH_CLIENT_ID`. Первый вход через Google создаёт заявку `pending`; кабинет — только после approve назначенным апрувером;
- апрув заявок только у фиксированного списка email (`REGISTRATION_APPROVER_EMAILS` / `NEXT_PUBLIC_REGISTRATION_APPROVER_EMAILS`, по умолчанию `marsianinp6@gmail.com`). Роль HR и тестовое переключение ролей апрув не дают. Окно апрувера: `/approvals`. Апрувер при первом Google-входе получает доступ сразу и токен для API очереди;
- не публиковать `DEV_*_TOKEN` и `NEXT_PUBLIC_*_API_TOKEN`;
- `SEED_FIXTURES=true` только с анонимизированным `data/fixtures/employees.json`, иначе `false` и пустая БД;
- в `STORAGE_MODE=fixture` заявки на регистрацию не переживают рестарт — для пилота `duckdb` + `local_accounts`;
- хранить `.env.pilot` и резервные копии вне Git;
- настроить автоматические бэкапы и контроль восстановления;
- ограничить сетевой доступ к backend и файлу DuckDB.

Production-конфигурация не запускается с `dev_static`, демонстрационным tenant,
`SEED_FIXTURES=true` или localhost в `ALLOWED_ORIGIN`.
