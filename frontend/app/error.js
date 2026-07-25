"use client";

import { Icon } from "@/components/Icons";

export default function ErrorScreen({ reset }) {
  return (
    <main className="page narrow-page">
      <div className="empty-state panel state-error">
        <Icon name="alert" />
        <span className="eyebrow">Не удалось загрузить данные</span>
        <h1>Экран не удалось загрузить</h1>
        <p>Проверьте соединение и попробуйте ещё раз. Введённые данные не изменятся.</p>
        <button className="button button-primary" type="button" onClick={reset}>Попробовать ещё раз</button>
      </div>
    </main>
  );
}
