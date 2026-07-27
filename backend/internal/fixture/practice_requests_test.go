package fixture

import (
	"strings"
	"testing"
	"time"
)

func newTestPracticeRequestWorkflow(t *testing.T) (*PracticeRequestWorkflow, *EmployeeStore) {
	t.Helper()
	employees, err := NewEmployeeStore([]byte(`[
      {"id":"EMP-1","displayName":"Сотрудник-01","access":{"blocked":false},"reviewHistory":[]}
    ]`))
	if err != nil {
		t.Fatalf("employees: %v", err)
	}
	tasks := NewEmptyPracticalTaskStore()
	practice := NewPracticeWorkflow(tasks, employees)
	requests := NewEmptyPracticeRequestStore()
	return NewPracticeRequestWorkflow(requests, practice), employees
}

var fixedNow = time.Date(2026, time.July, 27, 12, 0, 0, 0, time.UTC)

func masterActor() ReviewActor { return ReviewActor{ID: "MASTER-1", Role: "master", DisplayName: "Мастер-01"} }
func hrActor() ReviewActor     { return ReviewActor{ID: "HR-1", Role: "hr", DisplayName: "HR-01"} }

func TestCreatePracticeRequestRequiresMaster(t *testing.T) {
	workflow, _ := newTestPracticeRequestWorkflow(t)
	_, err := workflow.CreatePracticeRequest("EMP-1", PracticeRequestInput{
		KitCode: "K3.1", Title: "Оклейка капота", Reason: "Нет подходящего автомобиля",
	}, hrActor(), fixedNow)
	domainErr, ok := err.(*PracticeError)
	if !ok || domainErr.Code != "forbidden" {
		t.Fatalf("expected forbidden error, got %v", err)
	}
}

func TestCreatePracticeRequestValidatesFields(t *testing.T) {
	workflow, _ := newTestPracticeRequestWorkflow(t)
	_, err := workflow.CreatePracticeRequest("EMP-1", PracticeRequestInput{Title: "Оклейка капота"}, masterActor(), fixedNow)
	domainErr, ok := err.(*PracticeError)
	if !ok || domainErr.Code != "validation_error" {
		t.Fatalf("expected validation_error, got %v", err)
	}
}

func TestCreatePracticeRequestUnknownEmployee(t *testing.T) {
	workflow, _ := newTestPracticeRequestWorkflow(t)
	_, err := workflow.CreatePracticeRequest("EMP-MISSING", PracticeRequestInput{
		KitCode: "K3.1", Title: "Оклейка капота", Reason: "Нет подходящего автомобиля",
	}, masterActor(), fixedNow)
	domainErr, ok := err.(*PracticeError)
	if !ok || domainErr.Code != "not_found" {
		t.Fatalf("expected not_found, got %v", err)
	}
}

func TestCreateListAndFulfillPracticeRequest(t *testing.T) {
	workflow, _ := newTestPracticeRequestWorkflow(t)
	created, err := workflow.CreatePracticeRequest("EMP-1", PracticeRequestInput{
		KitCode: "K3.1", Title: "Оклейка капота", Reason: "Нет подходящего автомобиля",
	}, masterActor(), fixedNow)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Status != "completed" || created.Version != 1 {
		t.Fatalf("unexpected create result: %+v", created)
	}

	items, summary, err := workflow.ListPracticeRequests(PracticeRequestFilter{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 1 || summary.Open != 1 || summary.Total != 1 {
		t.Fatalf("unexpected list state: items=%d summary=%+v", len(items), summary)
	}
	if !strings.Contains(string(items[0]), `"status":"open"`) {
		t.Fatalf("expected open request payload, got %s", items[0])
	}

	dueAt := fixedNow.Add(48 * time.Hour).UTC().Format(time.RFC3339)
	result, err := workflow.FulfillPracticeRequest(created.EntityID, PracticalTaskAssignmentInput{
		Title: "Оклейка капота", KitCode: "K3.1", DueAt: dueAt, CriteriaVersion: "K3.1-v1",
		Criteria: []PracticeCriterionDefinition{{ID: "surface", Label: "Поверхность подготовлена", Required: true}},
		ExpectedVersion: 1,
	}, masterActor(), fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("fulfill: %v", err)
	}
	if result.EmployeeID != "EMP-1" {
		t.Fatalf("unexpected fulfill result: %+v", result)
	}

	payload, ok := workflow.Requests.Get(created.EntityID)
	if !ok {
		t.Fatalf("request not found after fulfillment")
	}
	if !strings.Contains(string(payload), `"status":"fulfilled"`) || !strings.Contains(string(payload), result.EntityID) {
		t.Fatalf("request was not marked fulfilled: %s", payload)
	}

	if _, err := workflow.FulfillPracticeRequest(created.EntityID, PracticalTaskAssignmentInput{}, masterActor(), fixedNow); err == nil {
		t.Fatalf("expected error when fulfilling an already-resolved request")
	}
}

func TestDeclinePracticeRequest(t *testing.T) {
	workflow, _ := newTestPracticeRequestWorkflow(t)
	created, err := workflow.CreatePracticeRequest("EMP-1", PracticeRequestInput{
		KitCode: "K3.1", Title: "Оклейка капота", Reason: "Нет подходящего автомобиля",
	}, masterActor(), fixedNow)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if _, err := workflow.DeclinePracticeRequest(created.EntityID, PracticeRequestDeclineInput{}, hrActor(), fixedNow); err == nil {
		t.Fatalf("expected validation_error for empty reason")
	}

	result, err := workflow.DeclinePracticeRequest(created.EntityID, PracticeRequestDeclineInput{
		Reason: "Автомобиль уже нашли другим способом",
	}, hrActor(), fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("decline: %v", err)
	}
	if result.Version != 2 {
		t.Fatalf("unexpected decline result: %+v", result)
	}
	payload, ok := workflow.Requests.Get(created.EntityID)
	if !ok || !strings.Contains(string(payload), `"status":"declined"`) {
		t.Fatalf("request was not marked declined: %s", payload)
	}
}
