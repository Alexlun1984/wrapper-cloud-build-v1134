const labels = {
  high: "Высокий риск",
  medium: "Средний риск",
  watch: "Наблюдение",
  safe: "Без риска",
  onTrack: "По плану",
  blocked: "Заблокирован",
  overdue: "Просрочен",
  ready: "Готов к решению",
};

export function StatusPill({ tone = "safe", children }) {
  return <span className={`status-pill status-${tone}`}><span className="status-dot" />{children ?? labels[tone]}</span>;
}
