package fixture

import (
	"testing"
	"time"
)

func TestBuildAdminMetricsActivityAndRoles(t *testing.T) {
	now := time.Date(2026, 7, 3, 12, 0, 0, 0, time.FixedZone("MSK", 3*3600))
	from, to, err := ParseAdminMetricsPeriod("2026-07-01", "2026-07-03", now)
	if err != nil {
		t.Fatal(err)
	}
	metrics := BuildAdminMetrics(AdminMetricsSource{
		Users: []UserAccount{
			{ID: "U1", Role: "admin", Status: UserStatusActive},
			{ID: "U2", Role: "hr", Status: UserStatusActive},
			{ID: "U3", Role: "employee", Status: UserStatusBlocked},
		},
		Students: []StudentAccount{
			{ID: "S1", Stage: StudentStageTheory},
			{ID: "S2", Stage: StudentStagePracticum},
		},
		News: []NewsItem{
			{ID: "N1", Status: NewsStatusActive},
			{ID: "N2", Status: NewsStatusArchived},
		},
		Materials: []LearningMaterial{
			{ID: "M1", Status: LearningMaterialActive, ReviewStatus: "draft"},
			{ID: "M2", Status: LearningMaterialActive, ReviewStatus: "reviewed"},
		},
		PracticeSummary: PracticalTaskSummary{Open: 2, AwaitingReview: 1, Closed: 4},
		EmployeeSummary: EmployeeSummary{Risk: 3, Overdue: 1},
		Audit: []AuditEvent{
			{Action: "news_created", OccurredAt: "2026-07-02T10:00:00Z"},
			{Action: "news_created", OccurredAt: "2026-07-02T11:00:00Z"},
			{Action: "settings_updated", OccurredAt: "2026-07-01T09:00:00Z"},
		},
	}, from, to)

	if metrics.KPIs.UsersTotal != 2 {
		t.Fatalf("usersTotal=%d", metrics.KPIs.UsersTotal)
	}
	if metrics.KPIs.NewsActive != 1 || metrics.KPIs.MaterialsDraft != 1 || metrics.KPIs.MaterialsReviewed != 1 {
		t.Fatalf("kpis=%+v", metrics.KPIs)
	}
	if len(metrics.Series.ActivityByDay) != 3 {
		t.Fatalf("activity days=%d", len(metrics.Series.ActivityByDay))
	}
	if len(metrics.Series.ActionsTop) == 0 || metrics.Series.ActionsTop[0].Key != "news_created" || metrics.Series.ActionsTop[0].Value != 2 {
		t.Fatalf("actionsTop=%+v", metrics.Series.ActionsTop)
	}
}
