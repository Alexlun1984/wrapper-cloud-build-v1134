import test from "node:test";
import assert from "node:assert/strict";
import { deriveLmsNextStep } from "../lib/lmsNextStep.js";

function progress({ lessonStatus = "not_started", testStatus = "not_started" } = {}) {
  return {
    courses: [{
      courseId: "COURSE-ORG",
      slug: "work-organization",
      title: "Организация работы",
      lessons: [{ id: "LESSON-1", title: "Организация дня", required: true, status: lessonStatus }],
      tests: [{ id: "TEST-1", title: "Проверка знаний", status: testStatus }],
    }],
  };
}

test("LMS sends employee to the first required lesson", () => {
  const step = deriveLmsNextStep(progress(), { id: "PT-1", title: "Практика" });
  assert.equal(step.type, "lesson");
  assert.equal(step.entityId, "LESSON-1");
  assert.equal(step.href, "/learning/work-organization#lesson-LESSON-1");
});

test("LMS sends employee to the test after required lessons", () => {
  const step = deriveLmsNextStep(progress({ lessonStatus: "completed" }));
  assert.equal(step.type, "test");
  assert.equal(step.entityId, "TEST-1");
  assert.equal(step.href, "/learning/work-organization#course-test");
});

test("submitted legacy test waits for review", () => {
  const step = deriveLmsNextStep(progress({ lessonStatus: "completed", testStatus: "submitted" }));
  assert.equal(step.type, "test_review");
  assert.equal(step.href, undefined);
  assert.equal(step.disabledLabel, "Ожидает проверки");
});

test("passed test unlocks the assigned practice as next step", () => {
  const task = { id: "PT-1", title: "Первая оклейка", dueAt: "2026-08-01", statusLabel: "Назначена" };
  const step = deriveLmsNextStep(progress({ lessonStatus: "completed", testStatus: "passed" }), task);
  assert.equal(step.type, "practice");
  assert.equal(step.href, "/practice/PT-1");
});

test("reviewed legacy test is treated as completed without granting admission", () => {
  const step = deriveLmsNextStep(progress({ lessonStatus: "completed", testStatus: "reviewed" }));
  assert.equal(step.type, "practice_pending");
  assert.equal(step.href, undefined);
});
