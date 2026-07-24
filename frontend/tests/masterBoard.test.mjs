import test from 'node:test';
import assert from 'node:assert/strict';
import { groupPracticeTasksByStatus } from '../lib/practiceBoard.js';

const tasks = [
  { id: 'PT-1', status: 'assigned' },
  { id: 'PT-2', status: 'in_progress' },
  { id: 'PT-3', status: 'awaiting_review' },
  { id: 'PT-4', status: 'closed' },
  { id: 'PT-5', status: 'assigned' },
];

test('группировка задач мастера формирует колонки по статусам практики', () => {
  const columns = groupPracticeTasksByStatus(tasks);

  assert.deepEqual(columns.map((column) => column.key), ['assigned', 'in_progress', 'awaiting_review', 'closed']);
  assert.equal(columns[0].items.length, 2);
  assert.equal(columns[1].items.length, 1);
  assert.equal(columns[2].items.length, 1);
  assert.equal(columns[3].items.length, 1);
});
