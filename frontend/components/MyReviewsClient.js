"use client";

import { useEffect, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { useAuth } from "./AuthProvider";
import { MasterBoardClient } from "./MasterBoardClient";

export function MyReviewsClient() {
  const { user, isReady } = useAuth();
  const [state, setState] = useState({ loading: true, error: "", tasks: [], summary: {} });

  useEffect(() => {
    if (!isReady || !user) return;
    let active = true;
    developmentRepository.getPracticalTasks({ reviewerId: user.id }).then((response) => {
      if (active) setState({ loading: false, error: "", tasks: response.data.items, summary: response.data.summary });
    }).catch((error) => {
      if (active) setState({ loading: false, error: toErrorMessage(error), tasks: [], summary: {} });
    });
    return () => { active = false; };
  }, [user, isReady]);

  if (!isReady || state.loading) {
    return <div className="empty-inline panel"><strong>Загружаем задания…</strong></div>;
  }
  if (state.error) {
    return <div className="empty-inline panel"><strong>Не удалось загрузить задания</strong><span>{state.error}</span></div>;
  }
  return <MasterBoardClient initialTasks={state.tasks} summary={state.summary} title="Задания" />;
}
