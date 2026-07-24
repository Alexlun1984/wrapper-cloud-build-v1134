package fixture

import "testing"

func TestDefaultEmployeeLearningProgressKeepsTestsSeparateFromAdmission(t *testing.T) {
	progress := DefaultEmployeeLearningProgress("EMP-TEST-002")
	if progress.Summary.AssignedCourses != 3 || progress.Summary.TotalLessons != 9 {
		t.Fatalf("unexpected summary: %+v", progress.Summary)
	}
	if progress.Summary.TestsRecorded != 1 || progress.Summary.TestsAwaitingReview != 1 {
		t.Fatalf("unexpected test summary: %+v", progress.Summary)
	}
	if progress.Policy.PassThresholdsConfigured || progress.Policy.AutomaticWorkAdmission ||
		progress.Policy.AutomaticCoefficientChange || progress.Policy.AutomaticRiskCreation {
		t.Fatalf("unsafe learning policy: %+v", progress.Policy)
	}
	if len(progress.Courses) == 0 || len(progress.Courses[0].Lessons) == 0 || len(progress.Courses[0].Tests) != 1 {
		t.Fatalf("learning details are incomplete: %+v", progress.Courses)
	}
}

func TestEmployeeStoreReturnsLearningProgressOnlyForKnownEmployee(t *testing.T) {
	store, err := NewEmployeeStore([]byte(`[{"id":"EMP-1","displayName":"Сотрудник-01"}]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	progress, ok, err := store.EmployeeLearningProgress("EMP-1")
	if err != nil || !ok || progress.EmployeeID != "EMP-1" {
		t.Fatalf("unexpected progress: ok=%v err=%v data=%+v", ok, err, progress)
	}
	if _, ok, err := store.EmployeeLearningProgress("EMP-404"); err != nil || ok {
		t.Fatalf("unknown employee progress: ok=%v err=%v", ok, err)
	}
}
