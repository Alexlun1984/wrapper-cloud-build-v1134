import test from "node:test";
import assert from "node:assert/strict";
import {
  getLearningCourse,
  formatLearningCoefficient,
  learningCourses,
  qualificationLevels,
  qualityDefects,
  qualityMarks,
} from "../lib/learningContent.js";
import {
  getLearningMaterial,
  getLearningMaterialBySourceKey,
  learningMaterials,
} from "../lib/learningMaterials.js";

test("learning catalog has stable unique identifiers", () => {
  assert.equal(learningCourses.length, 6);
  assert.equal(new Set(learningCourses.map((course) => course.id)).size, learningCourses.length);
  assert.equal(new Set(learningCourses.map((course) => course.slug)).size, learningCourses.length);
  assert.equal(getLearningCourse("quality-standards")?.id, "COURSE-QUALITY");
});

test("learning material catalog exposes 18 stable lesson cards", () => {
  assert.equal(learningMaterials.length, 18);
  assert.equal(new Set(learningMaterials.map((material) => material.id)).size, 18);
  assert.ok(learningMaterials.every((material) => material.content.length > 0));
  assert.equal(getLearningMaterial("COURSE-SAFETY-MAT-02")?.title, "Алгоритм первой помощи");
  assert.equal(getLearningMaterialBySourceKey("04-safety:002")?.id, "COURSE-SAFETY-MAT-02");
});

test("qualification catalog covers the approved coefficient path", () => {
  assert.deepEqual(
    qualificationLevels.map((level) => level.coefficient),
    [1, 1.05, 1.1, 1.15, 1.2],
  );
  assert.ok(qualificationLevels.every((level) => level.evidence.length > 0));
  assert.deepEqual(
    qualificationLevels.map((level) => formatLearningCoefficient(level.coefficient)),
    ["1.0", "1.05", "1.1", "1.15", "1.2"],
  );
});

test("quality scale and defect dictionary are complete and separate", () => {
  assert.deepEqual(qualityMarks.map((item) => item.mark), [1, 2, 3, 4, 5]);
  assert.equal(qualityDefects.length, 9);
  assert.equal(new Set(qualityDefects.map((defect) => defect.code)).size, 9);
  assert.ok(
    getLearningCourse("quality-standards").productRules.some(
      (rule) => rule.includes("0–10"),
    ),
  );
});

test("learning content does not automate sanctions or coefficient decisions", () => {
  const productRules = learningCourses.flatMap((course) => course.productRules).join(" ");
  assert.match(productRules, /не.*автомат/i);
  assert.match(productRules, /аттестац/i);
});
