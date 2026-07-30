import { AdminAnalyticsClient } from "@/components/AdminAnalyticsClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

function rangeForDays(days) {
  const to = new Date();
  const from = new Date(to);
  from.setDate(from.getDate() - (days - 1));
  return {
    from: from.toISOString().slice(0, 10),
    to: to.toISOString().slice(0, 10),
  };
}

const emptyMetrics = {
  period: { from: "", to: "" },
  kpis: {
    usersTotal: 0,
    usersByRole: {},
    studentsByStage: {},
    materialsDraft: 0,
    materialsReviewed: 0,
    newsActive: 0,
    practiceOpen: 0,
    practiceAwaitingReview: 0,
    employeesRisk: 0,
    employeesOverdue: 0,
  },
  series: {
    activityByDay: [],
    actionsTop: [],
    usersByRole: [],
    studentsByStage: [],
    practiceByStatus: [],
    learningTests: [],
  },
};

export default async function AdminAnalyticsPage() {
  try {
    const response = await developmentRepository.getAdminMetrics(rangeForDays(30));
    return <AdminAnalyticsClient initialMetrics={response.data} initialDays={30} />;
  } catch {
    return <AdminAnalyticsClient initialMetrics={emptyMetrics} initialDays={30} />;
  }
}
