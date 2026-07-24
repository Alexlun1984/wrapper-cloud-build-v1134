package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

const (
	testHRToken       = "test-hr-token"
	testEmployeeToken = "test-employee-token"
)

func newPracticalTasksHandler(t *testing.T) *PracticalTasksHandler {
	t.Helper()
	store, err := fixture.NewPracticalTaskStore([]byte(`[
	  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"closed","assignedReviewer":{"id":"MASTER-1"}},
	  {"id":"PT-2","employee":{"id":"EMP-1"},"attemptNumber":2,"status":"awaiting_review","assignedReviewer":{"id":"MASTER-1"}},
	  {"id":"PT-3","employee":{"id":"EMP-2"},"attemptNumber":1,"status":"assigned","assignedReviewer":{"id":"MASTER-2"}}
	]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	return &PracticalTasksHandler{
		Store: store,
		Authenticator: auth.NewStaticTokenAuthenticator(testHRToken, auth.Actor{
			ID: "HR-1", Role: "hr", DisplayName: "HR-01",
		}),
		ContractVersion: "contract-test", Source: "fixture",
		Now: func() time.Time { return time.Date(2026, 7, 23, 9, 0, 0, 0, time.UTC) },
	}
}

func TestPracticalTasksHandlerReturnsFilteredJournal(t *testing.T) {
	h := newPracticalTasksHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/practical-tasks?employeeId=EMP-1&status=awaiting_review", nil)
	req.Header.Set("Authorization", "Bearer "+testHRToken)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body struct {
		Data struct {
			Items   []map[string]any             `json:"items"`
			Total   int                          `json:"total"`
			Summary fixture.PracticalTaskSummary `json:"summary"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Data.Total != 1 || body.Data.Items[0]["id"] != "PT-2" || body.Data.Summary.Total != 2 {
		t.Fatalf("unexpected body: %+v", body.Data)
	}
}

func TestPracticalTasksHandlerRejectsUnknownStatus(t *testing.T) {
	h := newPracticalTasksHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/practical-tasks?status=unknown", nil)
	req.Header.Set("Authorization", "Bearer "+testHRToken)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestPracticalTasksHandlerForcesActorScope(t *testing.T) {
	h := newPracticalTasksHandler(t)
	h.Authenticator = auth.MultiAuthenticator{
		auth.NewStaticTokenAuthenticator(testEmployeeToken, auth.Actor{
			ID: "EMP-1", Role: "employee", DisplayName: "Сотрудник-01",
		}),
		auth.NewStaticTokenAuthenticator(testMasterToken, auth.Actor{
			ID: "MASTER-1", Role: "master", DisplayName: "Мастер-01",
		}),
	}
	tests := []struct {
		name    string
		token   string
		url     string
		wantIDs []string
	}{
		{
			name:    "employee cannot request another employee",
			token:   testEmployeeToken,
			url:     "/api/v1/practical-tasks?employeeId=EMP-2",
			wantIDs: []string{"PT-2", "PT-1"},
		},
		{
			name:    "master cannot request another reviewer",
			token:   testMasterToken,
			url:     "/api/v1/practical-tasks?reviewerId=MASTER-2",
			wantIDs: []string{"PT-2", "PT-1"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, test.url, nil)
			req.Header.Set("Authorization", "Bearer "+test.token)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			var body struct {
				Data struct {
					Items []struct {
						ID string `json:"id"`
					} `json:"items"`
				} `json:"data"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if len(body.Data.Items) != len(test.wantIDs) {
				t.Fatalf("item count = %d, want %d", len(body.Data.Items), len(test.wantIDs))
			}
			for index, wantID := range test.wantIDs {
				if body.Data.Items[index].ID != wantID {
					t.Fatalf("item[%d] = %q, want %q", index, body.Data.Items[index].ID, wantID)
				}
			}
		})
	}
}
