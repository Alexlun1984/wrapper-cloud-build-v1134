import { PracticeStatus } from "./api/statuses.js";

export const masterBoardColumns = Object.freeze([
  { key: PracticeStatus.ASSIGNED, label: "Назначено" },
  { key: PracticeStatus.IN_PROGRESS, label: "В работе" },
  { key: PracticeStatus.AWAITING_REVIEW, label: "На проверке" },
  { key: PracticeStatus.CLOSED, label: "Закрыто" },
]);

export function groupPracticeTasksByStatus(tasks = []) {
  const columns = masterBoardColumns.map((column) => ({ ...column, items: [] }));
  const lookup = new Map(columns.map((column) => [column.key, column]));

  for (const task of tasks) {
    const column = lookup.get(task.status);
    if (column) {
      column.items.push(task);
    }
  }

  return columns;
}
