package fixture

import (
	"testing"
	"time"
)

func TestLearningCatalogSeedAndHRUpdates(t *testing.T) {
	materials := NewLearningMaterialStore()
	store := NewLearningCatalogStore(materials, nil)
	courses, err := store.ListLearningCourses()
	if err != nil || len(courses) != 14 {
		t.Fatalf("courses=%d err=%v", len(courses), err)
	}
	lessons, err := store.ListLearningLessons("")
	if err != nil || len(lessons) != 281 {
		t.Fatalf("lessons=%d err=%v", len(lessons), err)
	}
	now := time.Date(2026, 7, 24, 15, 0, 0, 0, time.UTC)
	result, err := store.UpdateLearningLesson(lessons[0].ID, LearningLessonUpdateInput{
		Title: lessons[0].Title, Position: 2, MaterialID: "WRAP-SAFE-02", Required: true,
		Reason: "Меняем порядок учебного курса", ExpectedVersion: lessons[0].Version,
	}, ReviewActor{ID: "HR-01", Role: "hr"}, now)
	if err != nil || result.Version != 2 {
		t.Fatalf("update lesson: result=%+v err=%v", result, err)
	}
}

func TestCompleteLearningLessonIsSelfOnlyAndVersioned(t *testing.T) {
	progress := DefaultEmployeeLearningProgress("EMP-TEST-002")
	lesson := progress.Courses[0].Lessons[0]
	lesson.Status = "not_started"
	progress.Courses[0].Lessons[0] = lesson
	recalculateLearningCourse(&progress.Courses[0])
	recalculateLearningSummary(&progress)
	input := LearningCompletionInput{LessonID: lesson.ID, ExpectedVersion: progress.Version}
	result, err := CompleteLearningLesson(progress, input, ReviewActor{ID: "EMP-TEST-002", Role: "employee"}, time.Now())
	if err != nil || result.Progress.Courses[0].Lessons[0].Status != "completed" || result.Version != progress.Version+1 {
		t.Fatalf("completion=%+v err=%v", result, err)
	}
	_, err = CompleteLearningLesson(progress, input, ReviewActor{ID: "HR-01", Role: "hr"}, time.Now())
	if practiceErrorCode(err) != "forbidden" {
		t.Fatalf("HR completion error=%v", err)
	}
}
