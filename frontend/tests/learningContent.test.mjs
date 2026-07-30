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
import { unicraftCourses, unicraftMaterials } from "../lib/unicraftCatalog.js";
import { unicraftDocumentContent } from "../lib/unicraftTranscriptContent.js";

test("learning catalog has stable unique identifiers", () => {
  assert.equal(learningCourses.length, 14);
  assert.equal(new Set(learningCourses.map((course) => course.id)).size, learningCourses.length);
  assert.equal(new Set(learningCourses.map((course) => course.slug)).size, learningCourses.length);
  assert.equal(getLearningCourse("quality-standards")?.id, "COURSE-QUALITY");
});

test("learning material catalog exposes synchronized Unicraft cards and local supplements", () => {
  assert.equal(learningMaterials.length, 247);
  assert.equal(new Set(learningMaterials.map((material) => material.id)).size, 247);
  assert.ok(learningMaterials.every((material) => material.content.length > 0));
  assert.equal(getLearningMaterial("WRAP-SAFE-02")?.title, "Фен и нож без повреждения автомобиля");
  assert.equal(getLearningMaterialBySourceKey("wrapping-core:heat-gun-and-knife")?.id, "WRAP-SAFE-02");
  assert.match(getLearningMaterial("WRAP-GLOSSARY-01")?.content.join(" "), /K6/);
  const sideWorkDocument = getLearningMaterial("UNICRAFT-51C5D74E-2F7B-4440-B823-10680A8621CB");
  assert.equal(sideWorkDocument?.reviewStatus, "reviewed");
  assert.match(sideWorkDocument?.content.join(" "), /Халтура — добровольное выполнение/);
  assert.doesNotMatch(sideWorkDocument?.content.join(" "), /текст пока не расшифрован/i);
  assert.equal(sideWorkDocument?.documentSections.length, 6);
  assert.equal(sideWorkDocument?.sourceUrl, undefined);
});

test("every extracted Unicraft document is rendered without placeholder text", () => {
  const extractedDocuments = Object.entries(unicraftDocumentContent);
  assert.equal(extractedDocuments.length, 11);
  for (const [sourceId, content] of extractedDocuments) {
    const material = getLearningMaterial(`UNICRAFT-${sourceId.toUpperCase()}`);
    assert.ok(material, `missing frontend material for ${sourceId}`);
    assert.equal(material.reviewStatus, "reviewed");
    assert.ok(content.length > 0);
    assert.doesNotMatch(material.content.join(" "), /текст пока не расшифрован/i);
  }
});

test("video lessons expose real media duration", () => {
  const videos = learningMaterials.filter((material) => material.media);
  assert.equal(videos.length, 214);
  assert.ok(videos.every((material) => Number.isInteger(material.media.durationSeconds) && material.media.durationSeconds > 0));
});

test("Unicraft snapshot contains every current course and material in source order", () => {
  assert.equal(unicraftCourses.length, 14);
  assert.equal(unicraftMaterials.length, 232);
  assert.deepEqual(
    unicraftCourses.map((course) => course.materials.length),
    [3, 18, 11, 8, 5, 41, 6, 1, 3, 4, 25, 6, 89, 12],
  );
  assert.equal(new Set(unicraftCourses.map((course) => course.sourceId)).size, 14);
  assert.equal(new Set(unicraftMaterials.map((material) => material.id)).size, 232);
});

test("qualification catalog covers the approved coefficient path", () => {
  assert.deepEqual(
    qualificationLevels.map((level) => level.coefficient),
    [0, 1, 1.05, 1.1, 1.15, 1.2],
  );
  assert.ok(qualificationLevels.every((level) => level.evidence.length > 0));
  assert.deepEqual(
    qualificationLevels.map((level) => formatLearningCoefficient(level.coefficient)),
    ["0", "1.0", "1.05", "1.1", "1.15", "1.2"],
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
