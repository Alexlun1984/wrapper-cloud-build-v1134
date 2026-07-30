import { createHash } from "node:crypto";
import { promises as fs } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const scriptDirectory = path.dirname(fileURLToPath(import.meta.url));
const repositoryRoot = path.resolve(scriptDirectory, "..");
const sourceRoot = path.join(repositoryRoot, "docs", "learning-source", "unicraft", "2026-07-23");
const manifestRoot = path.join(sourceRoot, "manifests");
const outputRoot = path.join(sourceRoot, "derived");
const glossaryAuditPath = path.join(
  repositoryRoot,
  "docs",
  "learning-source",
  "unicraft",
  "2026-07-30",
  "glossary-live-audit.json",
);

const SOURCE_VERSION = "unicraft-2026-07-23";
const DERIVED_VERSION = "learning-derived-2026-07-30-v2";
const GENERATED_AT = "2026-07-30T09:47:23+03:00";

async function readJson(filePath) {
  const payload = await fs.readFile(filePath, "utf8");
  return JSON.parse(payload.replace(/^\uFEFF/, ""));
}

const catalog = await readJson(path.join(manifestRoot, "course-catalog.json"));
const documentRegister = await readJson(path.join(manifestRoot, "document-register.json"));
const liveCourseMetadata = await readJson(
  path.join(manifestRoot, "live-course-metadata-2026-07-24.json"),
);
const glossaryAudit = await readJson(glossaryAuditPath);

await fs.mkdir(outputRoot, { recursive: true });

function canonicalize(value) {
  if (Array.isArray(value)) return value.map(canonicalize);
  if (value && typeof value === "object") {
    return Object.fromEntries(
      Object.keys(value)
        .sort()
        .map((key) => [key, canonicalize(value[key])]),
    );
  }
  return value;
}

function sha256(value) {
  const payload = typeof value === "string" || Buffer.isBuffer(value)
    ? value
    : JSON.stringify(canonicalize(value));
  return createHash("sha256").update(payload).digest("hex");
}

function csvCell(value) {
  if (value === null || value === undefined) return "";
  const text = Array.isArray(value)
    ? value.join("; ")
    : typeof value === "object"
      ? JSON.stringify(value)
      : String(value);
  return `"${text.replaceAll('"', '""')}"`;
}

function toCsv(headers, rows) {
  return `${[
    headers.map(csvCell).join(","),
    ...rows.map((row) => headers.map((header) => csvCell(row[header])).join(",")),
  ].join("\n")}\n`;
}

async function writeJson(fileName, value) {
  await fs.writeFile(path.join(outputRoot, fileName), `${JSON.stringify(value, null, 2)}\n`, "utf8");
}

async function writeCsv(fileName, headers, rows) {
  await fs.writeFile(path.join(outputRoot, fileName), toCsv(headers, rows), "utf8");
}

function sourceMaterialKey(course, lesson) {
  return `${course.slug}:${String(lesson.index + 1).padStart(3, "0")}`;
}

function sourceAvailability(state) {
  return state === "blockedlesson" ? "blocked_by_course_progress" : "available_in_source_session";
}

const liveCourseById = new Map(liveCourseMetadata.courses.map((course) => [course.id, course]));
const lessonRecords = catalog.courses.flatMap((course, courseIndex) =>
  course.lessons.map((lesson) => ({
    sourceVersion: SOURCE_VERSION,
    courseId: course.id,
    courseSlug: course.slug,
    courseTitle: course.title,
    courseOrder: courseIndex + 1,
    sourceCourseUrl: course.url,
    lessonNumber: lesson.index + 1,
    sourceMaterialKey: sourceMaterialKey(course, lesson),
    title: lesson.title.trim(),
    materialType: lesson.type,
    sourceState: lesson.state,
    availability: sourceAvailability(lesson.state),
  })),
);

const brandDefinitions = [
  { pattern: /^Dong\s*Feng\b/i, value: "DongFeng" },
  { pattern: /^FAW\b/i, value: "FAW" },
  { pattern: /^KIA\b/i, value: "Kia" },
  { pattern: /^Belgee\b/i, value: "Belgee" },
  { pattern: /^Geely\b/i, value: "Geely" },
  { pattern: /^Audi\b/i, value: "Audi" },
  { pattern: /^BYD\b/i, value: "BYD" },
  { pattern: /^Li\b/i, value: "Li Auto" },
  { pattern: /^Voyah\b/i, value: "Voyah" },
  { pattern: /^Zeekr\b/i, value: "Zeekr" },
  { pattern: /^Nissan\b/i, value: "Nissan" },
  { pattern: /^Hongqi\b/i, value: "Hongqi" },
  { pattern: /^Chery\b/i, value: "Chery" },
  { pattern: /^JAC\b/i, value: "JAC" },
  { pattern: /^Sollers\b/i, value: "Sollers" },
  { pattern: /^Haval\b/i, value: "Haval" },
  { pattern: /^Jetour\b/i, value: "Jetour" },
  { pattern: /^Skoda\b/i, value: "Skoda" },
  { pattern: /^Lada\b/i, value: "Lada" },
  { pattern: /^Bentley\b/i, value: "Bentley" },
  { pattern: /^BMW\b/i, value: "BMW" },
  { pattern: /^VW\b/i, value: "Volkswagen" },
];

const componentRules = [
  { code: "front_lighting", label: "Передняя оптика", pattern: /передн.*(?:оптик|фар)/i },
  { code: "fog_lamp", label: "Противотуманная фара", pattern: /птф|противотуман/i },
  { code: "hood", label: "Капот", pattern: /капот/i },
  { code: "fender_extension", label: "Расширитель арки", pattern: /расширител.*(?:арк|крыл)/i },
  { code: "front_fender", label: "Переднее крыло", pattern: /передн.*крыл|крыло переднее/i },
  { code: "rear_fender", label: "Заднее крыло", pattern: /задн.*крыл/i },
  { code: "fender", label: "Крыло", pattern: /крыл/i },
  { code: "windshield_pillar", label: "Стойка лобового стекла", pattern: /сто(?:йк|ек).*лобов/i },
  { code: "windshield_strip", label: "Полоса над лобовым стеклом", pattern: /полос.*над\s+лобов/i },
  { code: "front_bumper", label: "Передний бампер", pattern: /передн.*бампер/i },
  { code: "bumper_shelf", label: "Полка заднего бампера", pattern: /полк.*задн.*бампер/i },
  { code: "rear_bumper", label: "Задний бампер", pattern: /задн.*бампер/i },
  { code: "side_mirror", label: "Наружное зеркало", pattern: /наружн.*зеркал|боков.*зеркал|зеркал/i },
  { code: "door_sill", label: "Порог двери", pattern: /порог/i },
  { code: "door_card", label: "Дверная карта", pattern: /дверн.*карт/i },
  { code: "door", label: "Дверь", pattern: /двер/i },
  { code: "trunk_trim", label: "Обшивка крышки багажника", pattern: /обшивк.*крышк.*багаж/i },
  { code: "trunk_lid", label: "Крышка багажника", pattern: /крышк.*багаж/i },
  { code: "rear_lamp", label: "Задний фонарь", pattern: /задн.*фонар/i },
  { code: "rear_glass", label: "Заднее стекло", pattern: /задн.*стекл/i },
  { code: "side_glass", label: "Боковое стекло", pattern: /боков.*стекл/i },
  { code: "quarter_glass", label: "Задняя форточка", pattern: /форточ/i },
  { code: "multimedia_display", label: "Монитор мультимедиа", pattern: /монитор.*мультимедиа/i },
  { code: "selector_console", label: "Консоль селектора КПП", pattern: /консол.*кпп|селектор.*кпп/i },
  { code: "radiator_grille", label: "Решётка радиатора", pattern: /реш[её]тк.*радиатор/i },
  { code: "molding", label: "Молдинг", pattern: /молдинг/i },
  { code: "license_plate_frame", label: "Номерная рамка", pattern: /номерн.*рамк/i },
  { code: "emblem", label: "Эмблема или шильда", pattern: /эмблем|шильд/i },
  { code: "parking_sensor", label: "Парктроник", pattern: /парктроник/i },
  { code: "camera", label: "Камера кругового обзора", pattern: /камер.*обзор/i },
  { code: "lidar", label: "Лидар", pattern: /лидар/i },
  { code: "film_surface", label: "Поверхность плёнки", pattern: /дефект.*пл[её]нк/i },
];

const operationRules = [
  { code: "disassembly", label: "Демонтаж", pattern: /демонтаж/i },
  { code: "assembly", label: "Монтаж", pattern: /монтаж/i },
  { code: "preparation", label: "Подготовка", pattern: /подготов/i },
  { code: "positioning", label: "Позиционирование", pattern: /позиционир/i },
  { code: "forming", label: "Формование плёнки", pattern: /формован/i },
  { code: "installation", label: "Установка плёнки или элемента", pattern: /установк/i },
  { code: "wrapping", label: "Оклейка", pattern: /оклейк/i },
  { code: "cutting", label: "Резка или подрезка", pattern: /резан|подрез|прорез/i },
  { code: "defect_correction", label: "Устранение дефекта", pattern: /устранен|удален.*(?:воздуш|водн).*пузыр/i },
  { code: "adhesion_zone", label: "Работа с зоной прилегания", pattern: /зон.*прилеган/i },
  { code: "inspection", label: "Осмотр результата", pattern: /осмотр/i },
  { code: "maintenance", label: "Уход за инструментом", pattern: /уход|обслуживан/i },
  { code: "opening_mechanism", label: "Работа с механизмом открывания", pattern: /открыван/i },
  { code: "technology_feature", label: "Технологическая особенность", pattern: /особенност/i },
];

const scopeRules = [
  { code: "whole", label: "Целиком", pattern: /целиком/i },
  { code: "partial", label: "Частично", pattern: /частич/i },
  { code: "upper", label: "Верхняя часть", pattern: /верхн.*част/i },
  { code: "lower", label: "Нижняя часть", pattern: /нижн.*част/i },
  { code: "inner", label: "Внутренняя часть", pattern: /внутрен/i },
  { code: "outer", label: "Наружная часть", pattern: /наружн/i },
];

function matchRule(value, rules, fallback) {
  return rules.find((rule) => rule.pattern.test(value)) ?? fallback;
}

function parseVehicle(title) {
  for (const definition of brandDefinitions) {
    const match = title.match(definition.pattern);
    if (!match) continue;
    const remainder = title.slice(match[0].length).trim();
    const firstParenthesis = remainder.indexOf("(");
    const model = (firstParenthesis >= 0 ? remainder.slice(0, firstParenthesis) : remainder)
      .replace(/[.,;:]+$/, "")
      .trim();
    return {
      brand: definition.value,
      model: model || null,
      sourceVehicleLabel: `${match[0].trim()}${model ? ` ${model}` : ""}`.trim(),
    };
  }
  return { brand: null, model: null, sourceVehicleLabel: null };
}

const operationCourseSlugs = new Set(["09-vehicle-wrap-knowledge-base", "14-tinting"]);
const vehicleOperationCatalog = lessonRecords
  .filter((lesson) => operationCourseSlugs.has(lesson.courseSlug))
  .map((lesson, index) => {
    const vehicle = parseVehicle(lesson.title);
    const component = matchRule(lesson.title, componentRules, {
      code: "unclassified",
      label: "Требует классификации",
    });
    const operation = matchRule(lesson.title, operationRules, {
      code: "instruction",
      label: "Практическая инструкция",
    });
    const scope = matchRule(lesson.title, scopeRules, {
      code: "unspecified",
      label: "Не указан",
    });
    return {
      id: `VO-${String(index + 1).padStart(3, "0")}`,
      brand: vehicle.brand,
      model: vehicle.model,
      sourceVehicleLabel: vehicle.sourceVehicleLabel,
      componentCode: component.code,
      component: component.label,
      operationCode: operation.code,
      operation: operation.label,
      scopeCode: scope.code,
      scope: scope.label,
      title: lesson.title,
      materialType: lesson.materialType,
      availability: lesson.availability,
      sourceMaterialKey: lesson.sourceMaterialKey,
      sourceCourseId: lesson.courseId,
      sourceCourseTitle: lesson.courseTitle,
      sourceCourseUrl: lesson.sourceCourseUrl,
      extractionMethod: "rule_based_title_classification",
      reviewStatus: component.code === "unclassified" ? "requires_domain_review" : "title_parsed_requires_domain_review",
      sourceVersion: SOURCE_VERSION,
    };
  });

const practiceTemplateSpecs = [
  {
    courseSlug: "06-practical-trial",
    lessonNumber: 2,
    code: "trial_day_1_reflection",
    title: "Итоги первого дня тестового периода",
    checkpoint: "trial_day_1",
    responsibleRoles: ["employee", "curator"],
  },
  {
    courseSlug: "06-practical-trial",
    lessonNumber: 4,
    code: "trial_day_2_reflection",
    title: "Итоги второго дня тестового периода",
    checkpoint: "trial_day_2",
    responsibleRoles: ["employee", "curator"],
  },
  {
    courseSlug: "06-practical-trial",
    lessonNumber: 6,
    code: "trial_day_3_reflection",
    title: "Итоги третьего дня тестового периода",
    checkpoint: "trial_day_3",
    responsibleRoles: ["employee", "curator"],
  },
  {
    courseSlug: "06-practical-trial",
    lessonNumber: 8,
    code: "trial_day_4_reflection",
    title: "Итоги четвёртого дня тестового периода",
    checkpoint: "trial_day_4",
    responsibleRoles: ["employee", "curator"],
  },
  {
    courseSlug: "06-practical-trial",
    lessonNumber: 10,
    code: "trial_day_5_reflection",
    title: "Итоги пятого дня тестового периода",
    checkpoint: "trial_day_5",
    responsibleRoles: ["employee", "curator"],
  },
  {
    courseSlug: "06-practical-trial",
    lessonNumber: 12,
    code: "trial_exam_reflection",
    title: "Итоги экзаменационного дня тестового периода",
    checkpoint: "trial_exam",
    responsibleRoles: ["employee", "master", "curator"],
  },
  {
    courseSlug: "08-probation",
    lessonNumber: 2,
    code: "probation_day_1_reflection",
    title: "Итоги первого рабочего дня",
    checkpoint: "probation_day_1",
    responsibleRoles: ["employee", "curator"],
  },
  {
    courseSlug: "08-probation",
    lessonNumber: 4,
    code: "probation_day_2_reflection",
    title: "Итоги второго рабочего дня",
    checkpoint: "probation_day_2",
    responsibleRoles: ["employee", "curator"],
  },
  {
    courseSlug: "08-probation",
    lessonNumber: 7,
    code: "probation_day_14_plan_link",
    title: "Проверка ссылки на индивидуальный план развития",
    checkpoint: "probation_day_14",
    responsibleRoles: ["employee", "hr"],
    taskType: "link_verification",
  },
  {
    courseSlug: "08-probation",
    lessonNumber: 9,
    code: "probation_day_16_attestation_reflection",
    title: "Итоги практической аттестации шестнадцатого рабочего дня",
    checkpoint: "probation_day_16",
    responsibleRoles: ["employee", "master", "evaluator"],
    steps: [
      { order: 1, title: "Мастер-класс по полной оклейке капота", plannedMinutes: 60 },
      { order: 2, title: "Самостоятельная полная оклейка капота", plannedMinutes: 150 },
      { order: 3, title: "Проверка результата и разбор дефектов", plannedMinutes: 30 },
      { order: 4, title: "Повторная попытка при отдельном решении ответственного", plannedMinutes: 150, conditional: true },
      { order: 5, title: "Повторная проверка и обратная связь", plannedMinutes: 20, conditional: true },
      { order: 6, title: "Итоговый разбор с куратором", plannedMinutes: 10 },
    ],
  },
  {
    courseSlug: "13-staff-specialist-work",
    lessonNumber: 2,
    code: "staff_chatbot_interaction_evidence",
    title: "Пример взаимодействия с рабочим чат-ботом",
    checkpoint: "staff_tools_orientation",
    responsibleRoles: ["employee", "master"],
    taskType: "evidence_and_open_response",
  },
];

const lessonByKey = new Map(lessonRecords.map((lesson) => [
  `${lesson.courseSlug}:${lesson.lessonNumber}`,
  lesson,
]));

const practiceTaskTemplates = practiceTemplateSpecs.map((spec, index) => {
  const source = lessonByKey.get(`${spec.courseSlug}:${spec.lessonNumber}`);
  if (!source) throw new Error(`Source lesson not found for ${spec.code}`);
  const metadataOnly = source.availability === "blocked_by_course_progress";
  return {
    id: `PTT-${String(index + 1).padStart(3, "0")}`,
    code: spec.code,
    title: spec.title,
    taskType: spec.taskType ?? "reflection",
    checkpoint: spec.checkpoint,
    sourcePrompt: source.title,
    responsibleRoles: spec.responsibleRoles,
    requiredFields: spec.taskType === "link_verification"
      ? [
          { code: "developmentPlanUrl", type: "url", required: true },
          { code: "employeeComment", type: "text", required: true },
        ]
      : [
          { code: "employeeReflection", type: "text", required: true },
          { code: "questions", type: "text", required: false },
          { code: "responsibleComment", type: "text", required: true },
        ],
    evidencePolicy: {
      mediaRequired: spec.taskType === "evidence_and_open_response",
      allowedMediaTypes: spec.taskType === "evidence_and_open_response" ? ["image"] : [],
      maximumFiles: spec.taskType === "evidence_and_open_response" ? 5 : 0,
      requiresCustomerConfirmation: true,
    },
    steps: spec.steps ?? [],
    completionPolicy: {
      automaticCompletion: false,
      requiresResponsibleConfirmation: true,
      createsNextAttemptAutomatically: false,
    },
    sourceMaterialKey: source.sourceMaterialKey,
    sourceCourseId: source.courseId,
    sourceCourseTitle: source.courseTitle,
    sourceState: source.sourceState,
    sourceAvailability: source.availability,
    extractionStatus: metadataOnly ? "metadata_only_blocked_source" : "partially_structured_from_available_source",
    implementationStatus: "draft_requires_customer_approval",
    sourceVersion: SOURCE_VERSION,
  };
});

function classifyQuestion(title) {
  if (/зафиксируйте\s+(?:итоговые\s+)?выводы/i.test(title)) return "reflection";
  if (/прикрепите/i.test(title)) return "evidence_and_open_response";
  if (/проверьте\s+функционирование\s+ссылки/i.test(title)) return "link_verification";
  if (/сопоставьте/i.test(title)) return "matching";
  if (/сравните/i.test(title)) return "comparison";
  if (/выберите/i.test(title)) return "selection";
  if (/сделайте\s+расч[её]ты/i.test(title)) return "calculation";
  if (/дайте\s+ответы/i.test(title)) return "open_response";
  return "open_response";
}

const questionCandidates = lessonRecords.filter((lesson) =>
  lesson.materialType === "task"
  || /^(Выберите|Сопоставьте)/i.test(lesson.title),
);

const questionBank = questionCandidates.map((lesson, index) => {
  const questionType = classifyQuestion(lesson.title);
  const assessmentLike = ["matching", "selection", "calculation", "open_response", "comparison"].includes(questionType);
  return {
    id: `UQ-${String(index + 1).padStart(3, "0")}`,
    prompt: lesson.title,
    questionType,
    sourceMaterialType: lesson.materialType,
    answerOptions: [],
    answerKey: null,
    scoringRule: null,
    passThreshold: null,
    maximumAttempts: null,
    sourceMaterialKey: lesson.sourceMaterialKey,
    sourceCourseId: lesson.courseId,
    sourceCourseTitle: lesson.courseTitle,
    sourceState: lesson.sourceState,
    sourceAvailability: lesson.availability,
    detailStatus: "prompt_metadata_only",
    assessmentCandidate: assessmentLike,
    safeForAutomatedAssessment: false,
    requiresSubjectMatterReview: true,
    sourceVersion: SOURCE_VERSION,
  };
});

const testingPolicy = {
  version: DERIVED_VERSION,
  sourceVersion: SOURCE_VERSION,
  status: "draft_requires_customer_and_methodologist_approval",
  stateModel: ["viewed", "completed", "passed", "approved"],
  rules: [
    "Открытие материала не означает выполнение.",
    "Выполнение задания не означает успешную проверку знаний.",
    "Успешный учебный тест не является практической аттестацией или допуском к работе.",
    "Ответы, варианты, проходной балл и число попыток нельзя выдумывать при отсутствии исходных данных.",
    "Результат теста должен храниться отдельно от оценки практики и решения по аттестации.",
    "Публикация банка вопросов и ключей ответов требует проверки владельца учебного контента.",
  ],
  unknowns: [
    "answer_options",
    "answer_keys",
    "pass_thresholds",
    "maximum_attempts",
    "time_limits",
    "randomization_rules",
    "retake_cooldowns",
  ],
  productRestrictions: {
    automaticWorkAdmission: false,
    automaticCoefficientChange: false,
    automaticRiskCreation: false,
    usePersonalSourceProgress: false,
  },
};

const graphCourses = catalog.courses.map((course, index) => ({
  id: course.id,
  slug: course.slug,
  title: course.title,
  summary: liveCourseById.get(course.id)?.summary ?? null,
  order: index + 1,
  sourceUrl: course.url,
}));

const graphMaterials = lessonRecords.map((lesson) => ({
  id: lesson.sourceMaterialKey,
  courseId: lesson.courseId,
  order: lesson.lessonNumber,
  title: lesson.title,
  materialType: lesson.materialType,
  sourceState: lesson.sourceState,
  availability: lesson.availability,
}));

const graphDependencies = catalog.courses.flatMap((course) =>
  course.lessons.slice(1).map((lesson, index) => ({
    id: `DEP-${course.slug}-${String(index + 2).padStart(3, "0")}`,
    prerequisiteMaterialId: sourceMaterialKey(course, course.lessons[index]),
    dependentMaterialId: sourceMaterialKey(course, lesson),
    dependencyType: "sequential_inferred",
    enforcementStatus: "requires_platform_owner_confirmation",
    sourceEvidence: "portal_order_and_locked_state",
  })),
);

const learningDependencyGraph = {
  version: DERIVED_VERSION,
  sourceVersion: SOURCE_VERSION,
  generatedAt: GENERATED_AT,
  courses: graphCourses,
  materials: graphMaterials,
  dependencies: graphDependencies,
  crossCourseDependencies: [],
  limitations: [
    "Связи внутри курса выведены из порядка уроков и состояний портала.",
    "Межкурсовые зависимости в доступном источнике не определены.",
    "Граф нельзя использовать для автоматического допуска без подтверждения владельца процесса.",
  ],
};

const defects = [
  ["paint_damage", "Повреждение лакокрасочного покрытия", 15],
  ["loose_wrapped_edge", "Свободно висящий край на подвороте", 10],
  ["incorrect_corner_preparation", "Неправильная подготовка угла", 10],
  ["crooked_cut", "Кривой рез", 8],
  ["incorrect_joint", "Неправильный стык", 8],
  ["film_stretch_marks", "Растяжки плёнки", 7],
  ["air_bubbles", "Воздушные пузыри", 6],
  ["debris_under_film", "Мусор под плёнкой", 5],
  ["incorrect_template_positioning", "Неправильное позиционирование лекала", 5],
].map(([code, title, sourceReferenceHours], index) => ({
  id: `DEF-${String(index + 1).padStart(2, "0")}`,
  code,
  title,
  severity: "requires_expert_classification",
  evidenceRequired: true,
  sourceReferenceHours,
  sourceReferenceHoursUsage: "traceability_only",
  automaticSanction: false,
  automaticRiskChange: false,
  reviewStatus: "ocr_extracted_requires_domain_review",
  sourceMaterialId: "b535d7d0-b3e6-45c4-940a-8b373a6c190c",
  sourceVersion: SOURCE_VERSION,
}));

const qualityCriteria = [
  {
    code: "surface_integrity",
    title: "Целостность поверхности автомобиля",
    defectCodes: ["paint_damage"],
  },
  {
    code: "edge_and_corner_finish",
    title: "Качество подворотов и углов",
    defectCodes: ["loose_wrapped_edge", "incorrect_corner_preparation"],
  },
  {
    code: "cut_and_joint_accuracy",
    title: "Точность реза и стыков",
    defectCodes: ["crooked_cut", "incorrect_joint"],
  },
  {
    code: "film_surface_quality",
    title: "Состояние поверхности плёнки",
    defectCodes: ["film_stretch_marks", "air_bubbles", "debris_under_film"],
  },
  {
    code: "template_positioning",
    title: "Позиционирование лекала",
    defectCodes: ["incorrect_template_positioning"],
  },
].map((criterion, index) => ({
  id: `QC-${String(index + 1).padStart(2, "0")}`,
  ...criterion,
  mandatory: true,
  evidenceRequired: true,
  automaticDecision: false,
  reviewStatus: "derived_from_defect_catalog_requires_customer_approval",
  sourceVersion: SOURCE_VERSION,
}));

const qualityScales = [
  {
    code: "source_quality_mark_v1",
    title: "Экспертная отметка качества из учебного стандарта",
    range: { minimum: 1, maximum: 5, step: 1 },
    values: [
      { value: 1, meaning: "Грубые и мелкие дефекты, включая повреждение ЛКП; результат нельзя принимать или выдавать." },
      { value: 2, meaning: "Полный набор грубых и мелких дефектов; часть дефектов может быть неисправима." },
      { value: 3, meaning: "Грубые и мелкие дефекты с заметным эстетическим или практическим влиянием." },
      { value: 4, meaning: "Грубых дефектов нет; мелкие дефекты исправимы и не влияют на эксплуатацию." },
      { value: 5, meaning: "Аккуратная работа без грубых дефектов; замечания не влияют на внешний вид и использование." },
    ],
    purpose: "quality_inspection",
    automaticProductDecision: false,
    sourceVersion: SOURCE_VERSION,
  },
  {
    code: "product_practice_score_v1",
    title: "Согласованная оценка практического задания",
    range: { minimum: 0, maximum: 10, step: 1 },
    values: [],
    purpose: "practical_task_review",
    automaticProductDecision: false,
    sourceVersion: "product-contract-v0.9",
    note: "Хранится отдельно от экспертной отметки качества 1–5.",
  },
];

const qualificationMatrix = [
  {
    coefficient: 1,
    levelCode: "beginner",
    levelTitle: "Начинающий специалист",
    track: "anti_gravel",
    scope: "Оклейка до К3.1 включительно и передние крылья целиком на любых моделях.",
    decisionType: "exam_on_hire",
    evidenceRequirements: [],
  },
  {
    coefficient: 1,
    levelCode: "beginner",
    levelTitle: "Начинающий специалист",
    track: "vinyl",
    scope: "Оклейка до К3.1, передние крылья целиком и простое брендирование плоских поверхностей.",
    decisionType: "exam_on_hire",
    evidenceRequirements: [],
  },
  {
    coefficient: 1.05,
    levelCode: "young_specialist",
    levelTitle: "Молодой специалист",
    track: "anti_gravel",
    scope: "Оклейка до К6 включительно на автомобилях массового сегмента.",
    decisionType: "exam",
    evidenceRequirements: [{ type: "accepted_vehicle_jobs", minimum: 3 }],
  },
  {
    coefficient: 1.05,
    levelCode: "young_specialist",
    levelTitle: "Молодой специалист",
    track: "vinyl",
    scope: "Брендирование автомобилей со сложно-искривлёнными поверхностями.",
    decisionType: "exam",
    evidenceRequirements: [{ type: "accepted_vehicle_jobs", minimum: 3 }],
  },
  {
    coefficient: 1.1,
    levelCode: "professional",
    levelTitle: "Профессионал",
    track: "anti_gravel",
    scope: "К6 на премиальных автомобилях и полная оклейка автомобилей массового сегмента.",
    decisionType: "exam",
    evidenceRequirements: [
      { type: "accepted_k6_jobs", minimum: 2 },
      { type: "accepted_full_vehicle_jobs", minimum: 2 },
    ],
  },
  {
    coefficient: 1.1,
    levelCode: "professional",
    levelTitle: "Профессионал",
    track: "vinyl",
    scope: "Комплекты ЧГ и антихром; работа бригадиром с планированием, отчётностью и распределением задач.",
    decisionType: "exam",
    evidenceRequirements: [
      { type: "accepted_vehicle_jobs", minimum: 3 },
      { type: "team_leadership_months", minimum: 1 },
    ],
  },
  {
    coefficient: 1.15,
    levelCode: "master",
    levelTitle: "Мастер",
    track: "anti_gravel",
    scope: "Полная оклейка автомобилей премиального сегмента и работа бригадиром.",
    decisionType: "exam",
    evidenceRequirements: [
      { type: "accepted_full_premium_vehicle_jobs", minimum: 3 },
      { type: "team_leadership_months", minimum: 1 },
    ],
  },
  {
    coefficient: 1.15,
    levelCode: "master",
    levelTitle: "Мастер",
    track: "vinyl",
    scope: "Полное брендирование сложно-искривлённых автомобилей и помощь в адаптации макетов.",
    decisionType: "exam",
    evidenceRequirements: [{ type: "accepted_vehicle_jobs", minimum: 3 }],
  },
  {
    coefficient: 1.2,
    levelCode: "expert",
    levelTitle: "Эксперт",
    track: "anti_gravel",
    scope: "Работы любой сложности, проведение мастер-классов и обучение молодых специалистов.",
    decisionType: "interview",
    evidenceRequirements: [
      { type: "master_classes_delivered", minimum: 3 },
      { type: "employees_mentored", minimum: 2 },
    ],
  },
  {
    coefficient: 1.2,
    levelCode: "expert",
    levelTitle: "Эксперт",
    track: "vinyl",
    scope: "Работы любой сложности, проведение мастер-классов и обучение молодых специалистов.",
    decisionType: "interview",
    evidenceRequirements: [
      { type: "master_classes_delivered", minimum: 3 },
      { type: "employees_mentored", minimum: 1 },
    ],
  },
].map((row, index) => ({
  id: `QL-${String(index + 1).padStart(2, "0")}`,
  ...row,
  attestationRequired: true,
  coefficientChangeOwner: "hr",
  automaticPromotion: false,
  sourceDecisionNeedsConfirmation: true,
  sourceDocument: "Система коэффициентов оклейщиков",
  sourceVersion: SOURCE_VERSION,
  reviewStatus: "extracted_requires_customer_approval",
}));

const tools = [
  ["squeegee", "Ракель", "application"],
  ["water_squeegee", "Сгон для воды", "surface_preparation"],
  ["dispenser", "Диспенсер", "solution_application"],
  ["sprayer", "Распылитель", "solution_application"],
  ["knife", "Нож", "cutting"],
  ["snail_knife", "Нож-улитка", "cutting"],
  ["circle_cutter", "Циркуль для резки", "cutting"],
  ["tucking_tool", "Штопфер-гладилка", "edge_finishing"],
  ["trim_removal_set", "Набор съёмников обшивок и клипс", "disassembly"],
  ["masking_tape", "Малярная лента", "marking_and_protection"],
  ["air_wedge", "Пневмоклин", "fixation"],
  ["flashlight", "Фонарик", "inspection"],
  ["microfiber", "Микрофибра", "surface_preparation"],
  ["turbo_torch", "Турбогорелка", "heating"],
  ["heat_gun", "Промышленный фен", "heating"],
  ["air_blow_gun", "Продувочный пистолет", "drying"],
  ["turbo_dryer", "Турбосушка", "drying"],
  ["creeper", "Подкат", "access"],
  ["bench_vise", "Настольные тиски", "fixation"],
].map(([code, title, category]) => {
  const aliases = glossaryAudit.normalizationAliases.find((item) => item.canonical === title)?.aliases ?? [];
  return { code, title, category, aliases, sourceVersion: SOURCE_VERSION };
});

const uniqueObjects = (items, key) => [
  ...new Map(items.filter((item) => item[key]).map((item) => [item[key], item])).values(),
];

const domainDictionaries = {
  version: DERIVED_VERSION,
  sourceVersion: SOURCE_VERSION,
  glossarySourceVersion: glossaryAudit.version,
  generatedAt: GENERATED_AT,
  vehicleBrands: uniqueObjects(
    vehicleOperationCatalog.map((row) => ({ code: row.brand?.toLowerCase().replaceAll(" ", "_"), title: row.brand })),
    "title",
  ),
  vehicleModels: uniqueObjects(
    vehicleOperationCatalog
      .filter((row) => row.brand && row.model)
      .map((row) => ({
        code: `${row.brand}-${row.model}`.toLowerCase().replace(/[^a-zа-яё0-9]+/gi, "_"),
        brand: row.brand,
        title: row.model,
      })),
    "code",
  ),
  components: uniqueObjects([
    ...vehicleOperationCatalog.map((row) => ({ code: row.componentCode, title: row.component })),
    ...glossaryAudit.exteriorElements.map((title, index) => ({
      code: `exterior_${String(index + 1).padStart(2, "0")}`,
      title,
      area: "exterior",
      sourceVersion: glossaryAudit.version,
    })),
    ...glossaryAudit.interiorElements.map((title, index) => ({
      code: `interior_${String(index + 1).padStart(2, "0")}`,
      title,
      area: "interior",
      sourceVersion: glossaryAudit.version,
    })),
  ], "code"),
  operations: uniqueObjects(
    vehicleOperationCatalog.map((row) => ({ code: row.operationCode, title: row.operation })),
    "code",
  ),
  tools,
  filmTypes: glossaryAudit.filmTypes,
  kitCodes: [
    ...glossaryAudit.baseKits.map((kit) => ({
      code: kit.code,
      title: `Комплект ${kit.code}`,
      parts: kit.parts,
      confirmationStatus: "confirmed_in_live_learning_source",
    })),
    { code: "K6.1", title: "Комплект К6.1", confirmationStatus: "requires_catalog_owner_review" },
    { code: "FULL_VEHICLE", title: "Автомобиль целиком", confirmationStatus: "confirmed_in_qualification_source" },
  ],
  learningFormats: [
    { code: "self_study", title: "Самообучение" },
    { code: "master_class", title: "Мастер-класс" },
    { code: "paired_training", title: "Постоянное обучение в паре или команде" },
    { code: "periodic_audit", title: "Периодический аудит" },
  ],
  roles: [
    { code: "employee", title: "Сотрудник", practiceConfirmationAllowed: false },
    { code: "master", title: "Мастер", practiceConfirmationAllowed: true },
    { code: "mentor", title: "Наставник", practiceConfirmationAllowed: false },
    { code: "hr", title: "HR", coefficientChangeAllowed: true },
    { code: "evaluator", title: "Специалист по оценке", practiceConfirmationAllowed: false },
    { code: "content_owner", title: "Владелец учебного контента", publishingAllowed: true },
    { code: "safety_owner", title: "Ответственный за охрану труда", safetyApprovalAllowed: true },
  ],
  defects: defects.map(({ code, title }) => ({ code, title })),
  materialDefects: glossaryAudit.materialDefects,
  normalizationAliases: glossaryAudit.normalizationAliases,
  glossarySources: glossaryAudit.sources,
  governanceStatuses: [
    { code: "metadata_only", title: "Доступны только метаданные" },
    { code: "requires_domain_review", title: "Требуется проверка эксперта предметной области" },
    { code: "requires_customer_approval", title: "Требуется решение заказчика" },
    { code: "approved", title: "Утверждено владельцем данных" },
    { code: "retired", title: "Выведено из действия с сохранением истории" },
  ],
};

const documentByMaterial = new Map(
  documentRegister.map((document) => [
    `${document.courseId}:${Number(document.index) + 1}`,
    document,
  ]),
);

const contentVersionEntries = [
  ...catalog.courses.map((course, index) => {
    const live = liveCourseById.get(course.id);
    const content = {
      courseId: course.id,
      slug: course.slug,
      title: course.title,
      summary: live?.summary ?? null,
      order: index + 1,
    };
    return {
      versionId: `COURSE-${course.id}-${SOURCE_VERSION}`,
      entityType: "learning_course",
      entityId: course.id,
      sourceSystem: "unicraft",
      sourceVersion: SOURCE_VERSION,
      sourceUrl: course.url,
      title: course.title,
      contentHash: sha256(content),
      capturedAt: live?.capturedAt ?? liveCourseMetadata.capturedAt,
      extractionMethod: live ? "authenticated_dom_metadata" : "catalog_manifest",
      availability: "listed",
      reviewStatus: "metadata_reviewed",
      localArtifacts: [],
      supersedesVersionId: null,
      containsPersonalData: false,
    };
  }),
  ...lessonRecords.map((lesson) => {
    const document = documentByMaterial.get(`${lesson.courseId}:${lesson.lessonNumber}`);
    const localArtifacts = document
      ? [document.pdfPath, document.textPath].filter(Boolean).map((value) => value.replaceAll("\\", "/"))
      : [];
    const reviewStatus = document
      ? document.status
      : lesson.materialType === "task"
        ? "prompt_metadata_only"
        : lesson.materialType === "video"
          ? "video_title_metadata_only"
          : "metadata_only";
    return {
      versionId: `MATERIAL-${lesson.courseId}-${String(lesson.lessonNumber).padStart(3, "0")}-${SOURCE_VERSION}`,
      entityType: "learning_material",
      entityId: lesson.sourceMaterialKey,
      sourceSystem: "unicraft",
      sourceVersion: SOURCE_VERSION,
      sourceUrl: lesson.sourceCourseUrl,
      title: lesson.title,
      contentHash: sha256({
        courseId: lesson.courseId,
        lessonNumber: lesson.lessonNumber,
        title: lesson.title,
        materialType: lesson.materialType,
        sourceState: lesson.sourceState,
      }),
      capturedAt: catalog.exportedAt,
      extractionMethod: localArtifacts.length ? "local_artifact_and_catalog_metadata" : "catalog_metadata",
      availability: lesson.availability,
      reviewStatus,
      localArtifacts,
      supersedesVersionId: null,
      containsPersonalData: false,
    };
  }),
];

await writeJson("vehicle-operation-catalog.json", {
  version: DERIVED_VERSION,
  generatedAt: GENERATED_AT,
  sourceVersion: SOURCE_VERSION,
  items: vehicleOperationCatalog,
});
await writeCsv(
  "vehicle-operation-catalog.csv",
  [
    "id", "brand", "model", "componentCode", "component", "operationCode", "operation",
    "scopeCode", "scope", "title", "materialType", "availability", "sourceMaterialKey",
    "sourceCourseId", "reviewStatus",
  ],
  vehicleOperationCatalog,
);

await writeJson("practice-task-templates.json", {
  version: DERIVED_VERSION,
  generatedAt: GENERATED_AT,
  sourceVersion: SOURCE_VERSION,
  items: practiceTaskTemplates,
});
await writeCsv(
  "practice-task-templates.csv",
  [
    "id", "code", "title", "taskType", "checkpoint", "responsibleRoles", "sourcePrompt",
    "sourceMaterialKey", "sourceCourseTitle", "sourceAvailability", "extractionStatus",
    "implementationStatus",
  ],
  practiceTaskTemplates,
);

await writeJson("question-bank.json", {
  version: DERIVED_VERSION,
  generatedAt: GENERATED_AT,
  sourceVersion: SOURCE_VERSION,
  items: questionBank,
});
await writeCsv(
  "question-bank.csv",
  [
    "id", "prompt", "questionType", "sourceMaterialType", "sourceMaterialKey",
    "sourceCourseTitle", "sourceState", "sourceAvailability", "detailStatus",
    "assessmentCandidate", "safeForAutomatedAssessment", "requiresSubjectMatterReview",
  ],
  questionBank,
);
await writeJson("testing-policy.json", testingPolicy);

await writeJson("learning-dependency-graph.json", learningDependencyGraph);
await writeCsv(
  "learning-dependencies.csv",
  [
    "id", "prerequisiteMaterialId", "dependentMaterialId", "dependencyType",
    "enforcementStatus", "sourceEvidence",
  ],
  graphDependencies,
);

await writeJson("defect-catalog.json", {
  version: DERIVED_VERSION,
  generatedAt: GENERATED_AT,
  sourceVersion: SOURCE_VERSION,
  items: defects,
});
await writeCsv(
  "defect-catalog.csv",
  [
    "id", "code", "title", "severity", "evidenceRequired", "sourceReferenceHours",
    "sourceReferenceHoursUsage", "automaticSanction", "automaticRiskChange",
    "reviewStatus", "sourceMaterialId",
  ],
  defects,
);
await writeJson("quality-criteria.json", {
  version: DERIVED_VERSION,
  generatedAt: GENERATED_AT,
  sourceVersion: SOURCE_VERSION,
  items: qualityCriteria,
});
await writeJson("quality-scales.json", {
  version: DERIVED_VERSION,
  generatedAt: GENERATED_AT,
  items: qualityScales,
});

await writeJson("qualification-matrix.json", {
  version: DERIVED_VERSION,
  generatedAt: GENERATED_AT,
  sourceVersion: SOURCE_VERSION,
  items: qualificationMatrix,
});
await writeCsv(
  "qualification-matrix.csv",
  [
    "id", "coefficient", "levelCode", "levelTitle", "track", "scope", "decisionType",
    "evidenceRequirements", "attestationRequired", "coefficientChangeOwner",
    "automaticPromotion", "reviewStatus",
  ],
  qualificationMatrix,
);

await writeJson("domain-dictionaries.json", domainDictionaries);
await writeJson("content-version-register.json", {
  version: DERIVED_VERSION,
  generatedAt: GENERATED_AT,
  sourceVersion: SOURCE_VERSION,
  entries: contentVersionEntries,
});
await writeCsv(
  "content-version-register.csv",
  [
    "versionId", "entityType", "entityId", "sourceSystem", "sourceVersion", "sourceUrl",
    "title", "contentHash", "capturedAt", "extractionMethod", "availability", "reviewStatus",
    "localArtifacts", "supersedesVersionId", "containsPersonalData",
  ],
  contentVersionEntries,
);

const readme = `# Производные данные Unicraft: пункты 3–10

Версия: \`${DERIVED_VERSION}\`
Дата формирования: ${GENERATED_AT}
Исходный снимок: \`${SOURCE_VERSION}\`

Данные сформированы внутри той же папки, где хранится исходная выгрузка сайта.
Они предназначены для проектирования и наполнения приложения, но не заменяют
решения заказчика и владельцев процессов.

## Состав

| Пункт | Набор | Файлы | Количество |
|---:|---|---|---:|
| 3 | Автомобили, элементы и операции | \`vehicle-operation-catalog.json/.csv\` | ${vehicleOperationCatalog.length} |
| 4 | Шаблоны практических заданий | \`practice-task-templates.json/.csv\` | ${practiceTaskTemplates.length} |
| 5 | Реестр вопросов и политика тестов | \`question-bank.json/.csv\`, \`testing-policy.json\` | ${questionBank.length} |
| 6 | Граф последовательности обучения | \`learning-dependency-graph.json\`, \`learning-dependencies.csv\` | ${graphMaterials.length} узлов / ${graphDependencies.length} связей |
| 7 | Дефекты, критерии и шкалы качества | \`defect-catalog.json/.csv\`, \`quality-criteria.json\`, \`quality-scales.json\` | ${defects.length} дефектов / ${qualityCriteria.length} критериев |
| 8 | Матрица квалификации | \`qualification-matrix.json/.csv\` | ${qualificationMatrix.length} строк |
| 9 | Справочники предметной области | \`domain-dictionaries.json\` | ${domainDictionaries.vehicleBrands.length} марок / ${domainDictionaries.vehicleModels.length} моделей |
| 10 | Версии и происхождение контента | \`content-version-register.json/.csv\` | ${contentVersionEntries.length} записей |

## Статусы достоверности

- \`metadata_only\` — доступно только название или структура материала;
- \`blocked_by_course_progress\` — материал был закрыт последовательностью портала;
- \`requires_domain_review\` — классификация получена из названия и требует проверки эксперта;
- \`requires_customer_approval\` — правило нельзя включать в исполняемую бизнес-логику без решения заказчика;
- \`automatic* = false\` — источник не запускает санкцию, риск, допуск или повышение коэффициента автоматически.

## Важные ограничения

1. Личный прогресс, баллы, учётные данные и подписанные ссылки на видео не сохранены.
2. Вопросы не содержат выдуманных вариантов и ключей ответов.
3. Внутрикурсовые зависимости выведены из порядка и состояний уроков; межкурсовые связи неизвестны.
4. Шкала качества 1–5 хранится отдельно от продуктовой оценки практики 0–10.
5. Нормо-часы сохранены только для трассировки источника и не используются для финансовых расчётов.
6. Матрица коэффициентов не повышает сотрудника автоматически: нужна аттестация и отдельное действие HR.
7. Из 15 курсов, заявленных интерфейсом программы, в списке видны 14; расхождение требует проверки владельца источника.

## Перегенерация

\`\`\`powershell
node .\\scripts\\build-learning-derived-data.mjs
node .\\scripts\\validate-learning-derived-data.mjs
\`\`\`
`;

await fs.writeFile(path.join(outputRoot, "README.md"), readme, "utf8");

const generatedFiles = [
  "README.md",
  "vehicle-operation-catalog.json",
  "vehicle-operation-catalog.csv",
  "practice-task-templates.json",
  "practice-task-templates.csv",
  "question-bank.json",
  "question-bank.csv",
  "testing-policy.json",
  "learning-dependency-graph.json",
  "learning-dependencies.csv",
  "defect-catalog.json",
  "defect-catalog.csv",
  "quality-criteria.json",
  "quality-scales.json",
  "qualification-matrix.json",
  "qualification-matrix.csv",
  "domain-dictionaries.json",
  "content-version-register.json",
  "content-version-register.csv",
];

const outputAssets = [];
for (const fileName of generatedFiles) {
  const payload = await fs.readFile(path.join(outputRoot, fileName));
  outputAssets.push({
    fileName,
    relativePath: `derived/${fileName}`,
    sizeBytes: payload.length,
    sha256: sha256(payload),
  });
}

const sourceManifestNames = [
  "course-catalog.json",
  "course-index.csv",
  "document-register.json",
  "asset-register.json",
  "live-course-metadata-2026-07-24.json",
];
const sourceAssets = [];
for (const fileName of sourceManifestNames) {
  const payload = await fs.readFile(path.join(manifestRoot, fileName));
  sourceAssets.push({
    fileName,
    relativePath: `manifests/${fileName}`,
    sizeBytes: payload.length,
    sha256: sha256(payload),
  });
}
{
  const payload = await fs.readFile(glossaryAuditPath);
  sourceAssets.push({
    fileName: path.basename(glossaryAuditPath),
    relativePath: "../2026-07-30/glossary-live-audit.json",
    sizeBytes: payload.length,
    sha256: sha256(payload),
  });
}

await writeJson("derived-register.json", {
  version: DERIVED_VERSION,
  generatedAt: GENERATED_AT,
  sourceVersion: SOURCE_VERSION,
  sources: sourceAssets,
  outputs: outputAssets,
  counts: {
    vehicleOperations: vehicleOperationCatalog.length,
    practiceTaskTemplates: practiceTaskTemplates.length,
    questionItems: questionBank.length,
    learningMaterials: graphMaterials.length,
    learningDependencies: graphDependencies.length,
    defects: defects.length,
    qualityCriteria: qualityCriteria.length,
    qualificationRows: qualificationMatrix.length,
    contentVersions: contentVersionEntries.length,
  },
});

console.log(`Generated ${generatedFiles.length + 1} learning-derived files in ${outputRoot}`);
