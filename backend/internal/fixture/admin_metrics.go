package fixture

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

type AdminMetricsPeriod struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type AdminMetricsKPI struct {
	UsersTotal              int            `json:"usersTotal"`
	UsersByRole             map[string]int `json:"usersByRole"`
	StudentsByStage         map[string]int `json:"studentsByStage"`
	MaterialsDraft          int            `json:"materialsDraft"`
	MaterialsReviewed       int            `json:"materialsReviewed"`
	NewsActive              int            `json:"newsActive"`
	PracticeOpen            int            `json:"practiceOpen"`
	PracticeAwaitingReview  int            `json:"practiceAwaitingReview"`
	EmployeesRisk           int            `json:"employeesRisk"`
	EmployeesOverdue        int            `json:"employeesOverdue"`
}

type AdminMetricsPoint struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value int    `json:"value"`
}

type AdminMetricsDayPoint struct {
	Date   string `json:"date"`
	Events int    `json:"events"`
}

type AdminMetricsLearningTestPoint struct {
	Key      string  `json:"key"`
	Label    string  `json:"label"`
	Attempts int     `json:"attempts"`
	Passed   int     `json:"passed"`
	PassRate float64 `json:"passRate"`
}

type AdminMetricsSeries struct {
	ActivityByDay   []AdminMetricsDayPoint          `json:"activityByDay"`
	ActionsTop      []AdminMetricsPoint             `json:"actionsTop"`
	UsersByRole     []AdminMetricsPoint             `json:"usersByRole"`
	StudentsByStage []AdminMetricsPoint             `json:"studentsByStage"`
	PracticeByStatus []AdminMetricsPoint            `json:"practiceByStatus"`
	LearningTests   []AdminMetricsLearningTestPoint `json:"learningTests"`
}

type AdminMetrics struct {
	Period AdminMetricsPeriod `json:"period"`
	KPIs   AdminMetricsKPI    `json:"kpis"`
	Series AdminMetricsSeries `json:"series"`
}

type AdminMetricsSource struct {
	Users     []UserAccount
	News      []NewsItem
	Students  []StudentAccount
	Materials []LearningMaterial
	Tests     []LearningTest
	Attempts  []LearningTestAttempt
	Audit     []AuditEvent
	EmployeeSummary EmployeeSummary
	PracticeSummary PracticalTaskSummary
}

var roleLabelsRU = map[string]string{
	"employee": "Сотрудник",
	"master":   "Наставник",
	"hr":       "HR",
	"admin":    "Админ",
	"student":  "Студент",
	"curator":  "Куратор",
}

var studentStageLabelsRU = map[string]string{
	StudentStageTheory:    "Теория",
	StudentStagePracticum: "Практикум",
	StudentStageDecision:  "Решение",
}

// ParseAdminMetricsPeriod validates from/to (YYYY-MM-DD) and defaults to last 30 days ending today.
func ParseAdminMetricsPeriod(fromRaw, toRaw string, now time.Time) (time.Time, time.Time, error) {
	loc := time.FixedZone("MSK", 3*3600)
	nowLocal := now.In(loc)
	toDay := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 23, 59, 59, 0, loc)
	fromDay := toDay.AddDate(0, 0, -29)
	fromDay = time.Date(fromDay.Year(), fromDay.Month(), fromDay.Day(), 0, 0, 0, 0, loc)

	if strings.TrimSpace(toRaw) != "" {
		parsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(toRaw), loc)
		if err != nil {
			return time.Time{}, time.Time{}, practiceError("validation_error", "Параметр to должен быть в формате YYYY-MM-DD.")
		}
		toDay = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 23, 59, 59, 0, loc)
	}
	if strings.TrimSpace(fromRaw) != "" {
		parsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(fromRaw), loc)
		if err != nil {
			return time.Time{}, time.Time{}, practiceError("validation_error", "Параметр from должен быть в формате YYYY-MM-DD.")
		}
		fromDay = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, loc)
	}
	if fromDay.After(toDay) {
		return time.Time{}, time.Time{}, practiceError("validation_error", "Параметр from не может быть позже to.")
	}
	if toDay.Sub(fromDay) > 120*24*time.Hour {
		return time.Time{}, time.Time{}, practiceError("validation_error", "Период аналитики не должен превышать 120 дней.")
	}
	return fromDay, toDay, nil
}

func BuildAdminMetrics(source AdminMetricsSource, from, to time.Time) AdminMetrics {
	loc := from.Location()
	kpis := AdminMetricsKPI{
		UsersByRole:     map[string]int{},
		StudentsByStage: map[string]int{},
		EmployeesRisk:   source.EmployeeSummary.Risk,
		EmployeesOverdue: source.EmployeeSummary.Overdue,
		PracticeOpen:    source.PracticeSummary.Open,
		PracticeAwaitingReview: source.PracticeSummary.AwaitingReview,
	}

	for _, user := range source.Users {
		if user.Status == UserStatusBlocked {
			continue
		}
		kpis.UsersTotal++
		kpis.UsersByRole[user.Role]++
	}
	for _, student := range source.Students {
		kpis.StudentsByStage[student.Stage]++
	}
	for _, material := range source.Materials {
		if material.Status == LearningMaterialArchived {
			continue
		}
		switch material.ReviewStatus {
		case "draft":
			kpis.MaterialsDraft++
		case "reviewed":
			kpis.MaterialsReviewed++
		}
	}
	for _, item := range source.News {
		if item.Status != NewsStatusArchived {
			kpis.NewsActive++
		}
	}

	activity := map[string]int{}
	actions := map[string]int{}
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		activity[day.Format("2006-01-02")] = 0
	}
	for _, event := range source.Audit {
		occurred, err := time.Parse(time.RFC3339Nano, event.OccurredAt)
		if err != nil {
			occurred, err = time.Parse(time.RFC3339, event.OccurredAt)
			if err != nil {
				continue
			}
		}
		occurred = occurred.In(loc)
		if occurred.Before(from) || occurred.After(to) {
			continue
		}
		key := occurred.Format("2006-01-02")
		activity[key]++
		actions[event.Action]++
	}

	activitySeries := make([]AdminMetricsDayPoint, 0, len(activity))
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		key := day.Format("2006-01-02")
		activitySeries = append(activitySeries, AdminMetricsDayPoint{Date: key, Events: activity[key]})
	}

	actionPoints := make([]AdminMetricsPoint, 0, len(actions))
	for key, value := range actions {
		actionPoints = append(actionPoints, AdminMetricsPoint{Key: key, Label: key, Value: value})
	}
	sort.Slice(actionPoints, func(i, j int) bool {
		if actionPoints[i].Value == actionPoints[j].Value {
			return actionPoints[i].Key < actionPoints[j].Key
		}
		return actionPoints[i].Value > actionPoints[j].Value
	})
	if len(actionPoints) > 10 {
		actionPoints = actionPoints[:10]
	}

	usersByRole := mapPoints(kpis.UsersByRole, roleLabelsRU)
	studentsByStage := mapPoints(kpis.StudentsByStage, studentStageLabelsRU)
	practiceByStatus := []AdminMetricsPoint{
		{Key: "open", Label: "Открыто", Value: source.PracticeSummary.Open},
		{Key: "awaiting_review", Label: "На проверке", Value: source.PracticeSummary.AwaitingReview},
		{Key: "closed", Label: "Закрыто", Value: source.PracticeSummary.Closed},
	}

	attemptStats := map[string]struct{ attempts, passed int }{}
	for _, attempt := range source.Attempts {
		submitted, err := time.Parse(time.RFC3339Nano, attempt.SubmittedAt)
		if err != nil {
			submitted, err = time.Parse(time.RFC3339, attempt.SubmittedAt)
			if err != nil {
				continue
			}
		}
		submitted = submitted.In(loc)
		if submitted.Before(from) || submitted.After(to) {
			continue
		}
		stat := attemptStats[attempt.TestID]
		stat.attempts++
		if attempt.Status == LearningTestPassed {
			stat.passed++
		}
		attemptStats[attempt.TestID] = stat
	}
	learningTests := make([]AdminMetricsLearningTestPoint, 0, len(source.Tests))
	for _, test := range source.Tests {
		stat := attemptStats[test.ID]
		passRate := 0.0
		if stat.attempts > 0 {
			passRate = float64(stat.passed) / float64(stat.attempts)
		}
		learningTests = append(learningTests, AdminMetricsLearningTestPoint{
			Key: test.ID, Label: test.Title, Attempts: stat.attempts, Passed: stat.passed, PassRate: passRate,
		})
	}
	sort.Slice(learningTests, func(i, j int) bool {
		if learningTests[i].Attempts == learningTests[j].Attempts {
			return learningTests[i].Label < learningTests[j].Label
		}
		return learningTests[i].Attempts > learningTests[j].Attempts
	})
	if len(learningTests) > 12 {
		learningTests = learningTests[:12]
	}

	return AdminMetrics{
		Period: AdminMetricsPeriod{From: from.Format("2006-01-02"), To: to.Format("2006-01-02")},
		KPIs:   kpis,
		Series: AdminMetricsSeries{
			ActivityByDay:    activitySeries,
			ActionsTop:       actionPoints,
			UsersByRole:      usersByRole,
			StudentsByStage:  studentsByStage,
			PracticeByStatus: practiceByStatus,
			LearningTests:    learningTests,
		},
	}
}

func mapPoints(values map[string]int, labels map[string]string) []AdminMetricsPoint {
	points := make([]AdminMetricsPoint, 0, len(values))
	for key, value := range values {
		label := labels[key]
		if label == "" {
			label = key
		}
		points = append(points, AdminMetricsPoint{Key: key, Label: label, Value: value})
	}
	sort.Slice(points, func(i, j int) bool {
		if points[i].Value == points[j].Value {
			return points[i].Key < points[j].Key
		}
		return points[i].Value > points[j].Value
	})
	return points
}

// DecodeEmployeeIDs extracts employee ids from raw employee list payloads.
func DecodeEmployeeIDs(items []json.RawMessage) []string {
	ids := make([]string, 0, len(items))
	for _, raw := range items {
		var item struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(raw, &item); err != nil || strings.TrimSpace(item.ID) == "" {
			continue
		}
		ids = append(ids, item.ID)
	}
	return ids
}

func FormatMetricsError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := err.(*PracticeError); ok {
		return err
	}
	return fmt.Errorf("admin metrics: %w", err)
}
