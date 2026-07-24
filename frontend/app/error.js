"use client";

import { Icon } from "@/components/Icons";

export default function ErrorScreen({ reset }) {
  return (
    <main className="page narrow-page">
      <div className="empty-state panel state-error">
        <Icon name="alert" />
        <span className="eyebrow">Ошибка данных</span>
        <h1>Экран не удалось загрузить</h1>
        <p>Не удалось загрузить данные. Повторите попытку или вернитесь на главную страницу.</p>
        <button className="button button-primary" type="button" onClick={reset}>Повторить</button>
      </div>
    </main>
  );
}
