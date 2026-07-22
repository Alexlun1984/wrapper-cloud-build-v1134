package fixture

import (
	"errors"
	"testing"
)

const employeeFixture = `[
  {"id":"EMP-1","displayName":"Сотрудник-01","branchId":"MSQ-01","stage":{"title":"Онбординг","status":"in_progress"},"risk":{"isInRiskZone":false},"coefficient":{"eligibleAfterAttestation":false},"nextStep":{"scenario":"Новый сотрудник"}},
  {"id":"EMP-2","displayName":"Сотрудник-02","branchId":"MSQ-02","stage":{"title":"Адаптация","status":"overdue"},"risk":{"isInRiskZone":true},"coefficient":{"eligibleAfterAttestation":false},"nextStep":{"scenario":"Просрочил этап"}},
  {"id":"EMP-3","displayName":"Готовый сотрудник","branchId":"MSQ-02","stage":{"title":"Аттестация","status":"completed"},"risk":{"isInRiskZone":false},"coefficient":{"eligibleAfterAttestation":true},"nextStep":{"scenario":"Готов к коэффициенту"}}
]`

func TestEmployeeStoreFilters(t *testing.T) {
	store, err := NewEmployeeStore([]byte(employeeFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}

	tests := []struct {
		name   string
		filter EmployeeFilter
		want   int
	}{
		{name: "all", filter: EmployeeFilter{}, want: 3},
		{name: "risk", filter: EmployeeFilter{Scope: "risk"}, want: 1},
		{name: "ready", filter: EmployeeFilter{Scope: "ready"}, want: 1},
		{name: "query by branch", filter: EmployeeFilter{Query: "msq-02"}, want: 2},
		{name: "query by name", filter: EmployeeFilter{Query: "готовый"}, want: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			items, listErr := store.List(test.filter)
			if listErr != nil {
				t.Fatalf("list: %v", listErr)
			}
			if len(items) != test.want {
				t.Fatalf("len = %d, want %d", len(items), test.want)
			}
		})
	}
}

func TestEmployeeStoreSummary(t *testing.T) {
	store, err := NewEmployeeStore([]byte(employeeFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	summary := store.Summary()
	if summary.Total != 3 || summary.Risk != 1 || summary.Overdue != 1 || summary.ReadyAfterAttestation != 1 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
}

func TestEmployeeStoreGetAndAssessmentHistory(t *testing.T) {
	store, err := NewEmployeeStore([]byte(`[
	  {"id":"EMP-1","displayName":"Сотрудник-01","reviewHistory":[{"id":"REVIEW-1"}]}
	]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if _, ok := store.Get("EMP-1"); !ok {
		t.Fatal("employee must exist")
	}
	history, ok := store.AssessmentHistory("EMP-1")
	if !ok || !containsJSONField(history, `"id":"REVIEW-1"`) {
		t.Fatalf("unexpected history: %s", history)
	}
	if _, ok := store.Get("EMP-404"); ok {
		t.Fatal("unknown employee must not exist")
	}
}

func TestEmployeeStoreRejectsInvalidData(t *testing.T) {
	if _, err := NewEmployeeStore([]byte(`[]`)); err == nil {
		t.Fatal("empty fixture must fail")
	}
	if _, err := NewEmployeeStore([]byte(`[{"id":"EMP-1"}]`)); err == nil {
		t.Fatal("missing displayName must fail")
	}
}

func TestEmployeeStoreRejectsUnknownScope(t *testing.T) {
	store, err := NewEmployeeStore([]byte(employeeFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	_, err = store.List(EmployeeFilter{Scope: "unknown"})
	if !errors.Is(err, ErrInvalidScope) {
		t.Fatalf("error = %v, want ErrInvalidScope", err)
	}
}
