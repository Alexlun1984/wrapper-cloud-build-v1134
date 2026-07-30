import test from "node:test";
import assert from "node:assert/strict";
import { coefficientRoadmap } from "../lib/coefficientRoadmap.js";

test("coefficient roadmap matches the customer-approved appendix", () => {
  assert.deepEqual(
    coefficientRoadmap.map((level) => level.coefficient),
    [0, 1, 1.05, 1.1, 1.15, 1.2],
  );
  assert.deepEqual(
    coefficientRoadmap.map((level) => level.label),
    ["Обучение", "Базовый уровень", "Начальный уровень", "Начальный уровень", "Мастер оклейки", "Гуру оклейки"],
  );
  for (const level of coefficientRoadmap) {
    assert.ok(level.salaryGroups.length > 0, `${level.label} has no salary groups`);
    assert.ok(level.normalDuration.length > 0);
    assert.ok(level.salaryWithBonus.length > 0);
    for (const group of level.salaryGroups) {
      assert.ok(group.salaryWithoutBonus.length > 0);
      assert.ok(group.items.length > 0);
      for (const item of group.items) {
        assert.ok(item.name.length > 0);
        assert.ok(item.deadline.length > 0);
      }
    }
  }
});
