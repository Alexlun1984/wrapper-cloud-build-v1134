package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func TestLearningTestHandlersSeparateAdminKeysAndEmployeeAttempt(t *testing.T) {
	employees, err := fixture.NewEmployeeStore([]byte(`[{"id":"EMP-1","displayName":"Сотрудник-01"}]`))
	if err != nil {
		t.Fatalf("employees: %v", err)
	}
	employeeActor := fixture.ReviewActor{ID: "EMP-1", Role: "employee", DisplayName: "Сотрудник-01"}
	now := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)
	for index := 1; index <= 3; index++ {
		_, err := employees.CompleteLearningLesson("EMP-1", fixture.LearningCompletionInput{
			LessonID: "COURSE-ORG-LESSON-0" + string(rune('0'+index)), ExpectedVersion: index,
		}, employeeActor, now.Add(time.Duration(index)*time.Minute))
		if err != nil {
			t.Fatalf("complete lesson %d: %v", index, err)
		}
	}
	audit, err := fixture.NewPracticalTaskStore([]byte(`[{"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"assigned"}]`))
	if err != nil {
		t.Fatalf("audit: %v", err)
	}
	catalog := fixture.NewCatalogStore(employees, audit)
	authenticator := auth.MultiAuthenticator{
		auth.NewStaticTokenAuthenticator("employee-token", auth.Actor{ID: "EMP-1", Role: "employee", DisplayName: "Сотрудник-01"}),
		auth.NewStaticTokenAuthenticator("admin-token", auth.Actor{ID: "ADMIN-1", Role: "admin", DisplayName: "Администратор-01"}),
	}
	listHandler := &LearningTestsHandler{
		Store: catalog, Workflow: catalog, Authenticator: authenticator, ContractVersion: "v16", Source: "fixture",
	}
	employeeRequest := httptest.NewRequest(http.MethodGet, "/api/v1/learning-tests?courseId=COURSE-ORG", nil)
	employeeRequest.Header.Set("Authorization", "Bearer employee-token")
	employeeRecorder := httptest.NewRecorder()
	listHandler.ServeHTTP(employeeRecorder, employeeRequest)
	if employeeRecorder.Code != http.StatusOK {
		t.Fatalf("employee list status=%d body=%s", employeeRecorder.Code, employeeRecorder.Body.String())
	}
	var employeeResponse struct {
		Data struct {
			Items []fixture.LearningTest `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(employeeRecorder.Body.Bytes(), &employeeResponse); err != nil {
		t.Fatalf("decode employee tests: %v", err)
	}
	if len(employeeResponse.Data.Items) != 1 || employeeResponse.Data.Items[0].Questions[0].CorrectOptionID != "" {
		t.Fatalf("employee answer key leak: %+v", employeeResponse.Data.Items)
	}

	adminRequest := httptest.NewRequest(http.MethodGet, "/api/v1/learning-tests?courseId=COURSE-ORG", nil)
	adminRequest.Header.Set("Authorization", "Bearer admin-token")
	adminRecorder := httptest.NewRecorder()
	listHandler.ServeHTTP(adminRecorder, adminRequest)
	if adminRecorder.Code != http.StatusOK {
		t.Fatalf("admin list status=%d body=%s", adminRecorder.Code, adminRecorder.Body.String())
	}
	var adminResponse struct {
		Data struct {
			Items []fixture.LearningTest `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(adminRecorder.Body.Bytes(), &adminResponse); err != nil {
		t.Fatalf("decode admin tests: %v", err)
	}
	test := adminResponse.Data.Items[0]
	if test.Questions[0].CorrectOptionID == "" {
		t.Fatal("admin must receive answer keys")
	}

	body, _ := json.Marshal(fixture.LearningTestAttemptInput{
		TestID: test.ID, TestVersion: test.Version,
		Answers: []fixture.LearningTestAnswerInput{
			{QuestionID: test.Questions[0].ID, OptionID: test.Questions[0].CorrectOptionID},
			{QuestionID: test.Questions[1].ID, OptionID: test.Questions[1].CorrectOptionID},
		},
	})
	attemptHandler := &LearningTestAttemptsHandler{
		Store: catalog, Workflow: catalog, Authenticator: authenticator, ContractVersion: "v16", Source: "fixture",
	}
	attemptRequest := httptest.NewRequest(http.MethodPost, "/api/v1/employees/EMP-1/learning-test-attempts", bytes.NewReader(body))
	attemptRequest.SetPathValue("id", "EMP-1")
	attemptRequest.Header.Set("Authorization", "Bearer employee-token")
	attemptRecorder := httptest.NewRecorder()
	attemptHandler.ServeHTTP(attemptRecorder, attemptRequest)
	if attemptRecorder.Code != http.StatusCreated {
		t.Fatalf("attempt status=%d body=%s", attemptRecorder.Code, attemptRecorder.Body.String())
	}
	var attemptResponse struct {
		Data fixture.LearningTestAttemptResult `json:"data"`
	}
	if err := json.Unmarshal(attemptRecorder.Body.Bytes(), &attemptResponse); err != nil {
		t.Fatalf("decode attempt: %v", err)
	}
	if attemptResponse.Data.Attempt.Status != fixture.LearningTestPassed || attemptResponse.Data.Attempt.ScorePercent != 100 {
		t.Fatalf("unexpected attempt: %+v", attemptResponse.Data)
	}
}
