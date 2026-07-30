package duckdbstore

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

const (
	passwordIterations = 210_000
	passwordSaltBytes  = 24
	passwordHashBytes  = 32
)

func (store *Store) ListUsers(filter fixture.UserListFilter) ([]fixture.UserAccount, error) {
	accounts, err := store.loadUserAccounts(context.Background(), store.db)
	if err != nil {
		return nil, err
	}
	return fixture.NewUserStoreWithAccounts(accounts, nil).ListUsers(filter)
}

func (store *Store) GetUser(id string) (fixture.UserAccount, bool, error) {
	var payload string
	err := store.db.QueryRowContext(context.Background(), `
		SELECT payload::VARCHAR
		FROM user_accounts
		WHERE tenant_id = ? AND id = ?`, store.tenantID, strings.TrimSpace(id)).Scan(&payload)
	if err == sql.ErrNoRows {
		return fixture.UserAccount{}, false, nil
	}
	if err != nil {
		return fixture.UserAccount{}, false, fmt.Errorf("get user account: %w", err)
	}
	var item fixture.UserAccount
	if err := json.Unmarshal([]byte(payload), &item); err != nil {
		return fixture.UserAccount{}, false, fmt.Errorf("decode user account: %w", err)
	}
	return item, true, nil
}

func (store *Store) CreateUser(input fixture.UserCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.UserOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()

	if store.requirePasswords {
		if err := validatePassword(input.TemporaryPassword); err != nil {
			return fixture.UserOperationResult{}, err
		}
	}
	accounts, err := store.loadUserAccounts(context.Background(), store.db)
	if err != nil {
		return fixture.UserOperationResult{}, err
	}
	view := fixture.NewUserStoreWithAccounts(accounts, nil)
	result, err := view.CreateUser(input, actor, now)
	if err != nil {
		return fixture.UserOperationResult{}, err
	}
	after, ok, err := view.GetUser(result.EntityID)
	if err != nil || !ok {
		return fixture.UserOperationResult{}, fmt.Errorf("created user account %q disappeared", result.EntityID)
	}

	var salt, hash []byte
	if input.TemporaryPassword != "" {
		salt, hash, err = hashPassword(input.TemporaryPassword)
		if err != nil {
			return fixture.UserOperationResult{}, err
		}
	}
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.UserOperationResult{}, fmt.Errorf("begin user creation: %w", err)
	}
	defer tx.Rollback()
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "user_create", "user_account", result.EntityID, actor, now); err != nil {
		return fixture.UserOperationResult{}, err
	}
	if err := insertUserAccount(ctx, tx, store.tenantID, after); err != nil {
		return fixture.UserOperationResult{}, err
	}
	if len(hash) > 0 {
		if err := insertCredential(ctx, tx, store.tenantID, after.ID, salt, hash, now); err != nil {
			return fixture.UserOperationResult{}, err
		}
	}
	afterPayload, _ := json.Marshal(after)
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-user", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "user_account", EntityID: after.ID,
		Action: "user_created", Actor: actor, After: afterPayload,
		Metadata: map[string]any{"reason": strings.TrimSpace(input.Reason)}, OccurredAt: now,
	}); err != nil {
		return fixture.UserOperationResult{}, err
	}
	if err := completeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.UserOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.UserOperationResult{}, fmt.Errorf("commit user creation: %w", err)
	}
	return result, nil
}

func (store *Store) UpdateUser(id string, input fixture.UserUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.UserOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()

	accounts, err := store.loadUserAccounts(context.Background(), store.db)
	if err != nil {
		return fixture.UserOperationResult{}, err
	}
	view := fixture.NewUserStoreWithAccounts(accounts, nil)
	before, ok, err := view.GetUser(id)
	if err != nil {
		return fixture.UserOperationResult{}, err
	}
	if !ok {
		return fixture.UserOperationResult{}, &fixture.PracticeError{Code: "not_found", Message: "Учётная запись не найдена."}
	}
	result, err := view.UpdateUser(id, input, actor, now)
	if err != nil {
		return fixture.UserOperationResult{}, err
	}
	after, ok, err := view.GetUser(id)
	if err != nil || !ok {
		return fixture.UserOperationResult{}, fmt.Errorf("updated user account %q disappeared", id)
	}
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.UserOperationResult{}, fmt.Errorf("begin user update: %w", err)
	}
	defer tx.Rollback()
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "user_update", "user_account", id, actor, now); err != nil {
		return fixture.UserOperationResult{}, err
	}
	afterPayload, _ := json.Marshal(after)
	update, err := tx.ExecContext(ctx, `
		UPDATE user_accounts
		SET role = ?, status = ?, version = ?, payload = CAST(? AS JSON), updated_at = ?
		WHERE tenant_id = ? AND id = ? AND version = ?`,
		after.Role, after.Status, after.Version, string(afterPayload), now.UTC(),
		store.tenantID, id, input.ExpectedVersion)
	if err != nil {
		return fixture.UserOperationResult{}, fmt.Errorf("update user account: %w", err)
	}
	affected, _ := update.RowsAffected()
	if affected != 1 {
		return fixture.UserOperationResult{}, &fixture.PracticeError{Code: "version_conflict", Message: "Учётная запись уже изменена. Обновите данные и повторите действие."}
	}
	action := "user_updated"
	if before.Status != after.Status && after.Status == fixture.UserStatusBlocked {
		action = "user_blocked"
	} else if before.Status != after.Status && after.Status == fixture.UserStatusActive {
		action = "user_unblocked"
	}
	beforePayload, _ := json.Marshal(before)
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-user", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "user_account", EntityID: id,
		Action: action, Actor: actor, Before: beforePayload, After: afterPayload,
		Metadata: map[string]any{"reason": strings.TrimSpace(input.Reason)}, OccurredAt: now,
	}); err != nil {
		return fixture.UserOperationResult{}, err
	}
	if err := completeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.UserOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.UserOperationResult{}, fmt.Errorf("commit user update: %w", err)
	}
	return result, nil
}

// AuthenticateCredentials verifies a local pilot account without revealing
// whether the email, account status, or password was the failing factor.
func (store *Store) AuthenticateCredentials(email, password string) (fixture.UserAccount, bool, error) {
	var payload string
	var salt, expectedHash []byte
	var iterations int
	err := store.db.QueryRowContext(context.Background(), `
		SELECT u.payload::VARCHAR, c.password_salt, c.password_hash, c.iterations
		FROM user_accounts u
		JOIN auth_credentials c ON c.tenant_id = u.tenant_id AND c.user_id = u.id
		WHERE u.tenant_id = ? AND u.email = ? AND u.status = ?`,
		store.tenantID, strings.ToLower(strings.TrimSpace(email)), fixture.UserStatusActive,
	).Scan(&payload, &salt, &expectedHash, &iterations)
	if err == sql.ErrNoRows {
		return fixture.UserAccount{}, false, nil
	}
	if err != nil {
		return fixture.UserAccount{}, false, fmt.Errorf("authenticate local account: %w", err)
	}
	actualHash, err := pbkdf2.Key(sha256.New, password, salt, iterations, len(expectedHash))
	if err != nil {
		return fixture.UserAccount{}, false, fmt.Errorf("derive password hash: %w", err)
	}
	if subtle.ConstantTimeCompare(actualHash, expectedHash) != 1 {
		return fixture.UserAccount{}, false, nil
	}
	var account fixture.UserAccount
	if err := json.Unmarshal([]byte(payload), &account); err != nil {
		return fixture.UserAccount{}, false, fmt.Errorf("decode authenticated account: %w", err)
	}
	return account, true, nil
}

func (store *Store) EnsureBootstrapAdmin(ctx context.Context, id, email, displayName, password string, now time.Time) error {
	var count int
	if err := store.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM user_accounts WHERE tenant_id = ?`, store.tenantID).Scan(&count); err != nil {
		return fmt.Errorf("count user accounts: %w", err)
	}
	if count > 0 {
		return nil
	}
	_, err := store.CreateUser(fixture.UserCreateInput{
		ID: strings.TrimSpace(id), Email: strings.ToLower(strings.TrimSpace(email)),
		Role: fixture.RoleAdmin, DisplayName: strings.TrimSpace(displayName),
		TemporaryPassword: password,
		Reason:            "Первичная учётная запись администратора пилотного контура.",
	}, fixture.ReviewActor{
		ID: strings.TrimSpace(id), Role: fixture.RoleAdmin, DisplayName: strings.TrimSpace(displayName),
	}, now)
	if err != nil {
		return fmt.Errorf("bootstrap administrator: %w", err)
	}
	return nil
}

func (store *Store) SeedDefaultUsers(ctx context.Context) error {
	var count int
	if err := store.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM user_accounts WHERE tenant_id = ?`, store.tenantID).Scan(&count); err != nil {
		return fmt.Errorf("count default user accounts: %w", err)
	}
	if count > 0 {
		return nil
	}
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin default user seed: %w", err)
	}
	defer tx.Rollback()
	for _, account := range fixture.DefaultUserAccounts() {
		if err := insertUserAccount(ctx, tx, store.tenantID, account); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit default user seed: %w", err)
	}
	return nil
}

type userAccountQuery interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func (store *Store) loadUserAccounts(ctx context.Context, queryer userAccountQuery) ([]fixture.UserAccount, error) {
	rows, err := queryer.QueryContext(ctx, `
		SELECT payload::VARCHAR
		FROM user_accounts
		WHERE tenant_id = ?
		ORDER BY lower(email), id`, store.tenantID)
	if err != nil {
		return nil, fmt.Errorf("list user accounts: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.UserAccount, 0)
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan user account: %w", err)
		}
		var item fixture.UserAccount
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			return nil, fmt.Errorf("decode user account: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user accounts: %w", err)
	}
	return items, nil
}

func insertUserAccount(ctx context.Context, tx *sql.Tx, tenantID string, item fixture.UserAccount) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("encode user account: %w", err)
	}
	createdAt, err := time.Parse(time.RFC3339Nano, item.CreatedAt)
	if err != nil {
		return fmt.Errorf("parse user created time: %w", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, item.UpdatedAt)
	if err != nil {
		return fmt.Errorf("parse user updated time: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_accounts(
			tenant_id, id, email, role, status, version, payload, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?)`,
		tenantID, item.ID, strings.ToLower(item.Email), item.Role, item.Status, item.Version,
		string(payload), createdAt, updatedAt)
	if err != nil {
		return fmt.Errorf("insert user account: %w", err)
	}
	return nil
}

func insertCredential(ctx context.Context, tx *sql.Tx, tenantID, userID string, salt, hash []byte, now time.Time) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO auth_credentials(
			tenant_id, user_id, password_salt, password_hash, iterations, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		tenantID, userID, salt, hash, passwordIterations, now.UTC())
	if err != nil {
		return fmt.Errorf("insert user credential: %w", err)
	}
	return nil
}

func hashPassword(password string) ([]byte, []byte, error) {
	salt := make([]byte, passwordSaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return nil, nil, fmt.Errorf("generate password salt: %w", err)
	}
	hash, err := pbkdf2.Key(sha256.New, password, salt, passwordIterations, passwordHashBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("derive password hash: %w", err)
	}
	return salt, hash, nil
}

func validatePassword(password string) error {
	if utf8.RuneCountInString(password) < 12 || utf8.RuneCountInString(password) > 256 {
		return &fixture.PracticeError{Code: "validation_error", Message: "Временный пароль должен содержать 12–256 символов."}
	}
	var lower, upper, digit, symbol bool
	for _, char := range password {
		switch {
		case unicode.IsLower(char):
			lower = true
		case unicode.IsUpper(char):
			upper = true
		case unicode.IsDigit(char):
			digit = true
		default:
			symbol = true
		}
	}
	if !lower || !upper || !digit || !symbol {
		return &fixture.PracticeError{Code: "validation_error", Message: "Временный пароль должен содержать строчную и заглавную буквы, цифру и специальный символ."}
	}
	return nil
}
