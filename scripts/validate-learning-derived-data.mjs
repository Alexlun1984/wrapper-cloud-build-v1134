import { createHash } from "node:crypto";
import { readFile, readdir } from "node:fs/promises";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const scriptDirectory = dirname(fileURLToPath(import.meta.url));
const repositoryRoot = resolve(scriptDirectory, "..");
const snapshotDirectory = join(
  repositoryRoot,
  "docs",
  "learning-source",
  "unicraft",
  "2026-07-23",
);
const derivedDirectory = join(snapshotDirectory, "derived");

function assert(condition, message) {
  if (!condition) {
    throw new Error(message);
  }
}

async function readJson(path) {
  const content = await readFile(path, "utf8");
  return JSON.parse(content.replace(/^\uFEFF/, ""));
}

async function sha256(path) {
  const content = await readFile(path);
  return createHash("sha256").update(content).digest("hex");
}

function assertUnique(items, field, label) {
  const values = items.map((item) => item[field]);
  assert(values.every(Boolean), `${label}: поле ${field} должно быть заполнено`);
  assert(
    new Set(values).size === values.length,
    `${label}: значения ${field} должны быть уникальны`,
  );
}

const files = await readdir(derivedDirectory);
const jsonFiles = files.filter((file) => file.endsWith(".json"));
await Promise.all(jsonFiles.map((file) => readJson(join(derivedDirectory, file))));

const [
  register,
  vehicleOperations,
  taskTemplates,
  questionBank,
  testingPolicy,
  dependencyGraph,
  defects,
  qualityCriteria,
  qualityScales,
  qualificationMatrix,
  dictionaries,
  contentVersions,
] = await Promise.all(
  [
    "derived-register.json",
    "vehicle-operation-catalog.json",
    "practice-task-templates.json",
    "question-bank.json",
    "testing-policy.json",
    "learning-dependency-graph.json",
    "defect-catalog.json",
    "quality-criteria.json",
    "quality-scales.json",
    "qualification-matrix.json",
    "domain-dictionaries.json",
    "content-version-register.json",
  ].map((file) => readJson(join(derivedDirectory, file))),
);

const expectedCounts = {
  vehicleOperations: vehicleOperations.items.length,
  practiceTaskTemplates: taskTemplates.items.length,
  questionItems: questionBank.items.length,
  learningMaterials: dependencyGraph.materials.length,
  learningDependencies: dependencyGraph.dependencies.length,
  defects: defects.items.length,
  qualityCriteria: qualityCriteria.items.length,
  qualificationRows: qualificationMatrix.items.length,
  contentVersions: contentVersions.entries.length,
};

for (const [name, value] of Object.entries(expectedCounts)) {
  assert(register.counts[name] === value, `Неверное значение register.counts.${name}`);
}

for (const item of [...register.sources, ...register.outputs]) {
  const path = join(snapshotDirectory, item.relativePath);
  assert((await sha256(path)) === item.sha256, `Не совпала SHA-256: ${item.relativePath}`);
}

assertUnique(vehicleOperations.items, "id", "Операции");
assertUnique(vehicleOperations.items, "sourceMaterialKey", "Операции");
assertUnique(taskTemplates.items, "id", "Шаблоны практики");
assertUnique(taskTemplates.items, "code", "Шаблоны практики");
assertUnique(questionBank.items, "id", "Вопросы");
assertUnique(questionBank.items, "sourceMaterialKey", "Вопросы");
assertUnique(dependencyGraph.materials, "id", "Материалы");
assertUnique(dependencyGraph.dependencies, "id", "Зависимости");
assertUnique(defects.items, "id", "Дефекты");
assertUnique(defects.items, "code", "Дефекты");
assertUnique(qualityCriteria.items, "id", "Критерии качества");
assertUnique(qualificationMatrix.items, "id", "Матрица квалификации");
assertUnique(contentVersions.entries, "versionId", "Версии контента");

const materialIds = new Set(dependencyGraph.materials.map((item) => item.id));
for (const operation of vehicleOperations.items) {
  assert(
    materialIds.has(operation.sourceMaterialKey),
    `Операция ${operation.id} ссылается на неизвестный материал`,
  );
}
for (const question of questionBank.items) {
  assert(
    materialIds.has(question.sourceMaterialKey),
    `Вопрос ${question.id} ссылается на неизвестный материал`,
  );
  assert(question.answerOptions.length === 0, `Для ${question.id} выдуманы варианты ответа`);
  assert(question.answerKey === null, `Для ${question.id} выдуман ключ ответа`);
  assert(
    question.safeForAutomatedAssessment === false,
    `${question.id} нельзя автоматически публиковать для оценки`,
  );
}
for (const dependency of dependencyGraph.dependencies) {
  assert(
    materialIds.has(dependency.prerequisiteMaterialId),
    `${dependency.id}: неизвестный prerequisiteMaterialId`,
  );
  assert(
    materialIds.has(dependency.dependentMaterialId),
    `${dependency.id}: неизвестный dependentMaterialId`,
  );
}

assert(
  dependencyGraph.crossCourseDependencies.length === 0,
  "Межкурсовые зависимости нельзя выводить без подтверждения заказчика",
);
assert(
  Object.values(testingPolicy.productRestrictions).every((value) => value === false),
  "Неполные данные тестов не должны запускать автоматические продуктовые решения",
);
assert(
  defects.items.every(
    (item) => item.automaticSanction === false && item.automaticRiskChange === false,
  ),
  "Дефекты источника не должны автоматически создавать санкции или риск",
);
assert(
  qualityCriteria.items.every((item) => item.automaticDecision === false),
  "Критерии качества требуют решения пользователя",
);
assert(
  qualificationMatrix.items.every(
    (item) =>
      item.attestationRequired === true &&
      item.coefficientChangeOwner === "hr" &&
      item.automaticPromotion === false,
  ),
  "Матрица квалификации нарушает согласованный процесс аттестации",
);

const sourceScale = qualityScales.items.find(
  (item) => item.code === "source_quality_mark_v1",
);
const practiceScale = qualityScales.items.find(
  (item) => item.code === "product_practice_score_v1",
);
assert(
  sourceScale?.range.minimum === 1 && sourceScale?.range.maximum === 5,
  "Исходная шкала качества должна быть 1–5",
);
assert(
  practiceScale?.range.minimum === 0 && practiceScale?.range.maximum === 10,
  "Продуктовая шкала практики должна быть 0–10",
);

assert(dictionaries.vehicleBrands.length === 19, "Ожидалось 19 марок автомобилей");
assert(dictionaries.vehicleModels.length === 39, "Ожидалось 39 моделей автомобилей");
assert(dictionaries.glossarySourceVersion === "unicraft-live-glossary-2026-07-30", "Не подключена актуальная версия словаря");
assert(dictionaries.materialDefects.length === 10, "Ожидалось 10 производственных дефектов плёнки");
assert(dictionaries.kitCodes.filter((item) => item.confirmationStatus === "confirmed_in_live_learning_source").length === 8, "Ожидалось 8 подтверждённых базовых комплектов");
assert(dictionaries.components.filter((item) => item.area === "exterior").length === 38, "Ожидалось 38 групп наружных элементов");
assert(dictionaries.components.filter((item) => item.area === "interior").length === 11, "Ожидалось 11 групп элементов салона");
assert(
  contentVersions.entries.every((entry) => entry.containsPersonalData === false),
  "В реестр версий не должны попадать персональные данные",
);

const allGeneratedText = (
  await Promise.all(files.map((file) => readFile(join(derivedDirectory, file), "utf8")))
).join("\n");
assert(
  !/(password|парол[ья]|authorization\s*:|bearer\s+|X-Amz-Signature)/i.test(
    allGeneratedText,
  ),
  "В производных данных обнаружен возможный секрет или подписанная ссылка",
);
assert(
  !/(0[–-]100|0 до 100)/i.test(allGeneratedText),
  "Обнаружена устаревшая шкала практики 0–100",
);

console.log(
  `Validated ${jsonFiles.length} JSON files, ${expectedCounts.learningMaterials} materials, ` +
    `${expectedCounts.learningDependencies} dependencies and ${expectedCounts.contentVersions} content versions.`,
);
