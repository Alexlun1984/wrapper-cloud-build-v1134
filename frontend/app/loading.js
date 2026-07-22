export default function Loading() {
  return (
    <main className="page" aria-busy="true" aria-label="Загрузка данных">
      <div className="state-loading-header"><span className="skeleton skeleton-eyebrow" /><span className="skeleton skeleton-title" /><span className="skeleton skeleton-text" /></div>
      <div className="state-loading-grid">
        <span className="skeleton skeleton-panel" />
        <span className="skeleton skeleton-panel" />
        <span className="skeleton skeleton-panel" />
      </div>
    </main>
  );
}
