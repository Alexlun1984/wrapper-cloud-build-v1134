package fixture

import (
	"testing"
	"time"
)

func TestCoefficientStoreSeedsFixedScaleAndAuditsLabelUpdate(t *testing.T) {
	audit, err := NewPracticalTaskStore([]byte(`[
	  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"closed","version":1}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	store := NewCoefficientStore(audit)
	items, err := store.ListCoefficientLevels()
	if err != nil {
		t.Fatal(err)
	}
	wantValues := []float64{0, 1, 1.05, 1.1, 1.15, 1.2}
	if len(items) != len(wantValues) {
		t.Fatalf("seed count=%d", len(items))
	}
	for index, want := range wantValues {
		if items[index].Value != want || items[index].Position != index+1 {
			t.Fatalf("seed[%d]=%+v", index, items[index])
		}
	}

	now := time.Date(2026, 7, 24, 18, 0, 0, 0, time.UTC)
	result, err := store.UpdateCoefficientLabel("COEFF-105", CoefficientLabelUpdateInput{
		Label: "Специалист", Reason: "Название согласовано заказчиком", ExpectedVersion: 1,
	}, ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}, now)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if result.Version != 2 {
		t.Fatalf("result=%+v", result)
	}
	updated, ok, err := store.GetCoefficientLevel("COEFF-105")
	if err != nil || !ok {
		t.Fatalf("get updated: ok=%v err=%v", ok, err)
	}
	if updated.Label != "Специалист" || updated.Value != 1.05 || updated.Position != 3 {
		t.Fatalf("immutable fields changed: %+v", updated)
	}
	events, err := audit.ListAuditEvents(AuditEventFilter{
		EntityType: "coefficient_level", Action: "coefficient_label_updated",
	})
	if err != nil || len(events) != 1 {
		t.Fatalf("audit events=%d err=%v", len(events), err)
	}
}

func TestCoefficientStoreRequiresHRReasonAndCurrentVersion(t *testing.T) {
	store := NewCoefficientStore(nil)
	input := CoefficientLabelUpdateInput{
		Label: "Специалист", Reason: "Название согласовано заказчиком", ExpectedVersion: 1,
	}
	_, err := store.UpdateCoefficientLabel("COEFF-105", input, ReviewActor{ID: "MASTER-01", Role: "master"}, time.Now())
	if practiceErrorCode(err) != "forbidden" {
		t.Fatalf("role error=%v", err)
	}
	input.Reason = "коротко"
	_, err = store.UpdateCoefficientLabel("COEFF-105", input, ReviewActor{ID: "HR-01", Role: "hr"}, time.Now())
	if practiceErrorCode(err) != "validation_error" {
		t.Fatalf("reason error=%v", err)
	}
	input.Reason = "Название согласовано заказчиком"
	input.ExpectedVersion = 9
	_, err = store.UpdateCoefficientLabel("COEFF-105", input, ReviewActor{ID: "HR-01", Role: "hr"}, time.Now())
	if practiceErrorCode(err) != "version_conflict" {
		t.Fatalf("version error=%v", err)
	}
}
