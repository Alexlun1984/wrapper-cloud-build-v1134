"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Legend,
  Line,
  LineChart,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { ToastNotice } from "./ToastNotice";

const PERIODS = [
  { id: 7, label: "7 дней" },
  { id: 30, label: "30 дней" },
  { id: 90, label: "90 дней" },
];

const PIE_COLORS = ["#e51b2b", "#1f4b7a", "#2f6b4f", "#8a5a12", "#625c5e"];

function rangeForDays(days) {
  const to = new Date();
  const from = new Date(to);
  from.setDate(from.getDate() - (days - 1));
  return {
    from: from.toISOString().slice(0, 10),
    to: to.toISOString().slice(0, 10),
  };
}

function ChartCard({ title, hint, children }) {
  return (
    <section className="panel analytics-chart-card">
      <div className="analytics-chart-head">
        <h2>{title}</h2>
        {hint ? <span>{hint}</span> : null}
      </div>
      <div className="analytics-chart-body">{children}</div>
    </section>
  );
}

export function AdminAnalyticsClient({ initialMetrics, initialDays = 30 }) {
  const [days, setDays] = useState(initialDays);
  const [metrics, setMetrics] = useState(initialMetrics);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let cancelled = false;
    async function load() {
      setPending(true);
      setError("");
      try {
        const range = rangeForDays(days);
        const response = await developmentRepository.getAdminMetrics(range);
        if (!cancelled) setMetrics(response.data);
      } catch (err) {
        if (!cancelled) setError(toErrorMessage(err));
      } finally {
        if (!cancelled) setPending(false);
      }
    }
    load();
    return () => { cancelled = true; };
  }, [days]);

  const kpis = metrics?.kpis || {};
  const series = metrics?.series || {};
  const activity = useMemo(() => (series.activityByDay || []).map((item) => ({
    ...item,
    label: item.date.slice(5),
  })), [series.activityByDay]);

  return (
    <main className="page analytics-admin-page">
      <ToastNotice message={error} kind="error" onClose={() => setError("")} />

      <header className="page-header analytics-admin-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Аналитика</h1>
          <p>Активность аудита, пользователи, студенты, практика и тесты за выбранный период.</p>
        </div>
        <div className="analytics-period-filters" role="tablist" aria-label="Период">
          {PERIODS.map((period) => (
            <button
              key={period.id}
              type="button"
              role="tab"
              aria-selected={days === period.id}
              className={`news-admin-filter${days === period.id ? " is-active" : ""}`}
              disabled={pending}
              onClick={() => setDays(period.id)}
            >
              {period.label}
            </button>
          ))}
        </div>
      </header>

      <div className="analytics-kpi-grid">
        <div className="admin-stat-card"><span>Пользователи</span><strong>{kpis.usersTotal ?? 0}</strong></div>
        <div className="admin-stat-card"><span>Черновики материалов</span><strong>{kpis.materialsDraft ?? 0}</strong></div>
        <div className="admin-stat-card"><span>Опубликовано</span><strong>{kpis.materialsReviewed ?? 0}</strong></div>
        <div className="admin-stat-card"><span>Новости в ленте</span><strong>{kpis.newsActive ?? 0}</strong></div>
        <div className="admin-stat-card"><span>Практика открыта</span><strong>{kpis.practiceOpen ?? 0}</strong></div>
        <div className="admin-stat-card"><span>На проверке</span><strong>{kpis.practiceAwaitingReview ?? 0}</strong></div>
        <div className="admin-stat-card"><span>Риск сотрудников</span><strong>{kpis.employeesRisk ?? 0}</strong></div>
        <div className="admin-stat-card"><span>Просрочки</span><strong>{kpis.employeesOverdue ?? 0}</strong></div>
      </div>

      <div className="analytics-charts-grid">
        <ChartCard title="Активность" hint={metrics?.period ? `${metrics.period.from} — ${metrics.period.to}` : ""}>
          <ResponsiveContainer width="100%" height={260}>
            <LineChart data={activity}>
              <CartesianGrid strokeDasharray="3 3" stroke="#e8e2e1" />
              <XAxis dataKey="label" tick={{ fontSize: 11 }} />
              <YAxis allowDecimals={false} tick={{ fontSize: 11 }} />
              <Tooltip />
              <Line type="monotone" dataKey="events" name="События" stroke="#e51b2b" strokeWidth={2} dot={false} />
            </LineChart>
          </ResponsiveContainer>
        </ChartCard>

        <ChartCard title="Пользователи по ролям">
          <ResponsiveContainer width="100%" height={260}>
            <BarChart data={series.usersByRole || []}>
              <CartesianGrid strokeDasharray="3 3" stroke="#e8e2e1" />
              <XAxis dataKey="label" tick={{ fontSize: 11 }} />
              <YAxis allowDecimals={false} tick={{ fontSize: 11 }} />
              <Tooltip />
              <Bar dataKey="value" name="Человек" fill="#1f4b7a" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        </ChartCard>

        <ChartCard title="Студенты по этапам">
          <ResponsiveContainer width="100%" height={260}>
            <BarChart data={series.studentsByStage || []}>
              <CartesianGrid strokeDasharray="3 3" stroke="#e8e2e1" />
              <XAxis dataKey="label" tick={{ fontSize: 11 }} />
              <YAxis allowDecimals={false} tick={{ fontSize: 11 }} />
              <Tooltip />
              <Bar dataKey="value" name="Студенты" fill="#2f6b4f" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        </ChartCard>

        <ChartCard title="Практика по статусам">
          <ResponsiveContainer width="100%" height={260}>
            <PieChart>
              <Pie data={series.practiceByStatus || []} dataKey="value" nameKey="label" innerRadius={55} outerRadius={90} paddingAngle={2}>
                {(series.practiceByStatus || []).map((entry, index) => (
                  <Cell key={entry.key} fill={PIE_COLORS[index % PIE_COLORS.length]} />
                ))}
              </Pie>
              <Tooltip />
              <Legend />
            </PieChart>
          </ResponsiveContainer>
        </ChartCard>

        <ChartCard title="Топ действий аудита">
          <ResponsiveContainer width="100%" height={260}>
            <BarChart layout="vertical" data={series.actionsTop || []}>
              <CartesianGrid strokeDasharray="3 3" stroke="#e8e2e1" />
              <XAxis type="number" allowDecimals={false} tick={{ fontSize: 11 }} />
              <YAxis type="category" dataKey="label" width={140} tick={{ fontSize: 10 }} />
              <Tooltip />
              <Bar dataKey="value" name="События" fill="#8a5a12" radius={[0, 4, 4, 0]} />
            </BarChart>
          </ResponsiveContainer>
        </ChartCard>

        <ChartCard title="Тесты: попытки">
          <ResponsiveContainer width="100%" height={260}>
            <BarChart data={series.learningTests || []}>
              <CartesianGrid strokeDasharray="3 3" stroke="#e8e2e1" />
              <XAxis dataKey="label" tick={{ fontSize: 10 }} interval={0} angle={-20} textAnchor="end" height={60} />
              <YAxis allowDecimals={false} tick={{ fontSize: 11 }} />
              <Tooltip />
              <Legend />
              <Bar dataKey="attempts" name="Попытки" fill="#625c5e" radius={[4, 4, 0, 0]} />
              <Bar dataKey="passed" name="Сдано" fill="#2f6b4f" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        </ChartCard>
      </div>

      <div className="analytics-footer-links">
        <Link className="button button-ghost" href="/admin">К обзору</Link>
        <Link className="button button-secondary" href="/audit">Журнал аудита</Link>
      </div>
    </main>
  );
}
