import test from "node:test";
import assert from "node:assert/strict";
import { MockDevelopmentRepository } from "../lib/api/mockRepository.js";

const master2 = { id: "MASTER-02", role: "master", displayName: "Мастер-02" };
const master3 = { id: "MASTER-03", role: "master", displayName: "Мастер-03" };

test("подтверждение практики доступно только мастеру", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const task = (await repository.getPracticalTask("PT-2026-019")).data;
  const criteria = task.criteria.map((item) => ({ id: item.id, passed: true }));

  await assert.rejects(
    repository.submitPracticeReview(task.id, {
      decision: "confirmed",
      criteria,
      comment: "",
      expectedVersion: task.version,
    }, { id: "MENTOR-01", role: "mentor", displayName: "Наставник-01" }),
    (error) => error.code === "forbidden",
  );
});

test("непройденная проверка требует комментария, а изменение — причины", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const task = (await repository.getPracticalTask("PT-2026-019")).data;
  const criteria = task.criteria.map((item) => ({ id: item.id, passed: item.id !== "folds" }));

  await assert.rejects(
    repository.submitPracticeReview(task.id, {
      decision: "check_failed",
      criteria,
      comment: "Коротко",
      expectedVersion: 1,
    }, master2),
    (error) => error.code === "validation_error",
  );

  const failed = (await repository.submitPracticeReview(task.id, {
    decision: "check_failed",
    criteria,
    comment: "Обнаружен залом на правой кромке.",
    expectedVersion: 1,
  }, master2)).data;
  assert.equal(failed.effectiveDecision, "check_failed");
  assert.equal(failed.effectiveScore, 75);

  const allPassed = criteria.map((item) => ({ ...item, passed: true }));
  await assert.rejects(
    repository.submitPracticeReview(task.id, {
      decision: "confirmed",
      criteria: allPassed,
      comment: "",
      expectedVersion: 2,
    }, master2),
    (error) => error.code === "validation_error",
  );
});

test("минимальная оценка побеждает, две неудачи создают риск", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const task = (await repository.getPracticalTask("PT-2026-019")).data;
  const failedCriteria = task.criteria.map((item) => ({ id: item.id, passed: item.id !== "folds" }));
  const allPassed = task.criteria.map((item) => ({ id: item.id, passed: true }));

  await repository.submitPracticeReview(task.id, {
    decision: "check_failed",
    criteria: failedCriteria,
    comment: "Обнаружен залом на правой кромке.",
    expectedVersion: 1,
  }, master2);
  await repository.submitPracticeReview(task.id, {
    decision: "confirmed",
    criteria: allPassed,
    comment: "",
    revisionReason: "Работа исправлена и проверена повторно.",
    expectedVersion: 2,
  }, master2);
  const conflicting = (await repository.submitPracticeReview(task.id, {
    decision: "check_failed",
    criteria: failedCriteria,
    comment: "Второй мастер обнаружил дефект кромки.",
    expectedVersion: 3,
  }, master3)).data;

  assert.equal(conflicting.effectiveScore, 75);
  assert.equal(conflicting.effectiveDecision, "check_failed");
  assert.equal((await repository.getEmployee("EMP-TEST-009")).data.risk.status, "at_risk");
  assert.equal((await repository.getEmployee("EMP-TEST-008")).data.coefficient.eligibleAfterAttestation, true);
});
