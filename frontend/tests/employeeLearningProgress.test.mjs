import test from "node:test";
import assert from "node:assert/strict";
import { buildEmployeeLearningProgress } from "../lib/employeeLearningProgress.js";
import { MockDevelopmentRepository } from "../lib/api/mockRepository.js";

test("HR learning snapshot separates lessons, tests and admission decisions", () => {
  const progress = buildEmployeeLearningProgress("EMP-TEST-002");
  assert.equal(progress.summary.assignedCourses, 3);
  assert.equal(progress.summary.totalLessons, 9);
  assert.equal(progress.summary.completedLessons, 6);
  assert.equal(progress.summary.testsRecorded, 1);
  assert.equal(progress.summary.testsAwaitingReview, 1);
  assert.equal(progress.policy.passThresholdsConfigured, false);
  assert.equal(progress.policy.automaticWorkAdmission, false);
  assert.equal(progress.policy.automaticCoefficientChange, false);
  assert.equal(progress.policy.automaticRiskCreation, false);
  assert.ok(progress.courses.every((course) => course.lessons.length === 3 && course.tests.length === 1));
});

test("mock repository returns learning only for an existing employee", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const response = await repository.getEmployeeLearningProgress("EMP-TEST-008");
  assert.equal(response.data.employeeId, "EMP-TEST-008");
  assert.equal(response.data.summary.completedCourses, 3);
  await assert.rejects(
    repository.getEmployeeLearningProgress("EMP-404"),
    (error) => error.code === "not_found",
  );
});
