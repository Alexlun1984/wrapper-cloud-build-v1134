package fixture

import (
	"testing"
	"time"
)

func TestLearningTestAdminUpdateAndEmployeePassFailAttempts(t *testing.T) {
	employees, err := NewEmployeeStore([]byte(`[{"id":"EMP-1","displayName":"Сотрудник-01"}]`))
	if err != nil {
		t.Fatalf("employees: %v", err)
	}
	progress := DefaultEmployeeLearningProgress("EMP-1")
	for courseIndex := range progress.Courses {
		if progress.Courses[courseIndex].CourseID != "COURSE-ORG" {
			continue
		}
		for lessonIndex := range progress.Courses[courseIndex].Lessons {
			progress.Courses[courseIndex].Lessons[lessonIndex].Status = "completed"
		}
		progress.Courses[courseIndex].Tests[0].AttemptCount = 0
		progress.Courses[courseIndex].Tests[0].Status = "not_started"
	}
	employees.learning["EMP-1"] = progress
	store := NewLearningTestStore(employees, nil)
	now := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)
	test, ok, _ := store.GetLearningTest("UQ-001")
	if !ok {
		t.Fatal("seed test not found")
	}
	result, err := store.UpdateLearningTest(test.ID, LearningTestUpdateInput{
		Title: test.Title, Description: test.Description, PassPercent: 50, MaximumAttempts: 2,
		Status: test.Status, Questions: test.Questions, Reason: "Согласованный порог теста", ExpectedVersion: test.Version,
	}, ReviewActor{ID: "ADMIN-1", Role: "admin"}, now)
	if err != nil || result.Version != 2 {
		t.Fatalf("update test: result=%+v err=%v", result, err)
	}
	test, _, _ = store.GetLearningTest("UQ-001")
	pass, err := store.SubmitLearningTestAttempt("EMP-1", LearningTestAttemptInput{
		TestID: test.ID, TestVersion: test.Version,
		Answers: []LearningTestAnswerInput{
			{QuestionID: "UQ-001-Q1", OptionID: "UQ-001-Q1-A"},
			{QuestionID: "UQ-001-Q2", OptionID: "UQ-001-Q2-B"},
		},
	}, ReviewActor{ID: "EMP-1", Role: "employee"}, now.Add(time.Minute))
	if err != nil || pass.Attempt.Status != LearningTestPassed || pass.Attempt.ScorePercent != 100 || pass.AttemptsRemaining != 1 {
		t.Fatalf("pass attempt: result=%+v err=%v", pass, err)
	}
	fail, err := store.SubmitLearningTestAttempt("EMP-1", LearningTestAttemptInput{
		TestID: test.ID, TestVersion: test.Version,
		Answers: []LearningTestAnswerInput{
			{QuestionID: "UQ-001-Q1", OptionID: "UQ-001-Q1-B"},
			{QuestionID: "UQ-001-Q2", OptionID: "UQ-001-Q2-A"},
		},
	}, ReviewActor{ID: "EMP-1", Role: "employee"}, now.Add(2*time.Minute))
	if err != nil || fail.Attempt.Status != LearningTestFailed || fail.Attempt.ScorePercent != 0 || fail.AttemptsRemaining != 0 {
		t.Fatalf("fail attempt: result=%+v err=%v", fail, err)
	}
	if _, err := store.SubmitLearningTestAttempt("EMP-1", LearningTestAttemptInput{
		TestID: test.ID, TestVersion: test.Version,
		Answers: []LearningTestAnswerInput{
			{QuestionID: "UQ-001-Q1", OptionID: "UQ-001-Q1-A"},
			{QuestionID: "UQ-001-Q2", OptionID: "UQ-001-Q2-B"},
		},
	}, ReviewActor{ID: "EMP-1", Role: "employee"}, now.Add(3*time.Minute)); practiceErrorCode(err) != "conflict" {
		t.Fatalf("attempt limit error=%v", err)
	}
}

func TestLearningTestRejectsWrongRolesAndRedactsKeys(t *testing.T) {
	store := NewLearningTestStore(nil, nil)
	test, _, _ := store.GetLearningTest("UQ-001")
	redacted := RedactLearningTest(test)
	for _, question := range redacted.Questions {
		if question.CorrectOptionID != "" {
			t.Fatalf("answer key leaked: %+v", question)
		}
	}
	_, err := store.UpdateLearningTest(test.ID, LearningTestUpdateInput{
		Title: test.Title, Description: test.Description, PassPercent: test.PassPercent,
		MaximumAttempts: test.MaximumAttempts, Status: test.Status, Questions: test.Questions,
		Reason: "Попытка изменения сотрудником", ExpectedVersion: test.Version,
	}, ReviewActor{ID: "EMP-1", Role: "employee"}, time.Now())
	if practiceErrorCode(err) != "forbidden" {
		t.Fatalf("wrong role error=%v", err)
	}
}
