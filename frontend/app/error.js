"use client";

import { Icon } from "@/components/Icons";
import { repositoryDataSource } from "@/lib/api/repository";

export default function ErrorScreen({ reset }) {
  const sourceLabel = repositoryDataSource === "api" ? "Backend API" : "Mock-репозиторий";

  return (
    <main className="page narrow-page">
      <div className="empty-state panel state-error">
        <Icon name="alert" />
        <span className="eyebrow">Ошибка данных</span>
        <h1>Экран не удалось загрузить</h1>
        <p>{sourceLabel} вернул ошибку. Повторите запрос или проверьте доступность источника данных.</p>
        <button className="button button-primary" type="button" onClick={reset}>Повторить</button>
      </div>
    </main>
  );
}
