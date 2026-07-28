package duckdbstore

import (
	"context"
	"encoding/json"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) AppendAuditEvent(event fixture.AuditEvent) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	ctx := context.Background()
	metadata := event.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	beforePayload, _ := json.Marshal(metadata["before"])
	afterPayload, _ := json.Marshal(metadata["after"])
	cleanMetadata := make(map[string]any, len(metadata))
	for key, value := range metadata {
		if key == "before" || key == "after" {
			continue
		}
		cleanMetadata[key] = value
	}
	occurredAt := event.OccurredAt
	if occurredAt == "" {
		occurredAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	parsed, err := time.Parse(time.RFC3339Nano, occurredAt)
	if err != nil {
		parsed = time.Now().UTC()
	}
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return
	}
	defer tx.Rollback()
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: event.EventID, OperationID: event.OperationID, TenantID: store.tenantID,
		EntityType: event.EntityType, EntityID: event.EntityID, Action: event.Action,
		Actor: fixture.ReviewActor{ID: event.Actor.ID, Role: event.Actor.Role, DisplayName: event.Actor.DisplayName},
		Before: beforePayload, After: afterPayload, Metadata: cleanMetadata, OccurredAt: parsed,
	}); err != nil {
		return
	}
	_ = tx.Commit()
}

func (store *Store) ListUsers(filter fixture.UserListFilter) ([]fixture.UserAccount, error) {
	return store.users.ListUsers(filter)
}

func (store *Store) GetUser(id string) (fixture.UserAccount, bool, error) {
	return store.users.GetUser(id)
}

func (store *Store) CreateUser(input fixture.UserCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.UserOperationResult, error) {
	return store.users.CreateUser(input, actor, now)
}

func (store *Store) UpdateUser(id string, input fixture.UserUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.UserOperationResult, error) {
	return store.users.UpdateUser(id, input, actor, now)
}

func (store *Store) ListNews(includeArchived bool) ([]fixture.NewsItem, error) {
	return store.news.ListNews(includeArchived)
}

func (store *Store) GetNews(id string) (fixture.NewsItem, bool, error) {
	return store.news.GetNews(id)
}

func (store *Store) CreateNews(input fixture.NewsCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.NewsOperationResult, error) {
	return store.news.CreateNews(input, actor, now)
}

func (store *Store) UpdateNews(id string, input fixture.NewsUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.NewsOperationResult, error) {
	return store.news.UpdateNews(id, input, actor, now)
}

func (store *Store) GetSettings() (fixture.TenantSettings, error) {
	return store.settings.GetSettings()
}

func (store *Store) UpdateSettings(input fixture.SettingsUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.SettingsOperationResult, error) {
	return store.settings.UpdateSettings(input, actor, now)
}

func (store *Store) ListStudents(filter fixture.StudentFilter) ([]fixture.StudentAccount, error) {
	return store.students.ListStudents(filter)
}

func (store *Store) GetStudent(id string) (fixture.StudentAccount, bool, error) {
	return store.students.GetStudent(id)
}

func (store *Store) ListStudentTasks(studentID string) ([]fixture.StudentTask, error) {
	return store.students.ListStudentTasks(studentID)
}

func (store *Store) GetStudentTask(id string) (fixture.StudentTask, bool, error) {
	return store.students.GetStudentTask(id)
}

func (store *Store) CreateStudent(input fixture.StudentCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.StudentOperationResult, error) {
	return store.students.CreateStudent(input, actor, now)
}

func (store *Store) UpdateStudent(id string, input fixture.StudentUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.StudentOperationResult, error) {
	return store.students.UpdateStudent(id, input, actor, now)
}

func (store *Store) CreateStudentTask(studentID string, input fixture.StudentTaskCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.StudentTaskOperationResult, error) {
	return store.students.CreateStudentTask(studentID, input, actor, now)
}

func (store *Store) SubmitStudentTask(id string, input fixture.StudentTaskSubmissionInput, actor fixture.ReviewActor, now time.Time) (fixture.StudentTaskOperationResult, error) {
	return store.students.SubmitStudentTask(id, input, actor, now)
}

func (store *Store) ReviewStudentTask(id string, input fixture.StudentTaskReviewInput, actor fixture.ReviewActor, now time.Time) (fixture.StudentTaskOperationResult, error) {
	return store.students.ReviewStudentTask(id, input, actor, now)
}
