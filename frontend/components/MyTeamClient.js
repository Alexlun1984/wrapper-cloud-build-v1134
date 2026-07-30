"use client";

import { useEffect, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { useAuth } from "./AuthProvider";
import { TeamListClient } from "./TeamListClient";

async function loadTeam(user) {
  const [employeesResponse, tasksResponse] = await Promise.all([
    developmentRepository.getEmployees(),
    developmentRepository.getPracticalTasks({ reviewerId: user.id }),
  ]);
  const menteeIds = new Set(user.menteeIds ?? []);
  const assignedEmployees = employeesResponse.data.items.filter((employee) => (
    !employee.archived && (
      user.role === "master" ? employee.assignedMaster?.id === user.id : menteeIds.has(employee.id)
    )
  ));
  const byId = new Map(assignedEmployees.map((employee) => [employee.id, employee]));
  for (const task of tasksResponse.data.items) {
    if (!byId.has(task.employee.id)) {
      try {
        const card = (await developmentRepository.getEmployee(task.employee.id)).data;
        if (!card.archived) byId.set(card.id, card);
      } catch {
        // Ignore missing cards while building the mentor's workspace.
      }
    }
  }
  const employees = [...byId.values()].sort((a, b) => (
    String(a.displayName).localeCompare(String(b.displayName), "ru")
  ));
  const tasksByEmployeeId = {};
  for (const task of tasksResponse.data.items) {
    const current = tasksByEmployeeId[task.employee.id];
    if (!current || (current.status === "closed" && task.status !== "closed")) {
      tasksByEmployeeId[task.employee.id] = task;
    }
  }
  return { employees, tasksByEmployeeId };
}

export function MyTeamClient() {
  const { user, isReady } = useAuth();
  const [state, setState] = useState({ loading: true, error: "", employees: [], tasksByEmployeeId: {} });

  useEffect(() => {
    if (!isReady || !user) return;
    let active = true;
    loadTeam(user).then((result) => {
      if (active) setState({ loading: false, error: "", ...result });
    }).catch((error) => {
      if (active) setState({ loading: false, error: toErrorMessage(error), employees: [], tasksByEmployeeId: {} });
    });
    return () => { active = false; };
  }, [user, isReady]);

  if (!isReady || state.loading) {
    return <div className="empty-inline panel"><strong>Загружаем команду…</strong></div>;
  }
  if (state.error) {
    return <div className="empty-inline panel"><strong>Не удалось загрузить команду</strong><span>{state.error}</span></div>;
  }
  return <TeamListClient initialEmployees={state.employees} tasksByEmployeeId={state.tasksByEmployeeId} />;
}
