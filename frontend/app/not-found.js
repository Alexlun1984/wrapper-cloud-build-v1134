import Link from "next/link";

export default function NotFound() {
  return (
    <main className="page narrow-page">
      <div className="empty-state panel">
        <span className="eyebrow">404</span>
        <h1>Такой карточки нет</h1>
        <p>В stub используются только синтетические сотрудники и задания из локального набора.</p>
        <Link className="button button-primary" href="/hr">Вернуться к списку HR</Link>
      </div>
    </main>
  );
}
