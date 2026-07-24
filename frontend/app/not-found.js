import Link from "next/link";

export default function NotFound() {
  return (
    <main className="page narrow-page">
      <div className="empty-state panel">
        <span className="eyebrow">404</span>
        <h1>Такой карточки нет</h1>
        <p>Возможно, запись была перемещена, удалена или ссылка устарела.</p>
        <Link className="button button-primary" href="/hr">Вернуться к списку сотрудников</Link>
      </div>
    </main>
  );
}
