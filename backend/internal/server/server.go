package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/config"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/handler"
	"github.com/wearminsk-collab/wrapper/backend/internal/localmedia"
	"github.com/wearminsk-collab/wrapper/backend/internal/rag"
	"github.com/wearminsk-collab/wrapper/backend/internal/ratelimit"
)

// New builds the HTTP server with current public routes.
func New(cfg config.Config, employees handler.EmployeeRepository, tasks handler.PracticalTaskRepository, workflow handler.PracticeWorkflow, employeeWorkflow handler.EmployeeWorkflow, catalog handler.CatalogService, teams handler.TeamService, practiceRequests handler.PracticeRequestService, users handler.UserService, news handler.NewsService, settings handler.SettingsService, students handler.StudentService, notifications handler.NotificationService, materialIndex *rag.Index, chat *rag.ChatService, chatHistoryOptions ...handler.ChatHistoryRepository) (*http.Server, error) {
	mediaStore, err := localmedia.New(cfg.UploadDirectory)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	authTrafficLimiter := ratelimit.New(time.Minute, 10)
	var baseAuthenticator auth.Authenticator
	var sessions *auth.SessionManager
	var credentials handler.CredentialRepository
	approverTokens := auth.NewMemoryTokenStore()
	switch cfg.AuthMode {
	case "local_accounts":
		var ok bool
		credentials, ok = users.(handler.CredentialRepository)
		if !ok {
			return nil, errors.New("AUTH_MODE=local_accounts requires a persistent credential repository")
		}
		sessions, err = auth.NewSessionManager(cfg.AuthSigningSecret, cfg.TenantID, cfg.AuthSessionTTL)
		if err != nil {
			return nil, err
		}
		baseAuthenticator = auth.MultiAuthenticator{
			userStatusAuthenticator{next: sessions, users: users},
			approverTokens,
		}
	default:
		baseAuthenticator = auth.MultiAuthenticator{
			auth.NewStaticTokenAuthenticator(cfg.DevMasterToken, auth.Actor{
				ID: cfg.DevMasterID, Role: "master", DisplayName: cfg.DevMasterName,
			}),
			auth.NewStaticTokenAuthenticator(cfg.DevHRToken, auth.Actor{
				ID: cfg.DevHRID, Role: "hr", DisplayName: cfg.DevHRName,
			}),
			auth.NewStaticTokenAuthenticator(cfg.DevEmployeeToken, auth.Actor{
				ID: cfg.DevEmployeeID, Role: "employee", DisplayName: cfg.DevEmployeeName,
			}),
			auth.NewStaticTokenAuthenticator(cfg.DevAdminToken, auth.Actor{
				ID: cfg.DevAdminID, Role: "admin", DisplayName: cfg.DevAdminName,
			}),
			auth.NewStaticTokenAuthenticator(cfg.DevStudentToken, auth.Actor{
				ID: cfg.DevStudentID, Role: "student", DisplayName: cfg.DevStudentName,
			}),
			auth.NewStaticTokenAuthenticator(cfg.DevCuratorToken, auth.Actor{
				ID: cfg.DevCuratorID, Role: "curator", DisplayName: cfg.DevCuratorName,
			}),
			approverTokens,
		}
	}
	authenticator := employeeStatusAuthenticator{next: baseAuthenticator, employees: employees}
	if catalog == nil {
		if employeeFixtures, ok := employees.(*fixture.EmployeeStore); ok {
			if taskFixtures, ok := tasks.(*fixture.PracticalTaskStore); ok {
				catalog = fixture.NewCatalogStore(employeeFixtures, taskFixtures)
			}
		}
	}
	if teams == nil {
		if employeeFixtures, ok := employees.(*fixture.EmployeeStore); ok {
			if taskFixtures, ok := tasks.(*fixture.PracticalTaskStore); ok {
				teams = fixture.NewTeamStore(employeeFixtures, taskFixtures)
			}
		}
	}
	mux.Handle("/health", withCORS(cfg.AllowedOrigin, &handler.HealthHandler{
		Version: cfg.Version,
		Env:     cfg.Env,
	}))
	if sessions != nil {
		secureCookie := strings.EqualFold(cfg.Env, "production")
		mux.Handle("/api/v1/auth/login", withCORS(cfg.AllowedOrigin, &handler.LoginHandler{
			Credentials: credentials, Sessions: sessions, SecureCookie: secureCookie,
			Limiter: authTrafficLimiter, ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/auth/session", withCORS(cfg.AllowedOrigin, &handler.SessionHandler{
			Users: users, Authenticator: authenticator, SecureCookie: secureCookie,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
	}
	mux.Handle("/api/v1/employees", withCORS(cfg.AllowedOrigin, &handler.EmployeesHandler{
		Store:           employees,
		Workflow:        employeeWorkflow,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/employees/{id}", withCORS(cfg.AllowedOrigin, &handler.EmployeeHandler{
		Store:           employees,
		Workflow:        employeeWorkflow,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/employees/{id}/current-stage", withCORS(cfg.AllowedOrigin, &handler.CurrentStageHandler{
		Employees:       employees,
		Tasks:           tasks,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/employees/{id}/assessment-history", withCORS(cfg.AllowedOrigin, &handler.AssessmentHistoryHandler{
		Store:           employees,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	if learningProgress, ok := employees.(handler.LearningProgressRepository); ok {
		mux.Handle("/api/v1/employees/{id}/learning-progress", withCORS(cfg.AllowedOrigin, &handler.EmployeeLearningProgressHandler{
			Store:           learningProgress,
			Authenticator:   authenticator,
			ContractVersion: cfg.ContractVersion,
			Source:          cfg.StorageMode,
		}))
	}
	if learningWorkflow, ok := employees.(handler.LearningProgressWorkflow); ok {
		mux.Handle("/api/v1/employees/{id}/learning-completions", withCORS(cfg.AllowedOrigin, &handler.LearningCompletionHandler{
			Workflow: learningWorkflow, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
	}
	mux.Handle("/api/v1/employees/{id}/attestations", withCORS(cfg.AllowedOrigin, &handler.AttestationHandler{
		Workflow:        employeeWorkflow,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/employees/{id}/development-plan-assignments", withCORS(cfg.AllowedOrigin, &handler.DevelopmentPlanAssignmentHandler{
		Workflow:        employeeWorkflow,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/employees/{id}/mentor-assignment", withCORS(cfg.AllowedOrigin, &handler.MentorAssignmentHandler{
		Workflow:        employeeWorkflow,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/employees/{id}/curator-assignment", withCORS(cfg.AllowedOrigin, &handler.CuratorAssignmentHandler{
		Workflow:        employeeWorkflow,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/employees/{id}/coefficient-changes", withCORS(cfg.AllowedOrigin, &handler.CoefficientChangeHandler{
		Workflow:        employeeWorkflow,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/employees/{id}/practical-task-assignments", withCORS(cfg.AllowedOrigin, &handler.PracticalTaskAssignmentHandler{
		Workflow:        workflow,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/practical-tasks/{id}", withCORS(cfg.AllowedOrigin, &handler.PracticalTaskHandler{
		Store:           tasks,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/practical-tasks", withCORS(cfg.AllowedOrigin, &handler.PracticalTasksHandler{
		Store:           tasks,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/practical-tasks/{id}/reviews", withCORS(cfg.AllowedOrigin, &handler.PracticeReviewHandler{
		Workflow:        workflow,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/practical-tasks/{id}/submissions", withCORS(cfg.AllowedOrigin, &handler.PracticeSubmissionHandler{
		Workflow:        workflow,
		Authenticator:   authenticator,
		Media:           mediaStore,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/practical-tasks/{id}/confirmation-cancellations", withCORS(cfg.AllowedOrigin, &handler.PracticeCancellationHandler{
		Workflow:        workflow,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/evidence/{id}", withCORS(cfg.AllowedOrigin, &handler.EvidenceHandler{Media: mediaStore}))
	mux.Handle("/api/v1/audit-events", withCORS(cfg.AllowedOrigin, &handler.AuditHandler{
		Store:           tasks,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	mux.Handle("/api/v1/audit-events/export", withCORS(cfg.AllowedOrigin, &handler.AuditExportHandler{
		Store:           tasks,
		Authenticator:   authenticator,
		ContractVersion: cfg.ContractVersion,
		Source:          cfg.StorageMode,
	}))
	if users != nil {
		mux.Handle("/api/v1/users", withCORS(cfg.AllowedOrigin, &handler.UsersHandler{
			Store: users, Workflow: users, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/users/{id}", withCORS(cfg.AllowedOrigin, &handler.UserHandler{
			Store: users, Workflow: users, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
	}
	if news != nil {
		mux.Handle("/api/v1/news", withCORS(cfg.AllowedOrigin, &handler.NewsHandler{
			Store: news, Workflow: news, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/news/{id}", withCORS(cfg.AllowedOrigin, &handler.NewsItemHandler{
			Store: news, Workflow: news, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
	}
	if notifications != nil {
		mux.Handle("/api/v1/notifications", withCORS(cfg.AllowedOrigin, &handler.NotificationsHandler{
			Store: notifications, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/employees/{id}/notifications", withCORS(cfg.AllowedOrigin, &handler.EmployeeNotificationHandler{
			Employees: employees, Store: notifications, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
	}
	if settings != nil {
		mux.Handle("/api/v1/settings", withCORS(cfg.AllowedOrigin, &handler.SettingsHandler{
			Store: settings, Workflow: settings, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/feature-flags", withCORS(cfg.AllowedOrigin, &handler.FeatureFlagsHandler{
			Store: settings, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/org-references", withCORS(cfg.AllowedOrigin, &handler.OrgReferencesHandler{
			Store: settings, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
	}
	mux.Handle("/api/v1/admin/metrics", withCORS(cfg.AllowedOrigin, &handler.AdminMetricsHandler{
		Employees: employees, Tasks: tasks, Users: users, News: news, Students: students, Catalog: catalog,
		Authenticator: authenticator, ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
	}))
	if catalog != nil {
		mux.Handle("/api/v1/stages", withCORS(cfg.AllowedOrigin, &handler.StagesHandler{
			Store: catalog, Workflow: catalog, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/stages/{id}", withCORS(cfg.AllowedOrigin, &handler.StageHandler{
			Store: catalog, Workflow: catalog, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/skills", withCORS(cfg.AllowedOrigin, &handler.SkillsHandler{
			Store: catalog, Workflow: catalog, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/skills/{id}", withCORS(cfg.AllowedOrigin, &handler.SkillHandler{
			Store: catalog, Workflow: catalog, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/skill-kits", withCORS(cfg.AllowedOrigin, &handler.SkillKitsHandler{
			Store: catalog, ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/skill-kits/{id}", withCORS(cfg.AllowedOrigin, &handler.SkillKitHandler{
			Store: catalog, ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/coefficients", withCORS(cfg.AllowedOrigin, &handler.CoefficientsHandler{
			Store: catalog, ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/coefficients/{id}", withCORS(cfg.AllowedOrigin, &handler.CoefficientHandler{
			Store: catalog, Workflow: catalog, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/learning-materials", withCORS(cfg.AllowedOrigin, &handler.LearningMaterialsHandler{
			Store: catalog, Workflow: catalog, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/learning-materials/{id}", withCORS(cfg.AllowedOrigin, &handler.LearningMaterialHandler{
			Store: catalog, Workflow: catalog, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/learning-materials/{id}/publish", withCORS(cfg.AllowedOrigin, &handler.LearningMaterialPublishHandler{
			Workflow: catalog, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/learning-materials/{id}/media", withCORS(cfg.AllowedOrigin, &handler.LearningMaterialMediaHandler{
			Store: catalog, Workflow: catalog, Media: mediaStore, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/learning-courses", withCORS(cfg.AllowedOrigin, &handler.LearningCoursesHandler{Store: catalog, ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode}))
		mux.Handle("/api/v1/learning-courses/{id}", withCORS(cfg.AllowedOrigin, &handler.LearningCourseHandler{Store: catalog, Workflow: catalog, Authenticator: authenticator, ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode}))
		mux.Handle("/api/v1/learning-courses/{id}/publish", withCORS(cfg.AllowedOrigin, &handler.LearningCoursePublishHandler{
			Workflow: catalog, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/learning-lessons", withCORS(cfg.AllowedOrigin, &handler.LearningLessonsHandler{Store: catalog, ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode}))
		mux.Handle("/api/v1/learning-lessons/{id}", withCORS(cfg.AllowedOrigin, &handler.LearningLessonHandler{Store: catalog, Workflow: catalog, Authenticator: authenticator, ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode}))
		mux.Handle("/api/v1/learning-tests", withCORS(cfg.AllowedOrigin, &handler.LearningTestsHandler{
			Store: catalog, Workflow: catalog, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/learning-tests/{id}", withCORS(cfg.AllowedOrigin, &handler.LearningTestHandler{
			Store: catalog, Workflow: catalog, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/employees/{id}/learning-test-attempts", withCORS(cfg.AllowedOrigin, &handler.LearningTestAttemptsHandler{
			Store: catalog, Workflow: catalog, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
	}
	if teams != nil {
		mux.Handle("/api/v1/teams", withCORS(cfg.AllowedOrigin, &handler.TeamsHandler{
			Store: teams, Workflow: teams, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/teams/{id}", withCORS(cfg.AllowedOrigin, &handler.TeamHandler{
			Store: teams, Workflow: teams, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
	}
	if materialIndex != nil {
		mux.Handle("/api/v1/ai/materials/search", withCORS(cfg.AllowedOrigin, &handler.AIMaterialSearchHandler{
			Index: materialIndex, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
	}
	var chatHistory handler.ChatHistoryRepository
	if len(chatHistoryOptions) > 0 {
		chatHistory = chatHistoryOptions[0]
	}
	if chat != nil && chatHistory != nil {
		mux.Handle("/api/v1/ai/chat", withCORS(cfg.AllowedOrigin, &handler.AIChatHandler{
			Chat: chat, History: chatHistory, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
	}
	mux.Handle("/api/v1/admin/ai-mentor/status", withCORS(cfg.AllowedOrigin, &handler.AIStatusHandler{
		Index: materialIndex, Chat: chat, Authenticator: authenticator,
		ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
	}))
	if students != nil {
		var registrationAudit fixture.AuditRecorder
		if recorder, ok := tasks.(fixture.AuditRecorder); ok {
			registrationAudit = recorder
		}
		registrations := fixture.NewRegistrationStore(students, registrationAudit)
		mux.Handle("/api/v1/auth/register", withCORS(cfg.AllowedOrigin, &handler.RegistrationsHandler{
			Service: registrations, Authenticator: authenticator,
			InviteCode: cfg.RegistrationInviteCode, Env: cfg.Env, Limiter: authTrafficLimiter,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode, PublicCreate: true,
		}))
		mux.Handle("/api/v1/auth/tester-login", withCORS(cfg.AllowedOrigin, &handler.TesterLoginHandler{
			Registrations: registrations, Limiter: authTrafficLimiter,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/auth/google", withCORS(cfg.AllowedOrigin, &handler.GoogleAuthHandler{
			Registrations: registrations, ApproverEmails: cfg.RegistrationApproverEmails,
			Tokens: approverTokens, ClientID: cfg.GoogleOAuthClientID, Env: cfg.Env,
			Limiter: authTrafficLimiter, ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/registrations", withCORS(cfg.AllowedOrigin, &handler.RegistrationsHandler{
			Service: registrations, Authenticator: authenticator,
			ApproverEmails: cfg.RegistrationApproverEmails,
			InviteCode: cfg.RegistrationInviteCode, Env: cfg.Env,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/registrations/{id}/{action}", withCORS(cfg.AllowedOrigin, &handler.RegistrationDecisionHandler{
			Service: registrations, Authenticator: authenticator,
			ApproverEmails: cfg.RegistrationApproverEmails,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/students", withCORS(cfg.AllowedOrigin, &handler.StudentsHandler{
			Store: students, Workflow: students, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/students/{id}", withCORS(cfg.AllowedOrigin, &handler.StudentHandler{
			Store: students, Workflow: students, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/students/{id}/practicum-tasks", withCORS(cfg.AllowedOrigin, &handler.StudentTasksHandler{
			Store: students, Workflow: students, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/practicum-tasks/{id}/submissions", withCORS(cfg.AllowedOrigin, &handler.StudentTaskSubmissionHandler{
			Workflow: students, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/practicum-tasks/{id}/reviews", withCORS(cfg.AllowedOrigin, &handler.StudentTaskReviewHandler{
			Workflow: students, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
	}
	if practiceRequests != nil {
		mux.Handle("/api/v1/practice-requests", withCORS(cfg.AllowedOrigin, &handler.PracticeRequestsHandler{
			Store: practiceRequests, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/practice-requests/{id}", withCORS(cfg.AllowedOrigin, &handler.PracticeRequestHandler{
			Store: practiceRequests, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/employees/{id}/practice-requests", withCORS(cfg.AllowedOrigin, &handler.PracticeRequestCreateHandler{
			Workflow: practiceRequests, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/practice-requests/{id}/fulfillments", withCORS(cfg.AllowedOrigin, &handler.PracticeRequestFulfillHandler{
			Workflow: practiceRequests, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
		mux.Handle("/api/v1/practice-requests/{id}/declines", withCORS(cfg.AllowedOrigin, &handler.PracticeRequestDeclineHandler{
			Workflow: practiceRequests, Authenticator: authenticator,
			ContractVersion: cfg.ContractVersion, Source: cfg.StorageMode,
		}))
	}

	return &http.Server{
		Addr:              ":" + strconv.Itoa(cfg.Port),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}, nil
}

type employeeStatusAuthenticator struct {
	next      auth.Authenticator
	employees handler.EmployeeRepository
}

type userStatusAuthenticator struct {
	next  auth.Authenticator
	users handler.UserRepository
}

func (a userStatusAuthenticator) Authenticate(token string) (auth.Actor, bool) {
	actor, ok := a.next.Authenticate(token)
	if !ok || a.users == nil {
		return auth.Actor{}, false
	}
	account, exists, err := a.users.GetUser(actor.ID)
	if err != nil || !exists || account.Status != fixture.UserStatusActive || account.Role != actor.Role {
		return auth.Actor{}, false
	}
	actor.DisplayName = account.DisplayName
	return actor, true
}

func (a employeeStatusAuthenticator) Authenticate(token string) (auth.Actor, bool) {
	actor, ok := a.next.Authenticate(token)
	if !ok || actor.Role != "employee" || a.employees == nil {
		return actor, ok
	}
	raw, exists, err := a.employees.GetEmployee(actor.ID)
	if err != nil || (exists && fixture.EmployeeAccessBlocked(raw)) {
		return auth.Actor{}, false
	}
	return actor, true
}

func withCORS(allowedOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" && origin != allowedOrigin {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID, Range")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Range, Accept-Ranges")
		w.Header().Set("Vary", "Origin")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ListenAndServe starts the server and normalizes the shutdown result.
func ListenAndServe(srv *http.Server) error {
	err := srv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
