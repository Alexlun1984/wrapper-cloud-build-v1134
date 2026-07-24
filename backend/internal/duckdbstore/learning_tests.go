package duckdbstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) ListLearningTests(courseID string) ([]fixture.LearningTest, error) {
	rows, err := store.db.QueryContext(context.Background(), `
		SELECT payload::VARCHAR
		FROM learning_test_catalog
		WHERE tenant_id = ? AND (? = '' OR course_id = ?)
		ORDER BY course_id, id`, store.tenantID, courseID, courseID)
	if err != nil {
		return nil, fmt.Errorf("list learning tests: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.LearningTest, 0)
	for rows.Next() {
		var payload string
		var item fixture.LearningTest
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			return nil, fmt.Errorf("decode learning test: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (store *Store) GetLearningTest(id string) (fixture.LearningTest, bool, error) {
	var payload string
	err := store.db.QueryRowContext(context.Background(), `
		SELECT payload::VARCHAR FROM learning_test_catalog
		WHERE tenant_id = ? AND id = ?`, store.tenantID, id).Scan(&payload)
	if err == sql.ErrNoRows {
		return fixture.LearningTest{}, false, nil
	}
	if err != nil {
		return fixture.LearningTest{}, false, err
	}
	var item fixture.LearningTest
	if err := json.Unmarshal([]byte(payload), &item); err != nil {
		return fixture.LearningTest{}, false, err
	}
	return item, true, nil
}

func (store *Store) CreateLearningTest(input fixture.LearningTestCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningTestOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.LearningTestOperationResult{}, err
	}
	defer tx.Rollback()
	var courseCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM learning_course_catalog WHERE tenant_id=? AND id=?`, store.tenantID, strings.TrimSpace(input.CourseID)).Scan(&courseCount); err != nil {
		return fixture.LearningTestOperationResult{}, err
	}
	if courseCount == 0 {
		return fixture.LearningTestOperationResult{}, &fixture.PracticeError{Code: "validation_error", Message: "Выберите существующий курс."}
	}
	items, err := loadLearningTests(ctx, tx, store.tenantID)
	if err != nil {
		return fixture.LearningTestOperationResult{}, err
	}
	view := fixture.NewLearningTestStoreWithItems(items, nil, nil)
	result, err := view.CreateLearningTest(input, actor, now)
	if err != nil {
		return result, err
	}
	after, _, _ := view.GetLearningTest(result.EntityID)
	payload, _ := json.Marshal(after)
	auditPayload, _ := json.Marshal(fixture.RedactLearningTest(after))
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "learning_test_create", "learning_test", after.ID, actor, now); err != nil {
		return result, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO learning_test_catalog(tenant_id,id,course_id,status,version,payload,created_at,updated_at)
		VALUES(?,?,?,?,?,CAST(? AS JSON),?,?)`,
		store.tenantID, after.ID, after.CourseID, after.Status, after.Version, string(payload), now.UTC(), now.UTC()); err != nil {
		return result, fmt.Errorf("persist learning test: %w", err)
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-test", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "learning_test", EntityID: after.ID,
		Action: "learning_test_created", Actor: actor, After: auditPayload,
		Metadata: map[string]any{"reason": strings.TrimSpace(input.Reason)}, OccurredAt: now,
	}); err != nil {
		return result, err
	}
	if err := completeEmployeeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return result, err
	}
	if err := tx.Commit(); err != nil {
		return result, err
	}
	return result, nil
}

func (store *Store) UpdateLearningTest(id string, input fixture.LearningTestUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningTestOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.LearningTestOperationResult{}, err
	}
	defer tx.Rollback()
	items, err := loadLearningTests(ctx, tx, store.tenantID)
	if err != nil {
		return fixture.LearningTestOperationResult{}, err
	}
	view := fixture.NewLearningTestStoreWithItems(items, nil, nil)
	before, ok, _ := view.GetLearningTest(id)
	if !ok {
		return fixture.LearningTestOperationResult{}, &fixture.PracticeError{Code: "not_found", Message: "Тест не найден."}
	}
	result, err := view.UpdateLearningTest(id, input, actor, now)
	if err != nil {
		return result, err
	}
	after, _, _ := view.GetLearningTest(id)
	beforePayload, _ := json.Marshal(fixture.RedactLearningTest(before))
	afterPayload, _ := json.Marshal(after)
	afterAuditPayload, _ := json.Marshal(fixture.RedactLearningTest(after))
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "learning_test_update", "learning_test", id, actor, now); err != nil {
		return result, err
	}
	update, err := tx.ExecContext(ctx, `
		UPDATE learning_test_catalog
		SET status=?, version=?, payload=CAST(? AS JSON), updated_at=?
		WHERE tenant_id=? AND id=? AND version=?`,
		after.Status, after.Version, string(afterPayload), now.UTC(), store.tenantID, id, before.Version)
	if err != nil {
		return result, err
	}
	affected, _ := update.RowsAffected()
	if affected != 1 {
		return result, &fixture.PracticeError{Code: "version_conflict", Message: "Тест уже изменён. Обновите данные."}
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-test", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "learning_test", EntityID: id,
		Action: "learning_test_updated", Actor: actor, Before: beforePayload, After: afterAuditPayload,
		Metadata: map[string]any{"reason": strings.TrimSpace(input.Reason)}, OccurredAt: now,
	}); err != nil {
		return result, err
	}
	if err := completeEmployeeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return result, err
	}
	if err := tx.Commit(); err != nil {
		return result, err
	}
	return result, nil
}

func (store *Store) ListLearningTestAttempts(employeeID, testID string) ([]fixture.LearningTestAttempt, error) {
	rows, err := store.db.QueryContext(context.Background(), `
		SELECT payload::VARCHAR
		FROM learning_test_attempts
		WHERE tenant_id=? AND employee_id=? AND (?='' OR test_id=?)
		ORDER BY submitted_at DESC, id DESC`,
		store.tenantID, employeeID, testID, testID)
	if err != nil {
		return nil, fmt.Errorf("list learning test attempts: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.LearningTestAttempt, 0)
	for rows.Next() {
		var payload string
		var item fixture.LearningTestAttempt
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (store *Store) SubmitLearningTestAttempt(employeeID string, input fixture.LearningTestAttemptInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningTestAttemptResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	if actor.ID == "" {
		return fixture.LearningTestAttemptResult{}, &fixture.PracticeError{Code: "unauthorized", Message: "Для прохождения теста требуется авторизация."}
	}
	if actor.Role != "employee" || actor.ID != employeeID {
		return fixture.LearningTestAttemptResult{}, &fixture.PracticeError{Code: "forbidden", Message: "Проходить тест может только сам сотрудник."}
	}
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.LearningTestAttemptResult{}, err
	}
	defer tx.Rollback()
	var testPayload string
	var test fixture.LearningTest
	err = tx.QueryRowContext(ctx, `
		SELECT payload::VARCHAR FROM learning_test_catalog
		WHERE tenant_id=? AND id=?`, store.tenantID, strings.TrimSpace(input.TestID)).Scan(&testPayload)
	if err == sql.ErrNoRows {
		return fixture.LearningTestAttemptResult{}, &fixture.PracticeError{Code: "not_found", Message: "Тест не найден."}
	}
	if err != nil {
		return fixture.LearningTestAttemptResult{}, err
	}
	if err := json.Unmarshal([]byte(testPayload), &test); err != nil {
		return fixture.LearningTestAttemptResult{}, err
	}
	if test.Status != fixture.LearningTestPublished {
		return fixture.LearningTestAttemptResult{}, &fixture.PracticeError{Code: "conflict", Message: "Тест ещё не опубликован."}
	}
	if input.TestVersion != test.Version {
		return fixture.LearningTestAttemptResult{}, &fixture.PracticeError{Code: "version_conflict", Message: "Тест был изменён. Обновите страницу и начните попытку заново."}
	}
	var progressPayload string
	var progressVersion int
	err = tx.QueryRowContext(ctx, `
		SELECT payload::VARCHAR, version FROM employee_learning_progress
		WHERE tenant_id=? AND employee_id=?`, store.tenantID, employeeID).Scan(&progressPayload, &progressVersion)
	if err == sql.ErrNoRows {
		return fixture.LearningTestAttemptResult{}, &fixture.PracticeError{Code: "not_found", Message: "Сотрудник не найден."}
	}
	if err != nil {
		return fixture.LearningTestAttemptResult{}, err
	}
	var before fixture.EmployeeLearningProgress
	if err := json.Unmarshal([]byte(progressPayload), &before); err != nil {
		return fixture.LearningTestAttemptResult{}, err
	}
	baseline, err := progressLearningTestAttemptCount(before, test)
	if err != nil {
		return fixture.LearningTestAttemptResult{}, err
	}
	if baseline >= test.MaximumAttempts {
		return fixture.LearningTestAttemptResult{}, &fixture.PracticeError{Code: "conflict", Message: "Доступные попытки теста исчерпаны."}
	}
	score, correct, err := fixture.ScoreLearningTestAttempt(test, input.Answers)
	if err != nil {
		return fixture.LearningTestAttemptResult{}, err
	}
	status := fixture.LearningTestFailed
	if score >= test.PassPercent {
		status = fixture.LearningTestPassed
	}
	attempt := fixture.LearningTestAttempt{
		ID:     fmt.Sprintf("learning-attempt-%s-%d-%d", employeeID, baseline+1, now.UnixNano()),
		TestID: test.ID, CourseID: test.CourseID, EmployeeID: employeeID,
		AttemptNumber: baseline + 1, Status: status, ScorePercent: score,
		CorrectAnswers: correct, TotalQuestions: len(test.Questions), TestVersion: test.Version,
		SubmittedAt: now.UTC().Format(time.RFC3339Nano),
	}
	after, err := fixture.ApplyLearningTestAttempt(before, test, attempt, now)
	if err != nil {
		return fixture.LearningTestAttemptResult{}, err
	}
	attemptPayload, _ := json.Marshal(attempt)
	afterPayload, _ := json.Marshal(after)
	result := fixture.LearningTestAttemptResult{
		OperationID: attempt.ID, Status: "completed", EntityID: attempt.ID,
		Version: after.Version, Attempt: attempt,
		AttemptsRemaining: test.MaximumAttempts - attempt.AttemptNumber, Progress: after,
	}
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "learning_test_attempt", "learning_test_attempt", attempt.ID, actor, now); err != nil {
		return result, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO learning_test_attempts(
			tenant_id,id,test_id,employee_id,attempt_number,status,score_percent,test_version,payload,submitted_at
		) VALUES(?,?,?,?,?,?,?,?,CAST(? AS JSON),?)`,
		store.tenantID, attempt.ID, attempt.TestID, employeeID, attempt.AttemptNumber,
		attempt.Status, attempt.ScorePercent, attempt.TestVersion, string(attemptPayload), now.UTC()); err != nil {
		return result, fmt.Errorf("persist learning test attempt: %w", err)
	}
	update, err := tx.ExecContext(ctx, `
		UPDATE employee_learning_progress
		SET version=?, payload=CAST(? AS JSON), updated_at=?
		WHERE tenant_id=? AND employee_id=? AND version=?`,
		after.Version, string(afterPayload), now.UTC(), store.tenantID, employeeID, progressVersion)
	if err != nil {
		return result, err
	}
	affected, _ := update.RowsAffected()
	if affected != 1 {
		return result, &fixture.PracticeError{Code: "version_conflict", Message: "Прогресс обучения уже изменён. Обновите страницу."}
	}
	beforePayload, _ := json.Marshal(before)
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-test", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "learning_test_attempt", EntityID: attempt.ID,
		Action: "learning_test_attempt_submitted", Actor: actor, Before: beforePayload, After: afterPayload,
		Metadata: map[string]any{
			"employeeId": employeeID, "testId": test.ID, "attemptNumber": attempt.AttemptNumber,
			"scorePercent": score, "result": status,
		}, OccurredAt: now,
	}); err != nil {
		return result, err
	}
	if err := completeEmployeeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return result, err
	}
	if err := tx.Commit(); err != nil {
		return result, err
	}
	return result, nil
}

func loadLearningTests(ctx context.Context, tx *sql.Tx, tenantID string) ([]fixture.LearningTest, error) {
	rows, err := tx.QueryContext(ctx, `SELECT payload::VARCHAR FROM learning_test_catalog WHERE tenant_id=? ORDER BY course_id,id`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]fixture.LearningTest, 0)
	for rows.Next() {
		var payload string
		var item fixture.LearningTest
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func progressLearningTestAttemptCount(progress fixture.EmployeeLearningProgress, test fixture.LearningTest) (int, error) {
	for _, course := range progress.Courses {
		if course.CourseID != test.CourseID {
			continue
		}
		for _, lesson := range course.Lessons {
			if lesson.Required && lesson.Status != "completed" {
				return 0, &fixture.PracticeError{Code: "conflict", Message: "Сначала завершите все обязательные уроки курса."}
			}
		}
		for _, item := range course.Tests {
			if item.ID == test.ID {
				return item.AttemptCount, nil
			}
		}
		return 0, nil
	}
	return 0, &fixture.PracticeError{Code: "forbidden", Message: "Тест не входит в назначенное обучение сотрудника."}
}

func validateLearningTestReasonForStore(reason string) error {
	length := utf8.RuneCountInString(strings.TrimSpace(reason))
	if length < 10 || length > 1000 {
		return &fixture.PracticeError{Code: "validation_error", Message: "Основание изменения должно содержать 10–1000 символов."}
	}
	return nil
}
