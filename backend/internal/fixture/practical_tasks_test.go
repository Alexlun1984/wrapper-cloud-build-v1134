package fixture

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

const practicalTaskFixture = `[
  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"check_failed"},
  {"id":"PT-2","employee":{"id":"EMP-1"},"attemptNumber":2,"status":"assigned"},
  {"id":"PT-3","employee":{"id":"EMP-2"},"attemptNumber":1,"status":"confirmed"}
]`

func TestPracticalTaskStoreGetAndNext(t *testing.T) {
	store, err := NewPracticalTaskStore([]byte(practicalTaskFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if _, ok := store.Get("PT-2"); !ok {
		t.Fatal("PT-2 must exist")
	}
	next, ok := store.NextForEmployee("EMP-1")
	if !ok || !containsJSONField(next, `"id":"PT-2"`) {
		t.Fatalf("unexpected next task: %s", next)
	}
	if _, ok := store.NextForEmployee("EMP-404"); ok {
		t.Fatal("unknown employee must not have a task")
	}
}

func TestPracticalTaskStoreRejectsInvalidData(t *testing.T) {
	for _, payload := range []string{
		`[]`,
		`[{"id":"PT-1"}]`,
		`[{"id":"PT-1","employee":{"id":"EMP-1"}},{"id":"PT-1","employee":{"id":"EMP-2"}}]`,
	} {
		if _, err := NewPracticalTaskStore([]byte(payload)); err == nil {
			t.Fatalf("payload must fail: %s", payload)
		}
	}
}

const reviewableTaskFixture = `[
  {
    "id":"PT-REVIEW-1",
    "rootTaskId":"PT-REVIEW-1",
    "employee":{"id":"EMP-1","displayName":"Сотрудник-01"},
    "attemptNumber":1,
    "status":"awaiting_review",
    "evidence":[{"id":"E-1","type":"image","label":"Фото"}],
    "criteria":[
      {"id":"safe","label":"Безопасность","required":true,"passed":false},
      {"id":"edges","label":"Кромки","required":true,"passed":false}
    ],
    "assignedReviewer":{"id":"MASTER-1","role":"master","displayName":"Мастер-01"},
    "assessments":[],"reviewHistory":[],"auditTrail":[],"currentReview":null,"version":1
  }
]`

func validReviewInput() PracticeReviewInput {
	return PracticeReviewInput{
		Decision: PracticeDecisionConfirmed,
		Criteria: []PracticeCriterionInput{{ID: "safe", Passed: true}, {ID: "edges", Passed: true}},
		Score:    91, ExpectedVersion: 1,
	}
}

func assignedMaster() ReviewActor {
	return ReviewActor{ID: "MASTER-1", Role: "master", DisplayName: "Мастер-01"}
}

func TestPracticalTaskStoreSubmitsAndRevisesReview(t *testing.T) {
	store, err := NewPracticalTaskStore([]byte(reviewableTaskFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	now := time.Date(2026, time.July, 22, 15, 0, 0, 0, time.UTC)
	result, err := store.SubmitReview("PT-REVIEW-1", validReviewInput(), assignedMaster(), now)
	if err != nil {
		t.Fatalf("submit review: %v", err)
	}
	if result.EffectiveDecision != PracticeDecisionConfirmed || result.EffectiveScore != 91 || result.Version != 2 {
		t.Fatalf("unexpected result: %+v", result)
	}

	revision := validReviewInput()
	revision.Score = 84
	revision.ExpectedVersion = 2
	revision.RevisionReason = "Повторно проверены все кромки."
	result, err = store.SubmitReview("PT-REVIEW-1", revision, assignedMaster(), now.Add(time.Minute))
	if err != nil {
		t.Fatalf("revise review: %v", err)
	}
	if result.EffectiveScore != 84 || result.Version != 3 {
		t.Fatalf("unexpected revision: %+v", result)
	}

	payload, ok := store.Get("PT-REVIEW-1")
	if !ok {
		t.Fatal("task must exist")
	}
	var task PracticalTask
	if err := json.Unmarshal(payload, &task); err != nil {
		t.Fatalf("decode task: %v", err)
	}
	if len(task.ReviewHistory) != 1 || task.CurrentReview == nil || task.CurrentReview.Score != 84 {
		t.Fatalf("unexpected persisted task: %+v", task)
	}
}

func TestPracticalTaskStoreRejectsInvalidActorAndVersion(t *testing.T) {
	store, err := NewPracticalTaskStore([]byte(reviewableTaskFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	input := validReviewInput()
	_, err = store.SubmitReview("PT-REVIEW-1", input, ReviewActor{ID: "HR-1", Role: "hr"}, time.Now())
	var domainError *PracticeError
	if !errors.As(err, &domainError) || domainError.Code != "forbidden" {
		t.Fatalf("error = %v, want forbidden", err)
	}
	input.ExpectedVersion = 7
	_, err = store.SubmitReview("PT-REVIEW-1", input, assignedMaster(), time.Now())
	if !errors.As(err, &domainError) || domainError.Code != "version_conflict" {
		t.Fatalf("error = %v, want version_conflict", err)
	}
}

func TestFailedReviewCreatesNextAttempt(t *testing.T) {
	store, err := NewPracticalTaskStore([]byte(reviewableTaskFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	input := validReviewInput()
	input.Decision = PracticeDecisionCheckFailed
	input.Criteria[1].Passed = false
	input.Score = 62
	input.Comment = "На правой кромке обнаружен залом."
	result, err := store.SubmitReview("PT-REVIEW-1", input, assignedMaster(), time.Date(2026, time.July, 22, 15, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("submit failed review: %v", err)
	}
	if result.NextAttempt == nil || result.NextAttempt.AttemptNumber != 2 || result.EffectiveDecision != PracticeDecisionCheckFailed {
		t.Fatalf("unexpected result: %+v", result)
	}
	if _, ok := store.Get(result.NextAttempt.ID); !ok {
		t.Fatal("next attempt must be persisted in memory")
	}
}

func TestPracticalTaskStoreCancelsConfirmation(t *testing.T) {
	store, err := NewPracticalTaskStore([]byte(reviewableTaskFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	now := time.Date(2026, time.July, 22, 15, 0, 0, 0, time.UTC)
	confirmed, err := store.SubmitReview("PT-REVIEW-1", validReviewInput(), assignedMaster(), now)
	if err != nil {
		t.Fatalf("confirm: %v", err)
	}
	result, err := store.CancelConfirmation("PT-REVIEW-1", ConfirmationCancellationInput{
		Reason: "Подтверждение было внесено ошибочно.", ExpectedVersion: confirmed.Version,
	}, assignedMaster(), now.Add(time.Minute))
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if !result.Cancelled || result.Version != 3 {
		t.Fatalf("unexpected cancellation: %+v", result)
	}
}

func TestAssignAndSubmitAttemptIsImmutable(t *testing.T) {
	store := NewEmptyPracticalTaskStore()
	now := time.Date(2026, time.July, 23, 12, 0, 0, 0, time.UTC)
	master := ReviewActor{ID: "MASTER-02", Role: "master", DisplayName: "Мастер-02"}
	assigned, err := store.AssignTask(TaskEmployee{ID: "EMP-02", DisplayName: "Сотрудник-02"}, PracticalTaskAssignmentInput{
		Title: "Оклейка элемента", KitCode: "K2.1", DueAt: now.Add(48 * time.Hour).Format(time.RFC3339),
		CriteriaVersion: "v1", ExpectedVersion: 2,
		Criteria: []PracticeCriterionDefinition{{ID: "quality", Label: "Качество", Required: true}},
	}, master, now)
	if err != nil {
		t.Fatalf("assign task: %v", err)
	}
	if assigned.EntityID == "" || assigned.Version != 1 {
		t.Fatalf("unexpected assignment result: %+v", assigned)
	}
	submitted, err := store.SubmitAttempt(assigned.EntityID, PracticeSubmissionInput{
		Comment: "Работа выполнена",
		Evidence: []PracticeEvidence{{
			ID: "EV-001", Type: "image", Label: "result.png", MimeType: "image/png",
			URL: "/api/v1/evidence/EV-001", SizeBytes: 128,
		}},
		ExpectedVersion: 1,
	}, ReviewActor{ID: "EMP-02", Role: "employee", DisplayName: "Сотрудник-02"}, now.Add(time.Hour))
	if err != nil {
		t.Fatalf("submit attempt: %v", err)
	}
	if submitted.Version != 2 {
		t.Fatalf("submission version = %d, want 2", submitted.Version)
	}
	raw, ok := store.Get(assigned.EntityID)
	if !ok {
		t.Fatal("submitted task not found")
	}
	var task PracticalTask
	if err := json.Unmarshal(raw, &task); err != nil {
		t.Fatalf("decode submitted task: %v", err)
	}
	if task.Status != "awaiting_review" || len(task.Evidence) != 1 || task.DraftComment != "Работа выполнена" {
		t.Fatalf("unexpected submitted task: %+v", task)
	}
	_, err = store.SubmitAttempt(assigned.EntityID, PracticeSubmissionInput{
		Comment: "Повторная отправка", Evidence: task.Evidence, ExpectedVersion: 2,
	}, ReviewActor{ID: "EMP-02", Role: "employee"}, now.Add(2*time.Hour))
	var domainError *PracticeError
	if !errors.As(err, &domainError) || domainError.Code != "version_conflict" {
		t.Fatalf("resubmission error = %v, want version_conflict", err)
	}
}

func containsJSONField(payload []byte, field string) bool {
	for index := 0; index+len(field) <= len(payload); index++ {
		if string(payload[index:index+len(field)]) == field {
			return true
		}
	}
	return false
}
