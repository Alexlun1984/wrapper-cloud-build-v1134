import Link from "next/link";

export default function NotFound() {
  return (
    <main className="page narrow-page">
      <div className="empty-state panel">
        <span className="eyebrow">404</span>
        <h1>Страница не найдена</h1>
        <p>Возможно, её переместили или ссылка устарела.</p>
        <Link className="button button-primary" href="/">Вернуться в свой раздел</Link>
      </div>
    </main>
  );
}
