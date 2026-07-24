package fixture

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

const practicalTaskFixture = `[
  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"closed"},
  {"id":"PT-2","employee":{"id":"EMP-1"},"attemptNumber":2,"status":"assigned"},
  {"id":"PT-3","employee":{"id":"EMP-2"},"attemptNumber":1,"status":"closed"}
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

func TestPracticalTaskStoreListsJournalByEmployeeReviewerAndStatus(t *testing.T) {
	store, err := NewPracticalTaskStore([]byte(`[
	  {"id":"PT-1","employee":{"id":"EMP-1","displayName":"Сотрудник-01"},"title":"Капот","attemptNumber":1,"status":"closed","assignedAt":"2026-07-20","assignedReviewer":{"id":"MASTER-1"}},
	  {"id":"PT-2","employee":{"id":"EMP-1","displayName":"Сотрудник-01"},"title":"Крыло","attemptNumber":2,"status":"awaiting_review","assignedAt":"2026-07-22","assignedReviewer":{"id":"MASTER-1"}},
	  {"id":"PT-3","employee":{"id":"EMP-2","displayName":"Сотрудник-02"},"title":"Дверь","attemptNumber":1,"status":"assigned","assignedAt":"2026-07-21","assignedReviewer":{"id":"MASTER-2"}}
	]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	items, summary, err := store.ListPracticalTasks(PracticalTaskFilter{
		EmployeeID: "EMP-1", ReviewerID: "MASTER-1", Status: "awaiting_review",
	})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 1 || !containsJSONField(items[0], `"id":"PT-2"`) {
		t.Fatalf("unexpected items: %s", items)
	}
	if summary.Total != 2 || summary.AwaitingReview != 1 || summary.Closed != 1 || summary.Open != 0 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if _, _, err := store.ListPracticalTasks(PracticalTaskFilter{Status: "unknown"}); !errors.Is(err, ErrInvalidPracticeStatus) {
		t.Fatalf("invalid status error = %v", err)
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
		Decision: PracticeDecisionAccepted,
		Criteria: []PracticeCriterionInput{{ID: "safe", Passed: true}, {ID: "edges", Passed: true}},
		Score:    9, ExpectedVersion: 1,
	}
}

func assignedMaster() ReviewActor {
	return ReviewActor{ID: "MASTER-1", Role: "master", DisplayName: "Мастер-01"}
}

func TestPracticalTaskStoreSubmitsImmutableFinalReview(t *testing.T) {
	store, err := NewPracticalTaskStore([]byte(reviewableTaskFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	now := time.Date(2026, time.July, 22, 15, 0, 0, 0, time.UTC)
	result, err := store.SubmitReview("PT-REVIEW-1", validReviewInput(), assignedMaster(), now)
	if err != nil {
		t.Fatalf("submit review: %v", err)
	}
	if result.EffectiveDecision != PracticeDecisionAccepted || result.EffectiveScore != 9 || result.Version != 2 {
		t.Fatalf("unexpected result: %+v", result)
	}

	revision := validReviewInput()
	revision.Score = 8
	revision.ExpectedVersion = 2
	_, err = store.SubmitReview("PT-REVIEW-1", revision, assignedMaster(), now.Add(time.Minute))
	var domainError *PracticeError
	if !errors.As(err, &domainError) || domainError.Code != "version_conflict" {
		t.Fatalf("revision error = %v, want version_conflict", err)
	}

	payload, ok := store.Get("PT-REVIEW-1")
	if !ok {
		t.Fatal("task must exist")
	}
	var task PracticalTask
	if err := json.Unmarshal(payload, &task); err != nil {
		t.Fatalf("decode task: %v", err)
	}
	if task.Status != "closed" || len(task.Assessments) != 1 || len(task.ReviewHistory) != 0 || task.CurrentReview == nil ||
		task.CurrentReview.Score != 9 || task.CurrentReview.Version != 2 || task.CurrentReview.ReviewerRole != "master" ||
		task.CurrentReview.UpdatedAt != now.Format(time.RFC3339Nano) {
		t.Fatalf("unexpected persisted task: %+v", task)
	}
	if event := task.AuditTrail[len(task.AuditTrail)-1]; event["type"] != "review_created" || event["version"] != float64(2) {
		t.Fatalf("unexpected audit event: %+v", event)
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

func TestPracticalTaskStoreUsesAssignmentInsteadOfHardCodedReviewerRole(t *testing.T) {
	store, err := NewPracticalTaskStore([]byte(reviewableTaskFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	mentor := ReviewActor{ID: "MENTOR-1", Role: "mentor", DisplayName: "Наставник-01"}
	store.tasks[0].AssignedReviewer = mentor
	result, err := store.SubmitReview("PT-REVIEW-1", validReviewInput(), mentor, time.Now().UTC())
	if err != nil {
		t.Fatalf("assigned mentor review: %v", err)
	}
	if result.EffectiveDecision != PracticeDecisionAccepted {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestReviewDecisionValidationAndNoAutomaticRetry(t *testing.T) {
	store, err := NewPracticalTaskStore([]byte(reviewableTaskFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	input := validReviewInput()
	input.Criteria[1].Passed = false
	input.Score = 7
	_, err = store.SubmitReview("PT-REVIEW-1", input, assignedMaster(), time.Now())
	var domainError *PracticeError
	if !errors.As(err, &domainError) || domainError.Code != "validation_error" {
		t.Fatalf("accepted with failed criterion error = %v, want validation_error", err)
	}
	input.Decision = PracticeDecisionAcceptedWithComments
	input.Comment = ""
	_, err = store.SubmitReview("PT-REVIEW-1", input, assignedMaster(), time.Now())
	if !errors.As(err, &domainError) || domainError.Code != "validation_error" {
		t.Fatalf("empty comment error = %v, want validation_error", err)
	}
	input.Comment = "На правой кромке обнаружен залом."
	result, err := store.SubmitReview("PT-REVIEW-1", input, assignedMaster(), time.Date(2026, time.July, 22, 15, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("submit review with comments: %v", err)
	}
	if result.EffectiveDecision != PracticeDecisionAcceptedWithComments {
		t.Fatalf("unexpected result: %+v", result)
	}
	if _, ok := store.Get("PT-REVIEW-1-A2"); ok {
		t.Fatal("review must not create a next attempt")
	}
}

func TestPracticalTaskStoreRejectsFinalReviewCancellation(t *testing.T) {
	store, err := NewPracticalTaskStore([]byte(reviewableTaskFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	now := time.Date(2026, time.July, 22, 15, 0, 0, 0, time.UTC)
	accepted, err := store.SubmitReview("PT-REVIEW-1", validReviewInput(), assignedMaster(), now)
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	_, err = store.CancelConfirmation("PT-REVIEW-1", ConfirmationCancellationInput{
		Reason: "Результат был внесён ошибочно.", ExpectedVersion: accepted.Version,
	}, assignedMaster(), now.Add(time.Minute))
	var domainError *PracticeError
	if !errors.As(err, &domainError) || domainError.Code != "forbidden" {
		t.Fatalf("cancellation error = %v, want forbidden", err)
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
