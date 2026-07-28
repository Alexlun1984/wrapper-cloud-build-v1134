"use client";

import { useEffect, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { useAuth } from "./AuthProvider";
import { CuratorQueueClient } from "./CuratorQueueClient";

export function CuratorWorkspaceClient() {
  const { user } = useAuth();
  const [students, setStudents] = useState(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!user?.id) return;
    let active = true;
    async function load() {
      try {
        const studentsResponse = await developmentRepository.getStudents({ curatorId: user.id });
        const items = studentsResponse.data.items ?? [];
        const taskResponses = await Promise.all(items.map((student) => developmentRepository.getStudentTasks(student.id, "hr")));
        if (active) setStudents(items.map((student, index) => ({ ...student, tasks: taskResponses[index].data.items })));
      } catch (loadError) {
        if (active) setError(loadError.message ?? "Не удалось загрузить студентов.");
      }
    }
    load();
    return () => { active = false; };
  }, [user?.id]);

  if (error) return <div className="form-notice notice-error" role="alert">{error}</div>;
  if (!students) return <div className="state-loading"><span className="state-spinner" />Загружаем студентов…</div>;
  return <CuratorQueueClient initialStudents={students} curatorId={user.id} />;
}
