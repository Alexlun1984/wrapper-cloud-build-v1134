package duckdbstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) ListLearningCourses() ([]fixture.LearningCourse, error) {
	rows, err := store.db.QueryContext(context.Background(), `SELECT payload::VARCHAR FROM learning_course_catalog WHERE tenant_id = ? ORDER BY position, id`, store.tenantID)
	if err != nil {
		return nil, fmt.Errorf("list learning courses: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.LearningCourse, 0)
	for rows.Next() {
		var payload string
		var item fixture.LearningCourse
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

func (store *Store) ListLearningLessons(courseID string) ([]fixture.LearningLesson, error) {
	rows, err := store.db.QueryContext(context.Background(), `SELECT payload::VARCHAR FROM learning_lesson_catalog WHERE tenant_id = ? AND (? = '' OR course_id = ?) ORDER BY course_id, position, id`, store.tenantID, courseID, courseID)
	if err != nil {
		return nil, fmt.Errorf("list learning lessons: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.LearningLesson, 0)
	for rows.Next() {
		var payload string
		var item fixture.LearningLesson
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

func (store *Store) GetLearningCourse(id string) (fixture.LearningCourse, bool, error) {
	var payload string
	err := store.db.QueryRowContext(context.Background(), `SELECT payload::VARCHAR FROM learning_course_catalog WHERE tenant_id = ? AND id = ?`, store.tenantID, id).Scan(&payload)
	if err == sql.ErrNoRows {
		return fixture.LearningCourse{}, false, nil
	}
	if err != nil {
		return fixture.LearningCourse{}, false, err
	}
	var item fixture.LearningCourse
	if err := json.Unmarshal([]byte(payload), &item); err != nil {
		return fixture.LearningCourse{}, false, err
	}
	return item, true, nil
}

func (store *Store) GetLearningLesson(id string) (fixture.LearningLesson, bool, error) {
	var payload string
	err := store.db.QueryRowContext(context.Background(), `SELECT payload::VARCHAR FROM learning_lesson_catalog WHERE tenant_id = ? AND id = ?`, store.tenantID, id).Scan(&payload)
	if err == sql.ErrNoRows {
		return fixture.LearningLesson{}, false, nil
	}
	if err != nil {
		return fixture.LearningLesson{}, false, err
	}
	var item fixture.LearningLesson
	if err := json.Unmarshal([]byte(payload), &item); err != nil {
		return fixture.LearningLesson{}, false, err
	}
	return item, true, nil
}

func (store *Store) UpdateLearningCourse(id string, input fixture.LearningCourseUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningCatalogOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.LearningCatalogOperationResult{}, err
	}
	defer tx.Rollback()
	courses, lessons, err := loadLearningCatalog(ctx, tx, store.tenantID)
	if err != nil {
		return fixture.LearningCatalogOperationResult{}, err
	}
	view := fixture.NewLearningCatalogStoreWithItems(courses, lessons, nil, nil)
	before, ok, _ := view.GetLearningCourse(id)
	if !ok {
		return fixture.LearningCatalogOperationResult{}, &fixture.PracticeError{Code: "not_found", Message: "Курс не найден."}
	}
	result, err := view.UpdateLearningCourse(id, input, actor, now)
	if err != nil {
		return result, err
	}
	after, _, _ := view.GetLearningCourse(id)
	payload, _ := json.Marshal(after)
	beforePayload, _ := json.Marshal(before)
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "learning_course_update", "learning_course", id, actor, now); err != nil {
		return result, err
	}
	update, err := tx.ExecContext(ctx, `UPDATE learning_course_catalog SET position=?, version=?, payload=CAST(? AS JSON), updated_at=? WHERE tenant_id=? AND id=? AND version=?`, after.Position, after.Version, string(payload), now.UTC(), store.tenantID, id, before.Version)
	if err != nil {
		return result, err
	}
	affected, _ := update.RowsAffected()
	if affected != 1 {
		return result, &fixture.PracticeError{Code: "version_conflict", Message: "Курс уже изменён. Обновите данные."}
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{EventID: result.OperationID + "-course", OperationID: result.OperationID, TenantID: store.tenantID, EntityType: "learning_course", EntityID: id, Action: "learning_course_updated", Actor: actor, Before: beforePayload, After: payload, Metadata: map[string]any{"reason": strings.TrimSpace(input.Reason)}, OccurredAt: now}); err != nil {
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

func (store *Store) UpdateLearningLesson(id string, input fixture.LearningLessonUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningCatalogOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.LearningCatalogOperationResult{}, err
	}
	defer tx.Rollback()
	courses, lessons, err := loadLearningCatalog(ctx, tx, store.tenantID)
	if err != nil {
		return fixture.LearningCatalogOperationResult{}, err
	}
	materials, err := loadLearningMaterialsForWrite(ctx, tx, store.tenantID)
	if err != nil {
		return fixture.LearningCatalogOperationResult{}, err
	}
	view := fixture.NewLearningCatalogStoreWithItems(courses, lessons, fixture.NewLearningMaterialStoreWithItems(materials), nil)
	before, ok, _ := view.GetLearningLesson(id)
	if !ok {
		return fixture.LearningCatalogOperationResult{}, &fixture.PracticeError{Code: "not_found", Message: "Урок не найден."}
	}
	result, err := view.UpdateLearningLesson(id, input, actor, now)
	if err != nil {
		return result, err
	}
	after, _, _ := view.GetLearningLesson(id)
	payload, _ := json.Marshal(after)
	beforePayload, _ := json.Marshal(before)
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "learning_lesson_update", "learning_lesson", id, actor, now); err != nil {
		return result, err
	}
	update, err := tx.ExecContext(ctx, `UPDATE learning_lesson_catalog SET material_id=?, position=?, version=?, payload=CAST(? AS JSON), updated_at=? WHERE tenant_id=? AND id=? AND version=?`, after.MaterialID, after.Position, after.Version, string(payload), now.UTC(), store.tenantID, id, before.Version)
	if err != nil {
		return result, err
	}
	affected, _ := update.RowsAffected()
	if affected != 1 {
		return result, &fixture.PracticeError{Code: "version_conflict", Message: "Урок уже изменён. Обновите данные."}
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{EventID: result.OperationID + "-lesson", OperationID: result.OperationID, TenantID: store.tenantID, EntityType: "learning_lesson", EntityID: id, Action: "learning_lesson_updated", Actor: actor, Before: beforePayload, After: payload, Metadata: map[string]any{"reason": strings.TrimSpace(input.Reason)}, OccurredAt: now}); err != nil {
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

func (store *Store) PublishLearningCourse(id string, input fixture.LearningCoursePublishInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningCatalogOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.LearningCatalogOperationResult{}, err
	}
	defer tx.Rollback()
	courses, lessons, err := loadLearningCatalog(ctx, tx, store.tenantID)
	if err != nil {
		return fixture.LearningCatalogOperationResult{}, err
	}
	view := fixture.NewLearningCatalogStoreWithItems(courses, lessons, nil, nil)
	before, ok, _ := view.GetLearningCourse(id)
	if !ok {
		return fixture.LearningCatalogOperationResult{}, &fixture.PracticeError{Code: "not_found", Message: "Курс не найден."}
	}
	result, err := view.PublishLearningCourse(id, input, actor, now)
	if err != nil {
		return result, err
	}
	after, _, _ := view.GetLearningCourse(id)
	payload, _ := json.Marshal(after)
	beforePayload, _ := json.Marshal(before)
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "learning_course_publish", "learning_course", id, actor, now); err != nil {
		return result, err
	}
	update, err := tx.ExecContext(ctx, `UPDATE learning_course_catalog SET position=?, version=?, payload=CAST(? AS JSON), updated_at=? WHERE tenant_id=? AND id=? AND version=?`, after.Position, after.Version, string(payload), now.UTC(), store.tenantID, id, before.Version)
	if err != nil {
		return result, err
	}
	affected, _ := update.RowsAffected()
	if affected != 1 {
		return result, &fixture.PracticeError{Code: "version_conflict", Message: "Курс уже изменён. Обновите данные."}
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{EventID: result.OperationID + "-course", OperationID: result.OperationID, TenantID: store.tenantID, EntityType: "learning_course", EntityID: id, Action: "learning_course_published", Actor: actor, Before: beforePayload, After: payload, Metadata: map[string]any{"reason": strings.TrimSpace(input.Reason)}, OccurredAt: now}); err != nil {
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

func loadLearningCatalog(ctx context.Context, tx *sql.Tx, tenantID string) ([]fixture.LearningCourse, []fixture.LearningLesson, error) {
	rows, err := tx.QueryContext(ctx, `SELECT payload::VARCHAR FROM learning_course_catalog WHERE tenant_id=? ORDER BY position,id`, tenantID)
	if err != nil {
		return nil, nil, err
	}
	courses := []fixture.LearningCourse{}
	for rows.Next() {
		var payload string
		var item fixture.LearningCourse
		if err := rows.Scan(&payload); err != nil {
			rows.Close()
			return nil, nil, err
		}
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			rows.Close()
			return nil, nil, err
		}
		courses = append(courses, item)
	}
	rows.Close()
	rows, err = tx.QueryContext(ctx, `SELECT payload::VARCHAR FROM learning_lesson_catalog WHERE tenant_id=? ORDER BY course_id,position,id`, tenantID)
	if err != nil {
		return nil, nil, err
	}
	lessons := []fixture.LearningLesson{}
	for rows.Next() {
		var payload string
		var item fixture.LearningLesson
		if err := rows.Scan(&payload); err != nil {
			rows.Close()
			return nil, nil, err
		}
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			rows.Close()
			return nil, nil, err
		}
		lessons = append(lessons, item)
	}
	rows.Close()
	return courses, lessons, nil
}
