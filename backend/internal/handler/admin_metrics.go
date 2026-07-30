package handler

import (
	"net/http"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type adminMetricsResponse struct {
	Data fixture.AdminMetrics `json:"data"`
	Meta responseMeta         `json:"meta"`
}

// AdminMetricsHandler serves aggregated admin analytics.
type AdminMetricsHandler struct {
	Employees       EmployeeRepository
	Tasks           PracticalTaskRepository
	Users           UserRepository
	News            NewsRepository
	Students        StudentRepository
	Catalog         CatalogService
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *AdminMetricsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if !fixture.CanActAsAdmin(actor.Role) {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "forbidden", Message: "Аналитика доступна только администратору."})
		return
	}

	from, to, err := fixture.ParseAdminMetricsPeriod(r.URL.Query().Get("from"), r.URL.Query().Get("to"), currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}

	source := fixture.AdminMetricsSource{}
	if h.Users != nil {
		users, err := h.Users.ListUsers(fixture.UserListFilter{})
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		source.Users = users
	}
	if h.News != nil {
		news, err := h.News.ListNews(true)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		source.News = news
	}
	if h.Students != nil {
		students, err := h.Students.ListStudents(fixture.StudentFilter{})
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		source.Students = students
	}
	if h.Catalog != nil {
		materials, err := h.Catalog.ListLearningMaterials(fixture.LearningMaterialFilter{IncludeArchived: true})
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		source.Materials = materials
		tests, err := h.Catalog.ListLearningTests("")
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		source.Tests = tests
	}
	if h.Employees != nil {
		items, summary, err := h.Employees.ListEmployees(fixture.EmployeeFilter{Scope: "all"})
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		source.EmployeeSummary = summary
		if h.Catalog != nil {
			for _, employeeID := range fixture.DecodeEmployeeIDs(items) {
				attempts, err := h.Catalog.ListLearningTestAttempts(employeeID, "")
				if err != nil {
					continue
				}
				source.Attempts = append(source.Attempts, attempts...)
			}
		}
	}
	if h.Tasks != nil {
		_, practiceSummary, err := h.Tasks.ListPracticalTasks(fixture.PracticalTaskFilter{})
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		source.PracticeSummary = practiceSummary
		events, err := h.Tasks.ListAuditEvents(fixture.AuditEventFilter{
			From:       from.Format(time.RFC3339Nano),
			To:         to.Format(time.RFC3339Nano),
			ViewerRole: "admin",
			Limit:      5000,
		})
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		source.Audit = events
	}

	metrics := fixture.BuildAdminMetrics(source, from, to)
	writeJSON(w, http.StatusOK, adminMetricsResponse{Data: metrics, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}