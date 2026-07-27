export function Progress({ value, label = "Прогресс", tone }) {
  return (
    <div className="progress-block">
      <div className="progress-meta"><span>{label}</span><strong>{value}%</strong></div>
      <div className={`progress-track ${tone ? `progress-track-${tone}` : ""}`} role="progressbar" aria-label={label} aria-valuemin="0" aria-valuemax="100" aria-valuenow={value}>
        <span style={{ width: `${value}%` }} />
      </div>
    </div>
  );
}
