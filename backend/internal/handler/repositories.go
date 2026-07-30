package handler

import (
	"encoding/json"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

// EmployeeRepository is the read model required by the employee screens.
type EmployeeRepository interface {
	ListEmployees(fixture.EmployeeFilter) ([]json.RawMessage, fixture.EmployeeSummary, error)
	GetEmployee(id string) (json.RawMessage, bool, error)
	EmployeeAssessmentHistory(id string) (json.RawMessage, bool, error)
}

// LearningProgressRepository is the read model used by the HR learning block.
type LearningProgressRepository interface {
	EmployeeLearningProgress(id string) (fixture.EmployeeLearningProgress, bool, error)
}

type LearningProgressWorkflow interface {
	CompleteLearningLesson(employeeID string, input fixture.LearningCompletionInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningCompletionResult, error)
}

type LearningProgressService interface {
	LearningProgressRepository
	LearningProgressWorkflow
}

// PracticalTaskRepository is the read model required by the stage and practice screens.
type PracticalTaskRepository interface {
	ListPracticalTasks(fixture.PracticalTaskFilter) ([]json.RawMessage, fixture.PracticalTaskSummary, error)
	ListAuditEvents(fixture.AuditEventFilter) ([]fixture.AuditEvent, error)
	GetPracticalTask(id string) (json.RawMessage, bool, error)
	NextPracticalTaskForEmployee(employeeID string) (json.RawMessage, bool, error)
}

// PracticeWorkflow owns the complete write transaction for a practice operation.
type PracticeWorkflow interface {
	AssignTask(employeeID string, input fixture.PracticalTaskAssignmentInput, actor fixture.ReviewActor, now time.Time) (fixture.PracticeOperationResult, error)
	SubmitAttempt(id string, input fixture.PracticeSubmissionInput, actor fixture.ReviewActor, now time.Time) (fixture.PracticeOperationResult, error)
	SubmitReview(id string, input fixture.PracticeReviewInput, actor fixture.ReviewActor, now time.Time) (fixture.PracticeOperationResult, error)
	CancelConfirmation(id string, input fixture.ConfirmationCancellationInput, actor fixture.ReviewActor, now time.Time) (fixture.PracticeOperationResult, error)
}

// EmployeeWorkflow owns employee-level writes such as attestation and coefficient changes.
type EmployeeWorkflow interface {
	CreateEmployee(input fixture.CreateEmployeeInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error)
	UpdateEmployeeProfile(id string, input fixture.EmployeeProfileUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error)
	ArchiveEmployee(id string, input fixture.EmployeeArchiveInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error)
	AssignDevelopmentPlan(id string, input fixture.AssignDevelopmentPlanInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error)
	RecordAttestation(id string, input fixture.AttestationInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error)
	ChangeCoefficient(id string, input fixture.CoefficientChangeInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error)
	// SetMentorStatus toggles the "Наставник" (mentor) attribute on an already-hired
	// employee's own card. HR/admin assign it directly on the employee — a mentor is
	// the same employee, not a separate account.
	SetMentorStatus(id string, input fixture.MentorAssignmentInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error)
	SetCuratorStatus(id string, input fixture.CuratorAssignmentInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error)
}

type NotificationRepository interface {
	ListNotifications(employeeID string) ([]fixture.Notification, error)
}

type NotificationWorkflow interface {
	CreateNotification(employeeID string, input fixture.NotificationCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.Notification, error)
}

type NotificationService interface {
	NotificationRepository
	NotificationWorkflow
}

type StageRepository interface {
	ListStages(includeArchived bool) ([]fixture.DevelopmentStage, error)
	GetStage(id string) (fixture.DevelopmentStage, bool, error)
}

type StageWorkflow interface {
	CreateStage(input fixture.StageCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.StageOperationResult, error)
	UpdateStage(id string, input fixture.StageUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.StageOperationResult, error)
	ArchiveStage(id string, input fixture.StageArchiveInput, actor fixture.ReviewActor, now time.Time) (fixture.StageOperationResult, error)
}

type StageService interface {
	StageRepository
	StageWorkflow
}

type SkillRepository interface {
	ListSkills(includeArchived bool) ([]fixture.Skill, error)
	GetSkill(id string) (fixture.Skill, bool, error)
}

type SkillWorkflow interface {
	CreateSkill(input fixture.SkillCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.SkillOperationResult, error)
	UpdateSkill(id string, input fixture.SkillUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.SkillOperationResult, error)
	ArchiveSkill(id string, input fixture.SkillArchiveInput, actor fixture.ReviewActor, now time.Time) (fixture.SkillOperationResult, error)
}

type SkillKitRepository interface {
	ListSkillKits() ([]fixture.SkillKit, error)
	GetSkillKit(id string) (fixture.SkillKit, bool, error)
}

type SkillService interface {
	SkillRepository
	SkillWorkflow
	SkillKitRepository
}

type CoefficientRepository interface {
	ListCoefficientLevels() ([]fixture.CoefficientLevel, error)
	GetCoefficientLevel(id string) (fixture.CoefficientLevel, bool, error)
}

type CoefficientWorkflow interface {
	UpdateCoefficientLabel(id string, input fixture.CoefficientLabelUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.CoefficientOperationResult, error)
}

type CoefficientService interface {
	CoefficientRepository
	CoefficientWorkflow
}

type LearningMaterialRepository interface {
	ListLearningMaterials(filter fixture.LearningMaterialFilter) ([]fixture.LearningMaterial, error)
	GetLearningMaterial(id string) (fixture.LearningMaterial, bool, error)
}

type LearningMaterialWorkflow interface {
	CreateLearningMaterial(input fixture.LearningMaterialCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error)
	UpdateLearningMaterial(id string, input fixture.LearningMaterialUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error)
	ArchiveLearningMaterial(id string, input fixture.LearningMaterialArchiveInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error)
	PublishLearningMaterial(id string, input fixture.LearningMaterialPublishInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error)
	SetLearningMaterialMedia(id string, input fixture.LearningMaterialMediaInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error)
	ClearLearningMaterialMedia(id string, input fixture.LearningMaterialArchiveInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error)
}

type LearningMaterialService interface {
	LearningMaterialRepository
	LearningMaterialWorkflow
}

type LearningCatalogRepository interface {
	ListLearningCourses() ([]fixture.LearningCourse, error)
	ListLearningLessons(courseID string) ([]fixture.LearningLesson, error)
	GetLearningCourse(id string) (fixture.LearningCourse, bool, error)
	GetLearningLesson(id string) (fixture.LearningLesson, bool, error)
}

type LearningCatalogWorkflow interface {
	UpdateLearningCourse(id string, input fixture.LearningCourseUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningCatalogOperationResult, error)
	UpdateLearningLesson(id string, input fixture.LearningLessonUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningCatalogOperationResult, error)
	PublishLearningCourse(id string, input fixture.LearningCoursePublishInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningCatalogOperationResult, error)
}

type LearningCatalogService interface {
	LearningCatalogRepository
	LearningCatalogWorkflow
}

type LearningTestRepository interface {
	ListLearningTests(courseID string) ([]fixture.LearningTest, error)
	GetLearningTest(id string) (fixture.LearningTest, bool, error)
	ListLearningTestAttempts(employeeID, testID string) ([]fixture.LearningTestAttempt, error)
}

type LearningTestWorkflow interface {
	CreateLearningTest(input fixture.LearningTestCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningTestOperationResult, error)
	UpdateLearningTest(id string, input fixture.LearningTestUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningTestOperationResult, error)
	SubmitLearningTestAttempt(employeeID string, input fixture.LearningTestAttemptInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningTestAttemptResult, error)
}

type LearningTestService interface {
	LearningTestRepository
	LearningTestWorkflow
}

type CatalogService interface {
	StageService
	SkillService
	CoefficientService
	LearningMaterialService
	LearningCatalogService
	LearningTestService
}

type TeamRepository interface {
	ListTeams(includeArchived bool) ([]fixture.Team, error)
	GetTeam(id string) (fixture.Team, bool, error)
}

type TeamWorkflow interface {
	CreateTeam(input fixture.TeamCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.TeamOperationResult, error)
	UpdateTeam(id string, input fixture.TeamUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.TeamOperationResult, error)
	ArchiveTeam(id string, input fixture.TeamArchiveInput, actor fixture.ReviewActor, now time.Time) (fixture.TeamOperationResult, error)
}

type TeamService interface {
	TeamRepository
	TeamWorkflow
}

// PracticeRequestRepository is the read model for the practice-request board.
type PracticeRequestRepository interface {
	ListPracticeRequests(fixture.PracticeRequestFilter) ([]json.RawMessage, fixture.PracticeRequestSummary, error)
	GetPracticeRequest(id string) (json.RawMessage, bool, error)
}

// PracticeRequestWorkflow owns the create/fulfill/decline lifecycle of a practice request.
type PracticeRequestWorkflow interface {
	CreatePracticeRequest(employeeID string, input fixture.PracticeRequestInput, actor fixture.ReviewActor, now time.Time) (fixture.PracticeRequestOperationResult, error)
	FulfillPracticeRequest(id string, input fixture.PracticalTaskAssignmentInput, actor fixture.ReviewActor, now time.Time) (fixture.PracticeOperationResult, error)
	DeclinePracticeRequest(id string, input fixture.PracticeRequestDeclineInput, actor fixture.ReviewActor, now time.Time) (fixture.PracticeRequestOperationResult, error)
}

type PracticeRequestService interface {
	PracticeRequestRepository
	PracticeRequestWorkflow
}

type UserRepository interface {
	ListUsers(filter fixture.UserListFilter) ([]fixture.UserAccount, error)
	GetUser(id string) (fixture.UserAccount, bool, error)
}

type UserWorkflow interface {
	CreateUser(input fixture.UserCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.UserOperationResult, error)
	UpdateUser(id string, input fixture.UserUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.UserOperationResult, error)
}

type UserService interface {
	UserRepository
	UserWorkflow
}

type CredentialRepository interface {
	AuthenticateCredentials(email, password string) (fixture.UserAccount, bool, error)
}

type NewsRepository interface {
	ListNews(includeArchived bool) ([]fixture.NewsItem, error)
	GetNews(id string) (fixture.NewsItem, bool, error)
}

type NewsWorkflow interface {
	CreateNews(input fixture.NewsCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.NewsOperationResult, error)
	UpdateNews(id string, input fixture.NewsUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.NewsOperationResult, error)
}

type NewsService interface {
	NewsRepository
	NewsWorkflow
}

type SettingsRepository interface {
	GetSettings() (fixture.TenantSettings, error)
}

type SettingsWorkflow interface {
	UpdateSettings(input fixture.SettingsUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.SettingsOperationResult, error)
}

type SettingsService interface {
	SettingsRepository
	SettingsWorkflow
}

// StudentRepository is the read model for the pre-hire student program.
type StudentRepository interface {
	ListStudents(filter fixture.StudentFilter) ([]fixture.StudentAccount, error)
	GetStudent(id string) (fixture.StudentAccount, bool, error)
	ListStudentTasks(studentID string) ([]fixture.StudentTask, error)
	GetStudentTask(id string) (fixture.StudentTask, bool, error)
}

// StudentWorkflow owns writes for enrollment, stage/status changes, and the
// curator-assigned practicum task cycle (assign, submit, review).
type StudentWorkflow interface {
	CreateStudent(input fixture.StudentCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.StudentOperationResult, error)
	UpdateStudent(id string, input fixture.StudentUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.StudentOperationResult, error)
	CreateStudentTask(studentID string, input fixture.StudentTaskCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.StudentTaskOperationResult, error)
	SubmitStudentTask(id string, input fixture.StudentTaskSubmissionInput, actor fixture.ReviewActor, now time.Time) (fixture.StudentTaskOperationResult, error)
	ReviewStudentTask(id string, input fixture.StudentTaskReviewInput, actor fixture.ReviewActor, now time.Time) (fixture.StudentTaskOperationResult, error)
}

type StudentService interface {
	StudentRepository
	StudentWorkflow
}

type RegistrationService interface {
	ListRegistrations(status string) ([]fixture.RegistrationRequest, error)
	CreateRegistration(input fixture.RegistrationCreateInput, now time.Time) (fixture.RegistrationOperationResult, error)
	ApproveRegistration(id string, input fixture.RegistrationDecisionInput, actor fixture.ReviewActor, now time.Time) (fixture.RegistrationOperationResult, error)
	RejectRegistration(id string, input fixture.RegistrationDecisionInput, actor fixture.ReviewActor, now time.Time) (fixture.RegistrationOperationResult, error)
	AllowRetry(id string, actor fixture.ReviewActor, now time.Time) (fixture.RegistrationOperationResult, error)
}
