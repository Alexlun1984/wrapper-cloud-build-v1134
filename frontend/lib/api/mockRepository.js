// @ts-check

import { API_CONTRACT_VERSION } from "./contracts.js";
import { createMockDataSet, getFixtureEmployeeIds, getFixturePracticalTaskIds } from "./adapters.js";
import { ErrorCode, RepositoryError } from "./errors.js";
import { buildEmployeeLearningProgress } from "../employeeLearningProgress.js";
import { createDefaultCoefficientLevels } from "../coefficientCatalog.js";
import { learningMaterials } from "../learningMaterials.js";
import { createDefaultLearningCatalog } from "../learningCatalogAdmin.js";
import { createDefaultLearningTests, redactLearningTest } from "../learningTests.js";
import { unicraftMediaFiles } from "../unicraftMediaCatalog.js";
import { unicraftTranscriptContent } from "../unicraftTranscriptContent.js";
import {
  AttestationStatus,
  PracticeDecision,
  PracticeStatus,
  RiskStatus,
  StageStatus,
  UserRole,
  businessRules,
  employeeProfileReferences,
  statusLabels,
} from "./statuses.js";

let requestSequence = 0;
let operationSequence = 0;

/** @template T @param {T} value @returns {T} */
function clone(value) {
  return JSON.parse(JSON.stringify(value));
}

function now() {
  return new Date().toISOString();
}

function nextRequestId() {
  requestSequence += 1;
  return `mock-request-${String(requestSequence).padStart(4, "0")}`;
}

function nextOperationId() {
  operationSequence += 1;
  return `mock-operation-${String(operationSequence).padStart(4, "0")}`;
}

/** @template T @param {T} data */
function envelope(data) {
  return {
    data: clone(data),
    meta: {
      contractVersion: API_CONTRACT_VERSION,
      requestId: nextRequestId(),
      generatedAt: now(),
      source: "mock",
    },
  };
}

/** @param {number} milliseconds */
function wait(milliseconds) {
  return milliseconds > 0 ? new Promise((resolve) => setTimeout(resolve, milliseconds)) : Promise.resolve();
}

/** @param {number} score @param {{ minimum: number, maximum: number }} range */
function assertScore(score, range) {
  if (!Number.isInteger(score) || score < range.minimum || score > range.maximum) {
    throw new RepositoryError(
      ErrorCode.VALIDATION,
      `Оценка должна быть целым числом от ${range.minimum} до ${range.maximum}.`,
      422,
      { score, range },
    );
  }
}

/** @param {{ version: number }} entity @param {number} expectedVersion */
function assertVersion(entity, expectedVersion) {
  if (expectedVersion !== entity.version) {
    throw new RepositoryError(
      ErrorCode.CONFLICT,
      "Карточка была изменена. Обновите данные и повторите действие.",
      409,
      { expectedVersion, actualVersion: entity.version },
    );
  }
}

/** @param {any} task @param {import("./contracts.js").ReviewActor} actor */
function assertAssignedReviewer(task, actor) {
  if (businessRules.practiceReview.assignedReviewerOnly && actor.id !== task.assignedReviewer.id) {
    throw new RepositoryError(
      ErrorCode.FORBIDDEN,
      `Практику может оценить только назначенный проверяющий ${task.assignedReviewer.displayName}.`,
      403,
      { reviewerId: actor.id, assignedReviewerId: task.assignedReviewer.id },
    );
  }
  if (task.assignedReviewer.role && actor.role !== task.assignedReviewer.role) {
    throw new RepositoryError(ErrorCode.FORBIDDEN, "Роль пользователя не совпадает с ролью назначенного проверяющего.", 403);
  }
}

function isAssignedMentor(actor, employeeId) {
  return actor?.role === UserRole.MASTER
    || (actor?.role === UserRole.EMPLOYEE
      && actor.isMentor === true
      && actor.menteeIds?.includes(employeeId));
}

/** @param {any} employee */
function assertEmployeeAccess(employee) {
  if (employee.archived || employee.access?.blocked || businessRules.employeeProfile.blockedStatuses.includes(employee.employmentStatus)) {
    throw new RepositoryError(
      employee.archived ? "employee_archived" : "access_blocked",
      employee.archived
        ? "Карточка сотрудника удалена и недоступна для изменений."
        : (employee.access?.reason || "Доступ сотрудника заблокирован его кадровым статусом."),
      employee.archived ? 409 : 403,
      { employeeId: employee.id, employmentStatus: employee.employmentStatus },
    );
  }
}

function assertHR(actor, message = "Операция доступна только HR.") {
  if (![UserRole.HR, UserRole.ADMIN].includes(actor.role)) {
    throw new RepositoryError(ErrorCode.FORBIDDEN, message, 403);
  }
}

function validateStageFields(input) {
  if (!input.title.trim() || input.title.trim().length > 200) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Название этапа обязательно и не должно превышать 200 символов.", 422);
  }
  if (input.description.trim().length > 2000) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Описание этапа не должно превышать 2000 символов.", 422);
  }
  if (!Number.isInteger(input.position) || input.position < 1 || input.position > 1000
    || !Number.isInteger(input.durationDays) || input.durationDays < 1 || input.durationDays > 3650) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Проверьте позицию и длительность этапа.", 422);
  }
  if (input.reason.trim().length < 10 || input.reason.trim().length > 1000) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Причина изменения должна содержать 10–1000 символов.", 422);
  }
}

const allowedSkillCategories = new Set(["safety", "preparation", "application", "finishing", "quality", "soft", "leadership"]);
const allowedSkillLevels = new Set(["basic", "intermediate", "advanced", "expert"]);
const allowedSkillEvidence = new Set(["photo", "video", "checklist", "practical_review", "attestation"]);

function normalizeSkillList(items) {
  const unique = new Map();
  for (const item of items) {
    const normalized = item.trim();
    if (normalized && !unique.has(normalized.toLowerCase())) unique.set(normalized.toLowerCase(), normalized);
  }
  return [...unique.values()];
}

function validateSkillFields(input) {
  if (!input.title.trim() || input.title.trim().length > 200 || input.description.trim().length > 2000) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Проверьте название и описание навыка.", 422);
  }
  if (!allowedSkillCategories.has(input.category) || !allowedSkillLevels.has(input.level)) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Проверьте категорию и уровень навыка.", 422);
  }
  if (!Number.isInteger(input.position) || input.position < 1 || input.position > 1000
    || !Number.isInteger(input.validityDays) || input.validityDays < 0 || input.validityDays > 3650) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Проверьте позицию и срок действия навыка.", 422);
  }
  const criteria = normalizeSkillList(input.criteria);
  const evidenceTypes = normalizeSkillList(input.evidenceTypes);
  if (criteria.length < 1 || criteria.length > 20 || criteria.some((item) => item.length > 300)) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Укажите от 1 до 20 корректных критериев навыка.", 422);
  }
  if (evidenceTypes.length < 1 || evidenceTypes.length > 5 || evidenceTypes.some((item) => !allowedSkillEvidence.has(item))) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Проверьте допустимые типы доказательств.", 422);
  }
  if (input.reason.trim().length < 10 || input.reason.trim().length > 1000) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Причина изменения должна содержать 10–1000 символов.", 422);
  }
  return { criteria, evidenceTypes };
}

const allowedLearningMaterialTypes = new Set([
  "text", "video_summary", "ocr_document", "checklist", "quality_standard", "safety_instruction",
]);

function assertLearningMaterialReason(reason) {
  const length = String(reason ?? "").trim().length;
  if (length < 10 || length > 1000) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Причина изменения должна содержать 10–1000 символов.", 422);
  }
}

function validateLearningMaterialInput(input) {
  assertLearningMaterialReason(input.reason);
  if (!/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(input.slug)
    || !input.courseId?.trim() || !/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(input.courseSlug)
    || !input.courseTitle?.trim() || !input.category?.trim() || !input.title?.trim()) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Проверьте название, slug и данные курса.", 422);
  }
  if (!allowedLearningMaterialTypes.has(input.materialType)
    || !["draft", "reviewed"].includes(input.reviewStatus)
    || !Number.isInteger(input.position) || input.position < 1 || input.position > 10000
    || !Number.isInteger(input.estimatedMinutes) || input.estimatedMinutes < 1 || input.estimatedMinutes > 600) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Проверьте тип, статус, позицию и длительность материала.", 422);
  }
  if (!Array.isArray(input.content) || input.content.length < 1 || input.content.length > 100
    || !input.sourceMaterialKey?.trim() || !input.sourceVersion?.trim()) {
    throw new RepositoryError(ErrorCode.VALIDATION, "Добавьте содержание материала.", 422);
  }
}

async function passwordDigest(password) {
  const bytes = new TextEncoder().encode(password);
  const digest = await globalThis.crypto.subtle.digest("SHA-256", bytes);
  return Array.from(new Uint8Array(digest), (value) => value.toString(16).padStart(2, "0")).join("");
}

export class MockDevelopmentRepository {
  /** @param {{ latencyMs?: number }=} options */
  constructor(options = {}) {
    this.latencyMs = options.latencyMs ?? 120;
    this.state = createMockDataSet();
    const stageCreatedAt = "2026-07-24T00:00:00Z";
    this.state.coefficients = createDefaultCoefficientLevels();
    this.state.learningMaterials = clone(learningMaterials);
    const learningCatalog = createDefaultLearningCatalog();
    this.state.learningCourses = clone(learningCatalog.courses);
    this.state.learningLessons = clone(learningCatalog.lessons);
    this.state.learningTests = clone(createDefaultLearningTests());
    this.state.learningTestAttempts = {};
    this.state.learningProgress = {};
    this.state.practiceRequests = [];
    this.state.notifications = [];
    this.state.users = [
      { id: "EMP-011", email: "employee@wrapper.local", role: UserRole.EMPLOYEE, displayName: "Смирнов Вячеслав Игоревич", status: "active", linkedEmployeeId: "EMP-011", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "EMP-040", email: "master@wrapper.local", role: UserRole.MASTER, displayName: "Орлов Денис Сергеевич", status: "active", linkedEmployeeId: "EMP-040", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "EMP-036", email: "curator@wrapper.local", role: UserRole.CURATOR, displayName: "Козлов Денис Васильевич", status: "active", linkedEmployeeId: "EMP-036", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "HR-01", email: "hr@wrapper.local", role: UserRole.HR, displayName: "Елена Соколова", status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "ADMIN-01", email: "admin@wrapper.local", role: UserRole.ADMIN, displayName: "Администратор", status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "STUDENT-01", email: "student@wrapper.local", role: UserRole.STUDENT, displayName: "Дмитрий Волков", status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
    ];
    this.state.students = [
      {
        id: "STUDENT-01", fullName: "Дмитрий Волков", email: "student@wrapper.local", phone: "",
        curatorId: "EMP-036", curatorName: "Козлов Денис Васильевич", stage: "theory", status: "in_progress",
        notes: "", enrolledAt: stageCreatedAt, version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt,
      },
      {
        id: "STUDENT-02", fullName: "Анна Кузнецова", email: "student2@wrapper.local", phone: "",
        curatorId: "EMP-036", curatorName: "Козлов Денис Васильевич", stage: "theory", status: "in_progress",
        notes: "", enrolledAt: stageCreatedAt, version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt,
      },
      {
        id: "STUDENT-03", fullName: "Игорь Соловьёв", email: "student3@wrapper.local", phone: "",
        curatorId: "EMP-036", curatorName: "Козлов Денис Васильевич", stage: "practicum", status: "in_progress",
        notes: "", enrolledAt: stageCreatedAt, version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt,
      },
    ];
    this.state.studentTasks = [
      {
        id: "STUDENT-TASK-1", studentId: "STUDENT-01", curatorId: "EMP-036",
        title: "Повторить технику безопасности перед практикумом", skillTag: "safety", dueAt: "",
        status: "assigned", attempt: 1, evidenceComment: "", evidenceSubmittedAt: "",
        reviewResult: "", reviewComment: "", reviewedBy: "", reviewedAt: "",
        version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt,
      },
      {
        id: "STUDENT-TASK-2", studentId: "STUDENT-02", curatorId: "EMP-036",
        title: "Изучить материалы по теории плёнок", skillTag: "theory", dueAt: "",
        status: "assigned", attempt: 1, evidenceComment: "", evidenceSubmittedAt: "",
        reviewResult: "", reviewComment: "", reviewedBy: "", reviewedAt: "",
        version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt,
      },
      {
        id: "STUDENT-TASK-3", studentId: "STUDENT-03", curatorId: "EMP-036",
        title: "Отработать прямой рез на учебном стенде", skillTag: "cutting", dueAt: "",
        status: "submitted", attempt: 1, evidenceComment: "Отработал 20 резов, границу с ЛКП не задевал.", evidenceSubmittedAt: stageCreatedAt,
        reviewResult: "", reviewComment: "", reviewedBy: "", reviewedAt: "",
        version: 2, createdAt: stageCreatedAt, updatedAt: stageCreatedAt,
      },
    ];
    this.state.studentTaskSeq = 3;
    this.state.registrations = [];
    this.state.registrationSeq = 0;
    this.state.news = [
      { id: "NEWS-SEED-1", date: "24.07.2026", text: "Обновлён стандарт качества оклейки — добавлены примеры дефектов 4 и 5 категории.", important: true, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "NEWS-SEED-2", date: "21.07.2026", text: "В каталог этапов добавлено «Развитие наставничества» для коэффициента 1,15+.", important: false, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
    ];
    this.state.settings = {
      tenantId: "TENANT-DEMO",
      tenantName: "VINYLSTUDIO Team",
      branches: clone(employeeProfileReferences.branches),
      masters: clone(employeeProfileReferences.masters),
      featureFlags: { practiceRequestsBoard: true, learningTests: true, unicraftCatalog: true },
      version: 1,
      updatedAt: stageCreatedAt,
    };
    this.isReadOnly = false;
    this.usesDevelopmentBearerToken = false;
  }

  async pause() {
    await wait(this.latencyMs);
  }

  listEmployeeIds() {
    return getFixtureEmployeeIds();
  }

  listPracticalTaskIds() {
    return getFixturePracticalTaskIds();
  }

  /** @param {import("./contracts.js").EmployeeListFilters=} filters */
  async getEmployees(filters = {}) {
    await this.pause();
    const query = filters.query?.trim().toLowerCase() ?? "";
    const scope = filters.scope ?? "all";
    const includeArchived = Boolean(filters.includeArchived);
    const allItems = this.state.employees;
    const activeItems = allItems.filter((employee) => !employee.archived);
    const sourceItems = includeArchived ? allItems : activeItems;
    const items = sourceItems.filter((employee) => {
      const searchable = [
        employee.displayName,
        employee.id,
        employee.stage.title,
        employee.nextStep.scenario,
      ].join(" ").toLowerCase();
      const matchesQuery = !query || searchable.includes(query);
      const matchesScope = scope === "all"
        || (scope === "risk" && employee.risk.isInRiskZone)
        || (scope === "ready" && employee.coefficient.eligibleAfterAttestation);
      return matchesQuery && matchesScope;
    }).sort((left, right) => left.displayName.localeCompare(right.displayName, "ru"));

    return envelope({
      items,
      total: items.length,
      summary: {
        total: activeItems.length,
        risk: activeItems.filter((employee) => employee.risk.isInRiskZone).length,
        overdue: activeItems.filter((employee) => employee.stage.status === "overdue").length,
        readyAfterAttestation: activeItems.filter((employee) => employee.coefficient.eligibleAfterAttestation).length,
      },
    });
  }

  /** @param {string} id */
  async getEmployee(id) {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === id);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { id });
    return envelope(employee);
  }

  /** @param {string} employeeId */
  async getEmployeeLearningProgress(employeeId) {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { employeeId });
    this.state.learningProgress[employeeId] ??= buildEmployeeLearningProgress(employeeId);
    return envelope(this.state.learningProgress[employeeId]);
  }

  async getMyLearningProgress(employeeId) { return this.getEmployeeLearningProgress(employeeId); }

  async completeLearningLesson(employeeId, input) {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404);
    this.state.learningProgress[employeeId] ??= buildEmployeeLearningProgress(employeeId);
    const progress = this.state.learningProgress[employeeId];
    assertVersion(progress, input.expectedVersion);
    const lesson = progress.courses.flatMap((course) => course.lessons).find((item) => item.id === input.lessonId);
    if (!lesson) throw new RepositoryError(ErrorCode.NOT_FOUND, "Урок не найден.", 404);
    if (lesson.status !== "completed") {
      lesson.status = "completed"; lesson.viewedAt ||= now(); lesson.completedAt = now(); progress.version += 1; progress.updatedAt = now();
      for (const course of progress.courses) {
        course.completedLessons = course.lessons.filter((item) => item.status === "completed").length;
        course.totalLessons = course.lessons.length;
        course.progressPercent = course.totalLessons ? Math.floor(course.completedLessons * 100 / course.totalLessons) : 0;
        course.status = course.completedLessons === course.totalLessons ? "completed" : course.completedLessons ? "in_progress" : "not_started";
      }
      progress.summary.completedLessons = progress.courses.reduce((sum, course) => sum + course.completedLessons, 0);
      progress.summary.totalLessons = progress.courses.reduce((sum, course) => sum + course.totalLessons, 0);
      progress.summary.completedCourses = progress.courses.filter((course) => course.status === "completed").length;
      progress.summary.progressPercent = progress.summary.totalLessons ? Math.floor(progress.summary.completedLessons * 100 / progress.summary.totalLessons) : 0;
    }
    return envelope({ operationId: `mock-learning-${Date.now()}`, status: "completed", entityId: lesson.id, version: progress.version, progress });
  }

  async getLearningCourses() { await this.pause(); return envelope({ items: [...this.state.learningCourses].sort((a,b)=>a.position-b.position), total: this.state.learningCourses.length }); }
  async getLearningLessons(courseId = "") { await this.pause(); const items=this.state.learningLessons.filter((item)=>!courseId||item.courseId===courseId).sort((a,b)=>a.position-b.position); return envelope({items,total:items.length}); }
  async updateLearningCourse(id,input) { await this.pause(); const item=this.state.learningCourses.find((entry)=>entry.id===id); if(!item)throw new RepositoryError(ErrorCode.NOT_FOUND,"Курс не найден.",404); assertVersion(item,input.expectedVersion); if(input.reason.trim().length<10)throw new RepositoryError(ErrorCode.VALIDATION,"Укажите основание не короче 10 символов.",422); Object.assign(item,{title:input.title.trim(),summary:input.summary.trim(),position:Number(input.position),version:item.version+1,updatedAt:now()}); return envelope({operationId:`mock-course-${Date.now()}`,status:"completed",entityId:id,version:item.version}); }
  async updateLearningLesson(id,input) { await this.pause(); const item=this.state.learningLessons.find((entry)=>entry.id===id); if(!item)throw new RepositoryError(ErrorCode.NOT_FOUND,"Урок не найден.",404); assertVersion(item,input.expectedVersion); if(!this.state.learningMaterials.some((material)=>material.id===input.materialId&&material.status==="active"))throw new RepositoryError(ErrorCode.VALIDATION,"Выберите активный материал.",422); if(input.reason.trim().length<10)throw new RepositoryError(ErrorCode.VALIDATION,"Укажите основание не короче 10 символов.",422); Object.assign(item,{title:input.title.trim(),position:Number(input.position),materialId:input.materialId,required:Boolean(input.required),version:item.version+1,updatedAt:now()}); return envelope({operationId:`mock-lesson-${Date.now()}`,status:"completed",entityId:id,version:item.version}); }

  async getLearningTests(courseId = "", audience = "admin") {
    await this.pause();
    const items = this.state.learningTests
      .filter((item) => (!courseId || item.courseId === courseId)
        && (audience !== "employee" || item.status === "published"))
      .map((item) => audience === "employee" ? redactLearningTest(item) : item);
    return envelope({ items, total: items.length });
  }

  async createLearningTest(input) {
    await this.pause();
    if (this.state.learningTests.some((item) => item.id === input.id)) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Тест с таким ID уже существует.", 409);
    }
    const timestamp = now();
    const item = { ...clone(input), reason: undefined, version: 1, createdAt: timestamp, updatedAt: timestamp };
    this.state.learningTests.push(item);
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: item.id, version: 1 });
  }

  async updateLearningTest(id, input) {
    await this.pause();
    const item = this.state.learningTests.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Тест не найден.", 404);
    assertVersion(item, input.expectedVersion);
    const { reason: _reason, expectedVersion: _expectedVersion, ...fields } = clone(input);
    Object.assign(item, fields, { version: item.version + 1, updatedAt: now() });
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: id, version: item.version });
  }

  async getLearningTestAttempts(employeeId, testId = "") {
    await this.pause();
    const items = (this.state.learningTestAttempts[employeeId] ?? [])
      .filter((item) => !testId || item.testId === testId)
      .sort((left, right) => right.attemptNumber - left.attemptNumber);
    return envelope({ items, total: items.length });
  }

  async submitLearningTestAttempt(employeeId, input) {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404);
    const test = this.state.learningTests.find((item) => item.id === input.testId && item.status === "published");
    if (!test) throw new RepositoryError(ErrorCode.NOT_FOUND, "Тест не найден.", 404);
    assertVersion(test, input.testVersion);
    this.state.learningProgress[employeeId] ??= buildEmployeeLearningProgress(employeeId);
    const progress = this.state.learningProgress[employeeId];
    const course = progress.courses.find((item) => item.courseId === test.courseId);
    if (!course) throw new RepositoryError(ErrorCode.FORBIDDEN, "Тест не входит в назначенное обучение.", 403);
    if (course.lessons.some((lesson) => lesson.required && lesson.status !== "completed")) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Сначала завершите все обязательные уроки курса.", 409);
    }
    const testProgress = course.tests.find((item) => item.id === test.id);
    const attemptCount = testProgress?.attemptCount ?? 0;
    if (attemptCount >= test.maximumAttempts) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Доступные попытки теста исчерпаны.", 409);
    }
    const answers = new Map(input.answers.map((item) => [item.questionId, item.optionId]));
    if (test.questions.some((question) => !answers.has(question.id))) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Ответьте на все вопросы теста.", 422);
    }
    const correctAnswers = test.questions.filter(
      (question) => answers.get(question.id) === question.correctOptionId,
    ).length;
    const scorePercent = Math.floor(correctAnswers * 100 / test.questions.length);
    const submittedAt = now();
    const attempt = {
      id: `LTA-${employeeId}-${test.id}-${attemptCount + 1}`,
      employeeId,
      testId: test.id,
      courseId: test.courseId,
      attemptNumber: attemptCount + 1,
      status: scorePercent >= test.passPercent ? "passed" : "failed",
      scorePercent,
      correctAnswers,
      totalQuestions: test.questions.length,
      submittedAt,
    };
    this.state.learningTestAttempts[employeeId] ??= [];
    this.state.learningTestAttempts[employeeId].push(attempt);
    if (testProgress) {
      Object.assign(testProgress, {
        status: attempt.status,
        scorePercent,
        attemptCount: attempt.attemptNumber,
        submittedAt,
        requiresSubjectMatterReview: false,
      });
    } else {
      course.tests.push({
        id: test.id,
        title: test.title,
        questionType: "single_choice",
        status: attempt.status,
        scorePercent,
        attemptCount: attempt.attemptNumber,
        submittedAt,
        requiresSubjectMatterReview: false,
      });
    }
    progress.summary.testsRecorded = progress.courses
      .flatMap((item) => item.tests)
      .filter((item) => ["passed", "failed", "reviewed"].includes(item.status)).length;
    progress.summary.testsAwaitingReview = progress.courses
      .flatMap((item) => item.tests)
      .filter((item) => item.status === "submitted").length;
    progress.policy.passThresholdsConfigured = true;
    progress.version += 1;
    progress.updatedAt = submittedAt;
    return envelope({
      attempt,
      attemptsRemaining: Math.max(test.maximumAttempts - attempt.attemptNumber, 0),
      progress,
    });
  }

  async getCoefficients() {
    await this.pause();
    const items = [...this.state.coefficients].sort((left, right) => left.position - right.position);
    return envelope({ items, total: items.length });
  }

  /** @param {string} id */
  async getCoefficient(id) {
    await this.pause();
    const item = this.state.coefficients.find((coefficient) => coefficient.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Коэффициент не найден.", 404, { id });
    return envelope(item);
  }

  async getLearningMaterials(filters = {}) {
    await this.pause();
    const query = String(filters.query ?? "").trim().toLowerCase();
    const items = this.state.learningMaterials.filter((item) => {
      if (!filters.includeArchived && item.status === "archived") return false;
      if (filters.courseId && item.courseId !== filters.courseId) return false;
      if (filters.category && item.category !== filters.category) return false;
      if (filters.materialType && item.materialType !== filters.materialType) return false;
      const searchable = [item.title, item.summary, item.courseTitle, item.category, ...item.tags].join(" ").toLowerCase();
      return !query || searchable.includes(query);
    });
    return envelope({ items, total: items.length });
  }

  async getLearningMaterial(id) {
    await this.pause();
    const item = this.state.learningMaterials.find((material) => material.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Учебный материал не найден.", 404);
    return envelope(item);
  }

  async createLearningMaterial(input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Управлять учебными материалами может только HR.");
    const id = input.id.trim().toUpperCase();
    validateLearningMaterialInput(input);
    if (!/^[A-Z0-9][A-Z0-9_-]{2,79}$/.test(id)
      || this.state.learningMaterials.some((item) => item.id === id || item.slug === input.slug || item.sourceMaterialKey === input.sourceMaterialKey)) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Материал с такими данными уже существует.", 422);
    }
    const timestamp = now();
    const item = { ...clone(input), id, reason: undefined, status: "active", version: 1, createdAt: timestamp, updatedAt: timestamp };
    this.state.learningMaterials.push(item);
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({ eventId: `${operationId}-learning-material`, operationId,
      entityType: "learning_material", entityId: id, action: "learning_material_created",
      actor: clone(actor), occurredAt: timestamp, metadata: { reason: input.reason, before: null, after: clone(item) } });
    return envelope({ operationId, status: "completed", entityId: id, version: 1 });
  }

  async updateLearningMaterial(id, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Управлять учебными материалами может только HR.");
    const item = this.state.learningMaterials.find((material) => material.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Учебный материал не найден.", 404);
    if (item.status === "archived") throw new RepositoryError(ErrorCode.CONFLICT, "Архивный материал нельзя редактировать.", 409);
    assertVersion(item, input.expectedVersion);
    validateLearningMaterialInput(input);
    if (this.state.learningMaterials.some((current) => current.id !== id
      && (current.slug === input.slug || current.sourceMaterialKey === input.sourceMaterialKey))) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Материал с такими данными уже существует.", 422);
    }
    const before = clone(item);
    const { reason, expectedVersion, ...fields } = clone(input);
    Object.assign(item, fields, { version: item.version + 1, updatedAt: now() });
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({ eventId: `${operationId}-learning-material`, operationId,
      entityType: "learning_material", entityId: id, action: "learning_material_updated",
      actor: clone(actor), occurredAt: item.updatedAt, metadata: { reason, before, after: clone(item) } });
    return envelope({ operationId, status: "completed", entityId: id, version: item.version });
  }

  async archiveLearningMaterial(id, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Управлять учебными материалами может только HR.");
    const item = this.state.learningMaterials.find((material) => material.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Учебный материал не найден.", 404);
    assertVersion(item, input.expectedVersion);
    assertLearningMaterialReason(input.reason);
    if (item.status === "archived") throw new RepositoryError(ErrorCode.CONFLICT, "Материал уже находится в архиве.", 409);
    const before = clone(item);
    item.status = "archived"; item.reviewStatus = "retired"; item.version += 1; item.updatedAt = now();
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({ eventId: `${operationId}-learning-material`, operationId,
      entityType: "learning_material", entityId: id, action: "learning_material_archived",
      actor: clone(actor), occurredAt: item.updatedAt, metadata: { reason: input.reason.trim(), before, after: clone(item) } });
    return envelope({ operationId, status: "completed", entityId: id, version: item.version, archived: true });
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").CoefficientLabelUpdateInput} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async updateCoefficientLabel(id, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Редактировать названия коэффициентов может только HR.");
    const item = this.state.coefficients.find((coefficient) => coefficient.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Коэффициент не найден.", 404, { id });
    assertVersion(item, input.expectedVersion);
    const label = input.label.trim();
    const reason = input.reason.trim();
    if (!label || label.length > 120) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Название обязательно и не должно превышать 120 символов.", 422);
    }
    if (reason.length < 10 || reason.length > 1000) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Причина изменения должна содержать 10–1000 символов.", 422);
    }
    if (label === item.label) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Новое название совпадает с текущим.", 422);
    }
    const before = clone(item);
    item.label = label;
    item.version += 1;
    item.updatedAt = now();
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({
      eventId: `${operationId}-coefficient`, operationId, entityType: "coefficient_level",
      entityId: id, action: "coefficient_label_updated", actor: clone(actor), occurredAt: item.updatedAt,
      metadata: { reason, before, after: clone(item) },
    });
    return envelope({ operationId, status: "completed", entityId: id, version: item.version });
  }

  /** @param {{ includeArchived?: boolean }=} filters */
  async getStages(filters = {}) {
    await this.pause();
    const items = this.state.stages
      .filter((stage) => filters.includeArchived || stage.status !== "archived")
      .sort((left, right) => left.position - right.position || left.id.localeCompare(right.id));
    return envelope({ items, total: items.length });
  }

  /** @param {string} id */
  async getStage(id) {
    await this.pause();
    const stage = this.state.stages.find((item) => item.id === id);
    if (!stage) throw new RepositoryError(ErrorCode.NOT_FOUND, "Этап не найден.", 404, { id });
    return envelope(stage);
  }

  /**
   * @param {import("./contracts.js").StageCreateInput} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async createStage(input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Создавать этапы может только HR.");
    const id = input.id.trim().toUpperCase();
    const code = input.code.trim().toUpperCase();
    if (!/^[A-Z0-9][A-Z0-9_-]{2,63}$/.test(id) || !code) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Проверьте ID и код этапа.", 422);
    }
    if (this.state.stages.some((stage) => stage.id === id || stage.code.toLowerCase() === code.toLowerCase())) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Этап с таким ID или кодом уже существует.", 409);
    }
    validateStageFields(input);
    const timestamp = now();
    const stage = {
      id, code, title: input.title.trim(), description: input.description.trim(),
      position: input.position, durationDays: input.durationDays, status: "active",
      version: 1, createdAt: timestamp, updatedAt: timestamp,
    };
    this.state.stages.push(stage);
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({
      eventId: `${operationId}-stage`, operationId, entityType: "development_stage",
      entityId: id, action: "stage_created", actor: clone(actor), occurredAt: timestamp,
      metadata: { reason: input.reason.trim(), after: clone(stage) },
    });
    return envelope({ operationId, status: "completed", entityId: id, version: 1 });
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").StageUpdateInput} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async updateStage(id, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Редактировать этапы может только HR.");
    const stage = this.state.stages.find((item) => item.id === id);
    if (!stage) throw new RepositoryError(ErrorCode.NOT_FOUND, "Этап не найден.", 404, { id });
    assertVersion(stage, input.expectedVersion);
    if (stage.status === "archived") throw new RepositoryError(ErrorCode.CONFLICT, "Архивный этап нельзя редактировать.", 409);
    if (!["active", "inactive"].includes(input.status)) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Статус этапа должен быть active или inactive.", 422);
    }
    validateStageFields(input);
    const before = clone(stage);
    Object.assign(stage, {
      title: input.title.trim(), description: input.description.trim(), position: input.position,
      durationDays: input.durationDays, status: input.status, updatedAt: now(),
    });
    if (["title", "description", "position", "durationDays", "status"].every((field) => JSON.stringify(before[field]) === JSON.stringify(stage[field]))) {
      Object.assign(stage, before);
      throw new RepositoryError(ErrorCode.VALIDATION, "В этапе нет изменений для сохранения.", 422);
    }
    stage.version += 1;
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({
      eventId: `${operationId}-stage`, operationId, entityType: "development_stage",
      entityId: id, action: "stage_updated", actor: clone(actor), occurredAt: stage.updatedAt,
      metadata: { reason: input.reason.trim(), before, after: clone(stage) },
    });
    return envelope({ operationId, status: "completed", entityId: id, version: stage.version });
  }

  /**
   * @param {string} id
   * @param {{ reason: string, expectedVersion: number }} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async archiveStage(id, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Архивировать этапы может только HR.");
    const stage = this.state.stages.find((item) => item.id === id);
    if (!stage) throw new RepositoryError(ErrorCode.NOT_FOUND, "Этап не найден.", 404, { id });
    assertVersion(stage, input.expectedVersion);
    if (input.reason.trim().length < 10) throw new RepositoryError(ErrorCode.VALIDATION, "Укажите основание архивирования не короче 10 символов.", 422);
    if (this.state.employees.some((employee) => employee.stage?.id === id || employee.stage?.title === stage.title)) {
      throw new RepositoryError("stage_in_use", "Этап используется в карточках сотрудников и не может быть архивирован.", 409);
    }
    if (stage.status === "archived") throw new RepositoryError(ErrorCode.CONFLICT, "Этап уже находится в архиве.", 409);
    const before = clone(stage);
    stage.status = "archived";
    stage.version += 1;
    stage.updatedAt = now();
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({
      eventId: `${operationId}-stage`, operationId, entityType: "development_stage",
      entityId: id, action: "stage_archived", actor: clone(actor), occurredAt: stage.updatedAt,
      metadata: { reason: input.reason.trim(), before, after: clone(stage) },
    });
    return envelope({ operationId, status: "completed", entityId: id, version: stage.version, archived: true });
  }

  /** @param {{ includeArchived?: boolean }=} filters */
  async getSkills(filters = {}) {
    await this.pause();
    const items = this.state.skills
      .filter((skill) => filters.includeArchived || skill.status !== "archived")
      .sort((left, right) => left.position - right.position || left.id.localeCompare(right.id));
    return envelope({ items, total: items.length });
  }

  /** @param {string} id */
  async getSkill(id) {
    await this.pause();
    const skill = this.state.skills.find((item) => item.id === id);
    if (!skill) throw new RepositoryError(ErrorCode.NOT_FOUND, "Навык не найден.", 404, { id });
    return envelope(skill);
  }

  /**
   * @param {import("./contracts.js").SkillCreateInput} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async createSkill(input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Создавать навыки может только HR.");
    const id = input.id.trim().toUpperCase();
    const code = input.code.trim().toUpperCase();
    if (!/^[A-Z0-9][A-Z0-9_-]{2,63}$/.test(id) || !code) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Проверьте ID и код навыка.", 422);
    }
    if (this.state.skills.some((skill) => skill.id === id || skill.code.toLowerCase() === code.toLowerCase())) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Навык с таким ID или кодом уже существует.", 409);
    }
    const { criteria, evidenceTypes } = validateSkillFields(input);
    const timestamp = now();
    const skill = {
      id, code, title: input.title.trim(), description: input.description.trim(),
      category: input.category, level: input.level, criteria, evidenceTypes,
      validityDays: input.validityDays, position: input.position, status: "active",
      version: 1, createdAt: timestamp, updatedAt: timestamp,
    };
    this.state.skills.push(skill);
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({
      eventId: `${operationId}-skill`, operationId, entityType: "skill",
      entityId: id, action: "skill_created", actor: clone(actor), occurredAt: timestamp,
      metadata: { reason: input.reason.trim(), after: clone(skill) },
    });
    return envelope({ operationId, status: "completed", entityId: id, version: 1 });
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").SkillUpdateInput} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async updateSkill(id, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Редактировать навыки может только HR.");
    const skill = this.state.skills.find((item) => item.id === id);
    if (!skill) throw new RepositoryError(ErrorCode.NOT_FOUND, "Навык не найден.", 404, { id });
    assertVersion(skill, input.expectedVersion);
    if (skill.status === "archived") throw new RepositoryError(ErrorCode.CONFLICT, "Архивный навык нельзя редактировать.", 409);
    if (!["active", "inactive"].includes(input.status)) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Статус навыка должен быть active или inactive.", 422);
    }
    const { criteria, evidenceTypes } = validateSkillFields(input);
    const before = clone(skill);
    Object.assign(skill, {
      title: input.title.trim(), description: input.description.trim(),
      category: input.category, level: input.level, criteria, evidenceTypes,
      validityDays: input.validityDays, position: input.position, status: input.status, updatedAt: now(),
    });
    if (["title", "description", "category", "level", "criteria", "evidenceTypes", "validityDays", "position", "status"]
      .every((field) => JSON.stringify(before[field]) === JSON.stringify(skill[field]))) {
      Object.assign(skill, before);
      throw new RepositoryError(ErrorCode.VALIDATION, "В навыке нет изменений для сохранения.", 422);
    }
    skill.version += 1;
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({
      eventId: `${operationId}-skill`, operationId, entityType: "skill",
      entityId: id, action: "skill_updated", actor: clone(actor), occurredAt: skill.updatedAt,
      metadata: { reason: input.reason.trim(), before, after: clone(skill) },
    });
    return envelope({ operationId, status: "completed", entityId: id, version: skill.version });
  }

  /**
   * @param {string} id
   * @param {{ reason: string, expectedVersion: number }} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async archiveSkill(id, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Архивировать навыки может только HR.");
    const skill = this.state.skills.find((item) => item.id === id);
    if (!skill) throw new RepositoryError(ErrorCode.NOT_FOUND, "Навык не найден.", 404, { id });
    assertVersion(skill, input.expectedVersion);
    if (input.reason.trim().length < 10) throw new RepositoryError(ErrorCode.VALIDATION, "Укажите основание архивирования не короче 10 символов.", 422);
    const usedByKit = this.state.skillKits.some((kit) => kit.status !== "archived" && kit.skillIds.includes(id));
    const usedByEmployee = this.state.employees.some((employee) => employee.skills?.some((item) => item.id === id));
    if (usedByKit || usedByEmployee) {
      throw new RepositoryError("skill_in_use", "Навык связан с комплектом или карточкой сотрудника и не может быть архивирован.", 409);
    }
    if (skill.status === "archived") throw new RepositoryError(ErrorCode.CONFLICT, "Навык уже находится в архиве.", 409);
    const before = clone(skill);
    skill.status = "archived";
    skill.version += 1;
    skill.updatedAt = now();
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({
      eventId: `${operationId}-skill`, operationId, entityType: "skill",
      entityId: id, action: "skill_archived", actor: clone(actor), occurredAt: skill.updatedAt,
      metadata: { reason: input.reason.trim(), before, after: clone(skill) },
    });
    return envelope({ operationId, status: "completed", entityId: id, version: skill.version, archived: true });
  }

  async getSkillKits() {
    await this.pause();
    const items = [...this.state.skillKits].sort((left, right) => left.position - right.position || left.id.localeCompare(right.id));
    return envelope({ items, total: items.length });
  }

  /** @param {string} id */
  async getSkillKit(id) {
    await this.pause();
    const kit = this.state.skillKits.find((item) => item.id === id);
    if (!kit) throw new RepositoryError(ErrorCode.NOT_FOUND, "Комплект навыков не найден.", 404, { id });
    return envelope(kit);
  }

  /** @param {{ includeArchived?: boolean }=} filters */
  async getTeams(filters = {}) {
    await this.pause();
    const items = this.state.teams
      .filter((team) => filters.includeArchived || team.status !== "archived")
      .sort((left, right) => left.branchId.localeCompare(right.branchId) || left.id.localeCompare(right.id));
    return envelope({ items, total: items.length });
  }

  /** @param {string} id */
  async getTeam(id) {
    await this.pause();
    const team = this.state.teams.find((item) => item.id === id);
    if (!team) throw new RepositoryError(ErrorCode.NOT_FOUND, "Команда не найдена.", 404, { id });
    return envelope(team);
  }

  /**
   * @param {{ id: string, title: string, branchId: string, masterId: string, reason: string }} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async createTeam(input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Создавать команды может только HR.");
    const id = input.id.trim().toUpperCase();
    if (!/^[A-Z0-9][A-Z0-9_-]{2,63}$/.test(id)) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Проверьте ID команды.", 422);
    }
    if (this.state.teams.some((team) => team.id === id)) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Команда с таким ID уже существует.", 409);
    }
    const branch = employeeProfileReferences.branches.find((item) => item.id === input.branchId);
    const master = employeeProfileReferences.masters.find((item) => item.id === input.masterId);
    if (!branch || !master) throw new RepositoryError(ErrorCode.VALIDATION, "Неизвестный филиал или наставник.", 422);
    if (input.reason.trim().length < 10) throw new RepositoryError(ErrorCode.VALIDATION, "Причина изменения должна содержать 10–1000 символов.", 422);
    if (!input.title.trim() || input.title.trim().length > 200) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Название команды обязательно и не должно превышать 200 символов.", 422);
    }
    const timestamp = now();
    const team = {
      id, title: input.title.trim(), branchId: branch.id, branchTitle: branch.title,
      masterId: master.id, master: { id: master.id, role: UserRole.MASTER, displayName: master.displayName },
      status: "active", version: 1, createdAt: timestamp, updatedAt: timestamp,
    };
    this.state.teams.push(team);
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({
      eventId: `${operationId}-team`, operationId, entityType: "team",
      entityId: id, action: "team_created", actor: clone(actor), occurredAt: timestamp,
      metadata: { reason: input.reason.trim(), after: clone(team) },
    });
    return envelope({ operationId, status: "completed", entityId: id, version: 1 });
  }

  /**
   * @param {string} id
   * @param {{ title: string, branchId: string, masterId: string, status: string, reason: string, expectedVersion: number }} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async updateTeam(id, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Редактировать команды может только HR.");
    const team = this.state.teams.find((item) => item.id === id);
    if (!team) throw new RepositoryError(ErrorCode.NOT_FOUND, "Команда не найдена.", 404, { id });
    assertVersion(team, input.expectedVersion);
    if (team.status === "archived") throw new RepositoryError(ErrorCode.CONFLICT, "Архивную команду нельзя редактировать.", 409);
    if (!["active", "inactive"].includes(input.status)) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Статус команды должен быть active или inactive.", 422);
    }
    const branch = employeeProfileReferences.branches.find((item) => item.id === input.branchId);
    const master = employeeProfileReferences.masters.find((item) => item.id === input.masterId);
    if (!branch || !master) throw new RepositoryError(ErrorCode.VALIDATION, "Неизвестный филиал или наставник.", 422);
    if (input.reason.trim().length < 10) throw new RepositoryError(ErrorCode.VALIDATION, "Причина изменения должна содержать 10–1000 символов.", 422);
    if (!input.title.trim() || input.title.trim().length > 200) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Название команды обязательно и не должно превышать 200 символов.", 422);
    }
    const before = clone(team);
    Object.assign(team, {
      title: input.title.trim(), branchId: branch.id, branchTitle: branch.title,
      masterId: master.id, master: { id: master.id, role: UserRole.MASTER, displayName: master.displayName },
      status: input.status, updatedAt: now(),
    });
    if (["title", "branchId", "masterId", "status"].every((field) => JSON.stringify(before[field]) === JSON.stringify(team[field]))) {
      Object.assign(team, before);
      throw new RepositoryError(ErrorCode.VALIDATION, "В команде нет изменений для сохранения.", 422);
    }
    team.version += 1;
    if (before.masterId !== team.masterId) {
      for (const employee of this.state.employees) {
        if (employee.archived || employee.teamId !== id) continue;
        const previousMasterId = employee.assignedMaster?.id;
        employee.assignedMaster = { id: team.masterId, role: UserRole.MASTER, displayName: team.master.displayName };
        if (previousMasterId === team.masterId) continue;
        for (const task of this.state.practicalTasks) {
          if (task.employee.id !== employee.id || task.status === PracticeStatus.CLOSED || task.assignedReviewer.id === team.masterId) continue;
          task.assignedReviewer = { id: team.masterId, role: UserRole.MASTER, displayName: team.master.displayName };
          task.version += 1;
        }
      }
    }
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({
      eventId: `${operationId}-team`, operationId, entityType: "team",
      entityId: id, action: "team_updated", actor: clone(actor), occurredAt: team.updatedAt,
      metadata: { reason: input.reason.trim(), before, after: clone(team) },
    });
    return envelope({ operationId, status: "completed", entityId: id, version: team.version });
  }

  /**
   * @param {string} id
   * @param {{ reason: string, expectedVersion: number }} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async archiveTeam(id, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Архивировать команды может только HR.");
    const team = this.state.teams.find((item) => item.id === id);
    if (!team) throw new RepositoryError(ErrorCode.NOT_FOUND, "Команда не найдена.", 404, { id });
    assertVersion(team, input.expectedVersion);
    if (input.reason.trim().length < 10) throw new RepositoryError(ErrorCode.VALIDATION, "Укажите основание архивирования не короче 10 символов.", 422);
    if (this.state.employees.some((employee) => !employee.archived && employee.teamId === id)) {
      throw new RepositoryError("team_in_use", "Команда используется в карточках сотрудников и не может быть архивирована.", 409);
    }
    if (team.status === "archived") throw new RepositoryError(ErrorCode.CONFLICT, "Команда уже находится в архиве.", 409);
    const before = clone(team);
    team.status = "archived";
    team.version += 1;
    team.updatedAt = now();
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({
      eventId: `${operationId}-team`, operationId, entityType: "team",
      entityId: id, action: "team_archived", actor: clone(actor), occurredAt: team.updatedAt,
      metadata: { reason: input.reason.trim(), before, after: clone(team) },
    });
    return envelope({ operationId, status: "completed", entityId: id, version: team.version, archived: true });
  }

  /**
   * @param {import("./contracts.js").CreateEmployeeInput} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async createEmployee(input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    if (![UserRole.HR, UserRole.ADMIN].includes(actor.role)) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Создавать карточки сотрудников могут только HR и администратор.", 403);
    }
    const id = input.id.trim();
    if (!/^[A-Z0-9][A-Z0-9_-]{2,31}$/.test(id)) {
      throw new RepositoryError(ErrorCode.VALIDATION, "ID должен содержать 3–32 допустимых символа.", 422);
    }
    if (this.state.employees.some((item) => item.id === id)) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Сотрудник с таким ID уже существует.", 409);
    }
    if (![input.displayName, input.branchId, input.employmentStatus, input.jobTitle].every((value) => value.trim())) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Заполните обязательные поля сотрудника.", 422);
    }
    if (!Number.isFinite(input.initialCoefficient) || input.initialCoefficient < 0 || input.initialCoefficient > 10) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Начальный коэффициент должен быть от 0 до 10.", 422);
    }
    const createdAt = now();
    this.state.employees.push({
      id,
      displayName: input.displayName.trim(),
      branchId: input.branchId.trim(),
      employmentStatus: input.employmentStatus.trim(),
      jobTitle: input.jobTitle.trim(),
      version: 1,
      archived: false,
      developmentPlan: { id: "", title: "Не назначена", status: "not_assigned", version: 0 },
      stage: {
        title: "Этап не назначен", status: StageStatus.NOT_STARTED, statusLabel: "Не назначен",
        progressPercent: 0, plannedEndDate: null, position: 0, total: 0,
      },
      coefficient: {
        current: input.initialCoefficient, target: input.initialCoefficient, version: 1,
        history: [], eligibleAfterAttestation: false,
        attestation: {
          status: AttestationStatus.NOT_READY, statusLabel: statusLabels.attestation[AttestationStatus.NOT_READY],
          score: null, comment: "", recordedBy: null, version: 1, history: [],
        },
      },
      practice: {
        summary: "Не назначена", status: PracticeStatus.NOT_REQUIRED,
        statusLabel: statusLabels.practice[PracticeStatus.NOT_REQUIRED], failedChecks: 0,
      },
      shift: { statusLabel: "Не открыта" },
      risk: {
        status: RiskStatus.NO_RISK, statusLabel: statusLabels.risk[RiskStatus.NO_RISK],
        severity: "safe", reason: "—", owner: "HR", isInRiskZone: false, source: "none",
      },
      nextStep: { description: "Назначить программу развития", owner: "HR", scenario: "Новый сотрудник" },
      skills: [], reviewHistory: [], createdAt, updatedAt: createdAt,
    });
    return envelope({
      operationId: nextOperationId(), status: "completed", entityId: id,
      version: 1, stageStatus: StageStatus.NOT_STARTED, riskStatus: RiskStatus.NO_RISK,
    });
  }

  /**
   * @param {string} employeeId
   * @param {import("./contracts.js").EmployeeProfileUpdateInput} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async updateEmployeeProfile(employeeId, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { employeeId });
    if (employee.archived) {
      throw new RepositoryError("employee_archived", "Карточка сотрудника удалена и недоступна для изменений.", 409);
    }
    if (![UserRole.HR, UserRole.ADMIN].includes(actor.role)) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Редактировать анкету сотрудника могут только HR и администратор.", 403);
    }
    employee.version ??= 1;
    assertVersion(employee, input.expectedVersion);
    const lastName = input.lastName.trim();
    const firstName = input.firstName.trim();
    const patronymic = input.patronymic.trim();
    const reason = input.reason.trim();
    if (!lastName || !firstName || lastName.length > 100 || firstName.length > 100 || patronymic.length > 100) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Фамилия и имя обязательны; длина каждого поля — до 100 символов.", 422);
    }
    if (reason.length < businessRules.employeeProfile.minimumReasonLength) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Укажите основание изменения не короче 10 символов.", 422);
    }
    const branch = employeeProfileReferences.branches.find((item) => item.id === input.branchId);
    const status = employeeProfileReferences.statuses.find((item) => item.code === input.employmentStatus);
    const job = employeeProfileReferences.jobTitles.find((item) => item.code === input.jobTitle);
    if (!branch || !status || !job) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Выбран неизвестный филиал, статус или должность.", 422);
    }
    const teamId = String(input.teamId ?? branch.teamId).trim() || branch.teamId;
    const team = this.state.teams.find((item) => item.id === teamId);
    if (!team || team.status === "archived") {
      throw new RepositoryError(ErrorCode.VALIDATION, "Неизвестная или архивная команда.", 422);
    }
    if (team.branchId !== branch.id) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Команда должна относиться к выбранному филиалу.", 422);
    }
    const before = clone(employee);
    const previousMasterId = employee.assignedMaster?.id;
    const displayName = [lastName, firstName, patronymic].filter(Boolean).join(" ");
    Object.assign(employee, {
      lastName, firstName, patronymic, displayName,
      branchId: branch.id, branchTitle: branch.title, teamId: team.id, teamTitle: team.title,
      assignedMaster: { id: team.masterId, role: UserRole.MASTER, displayName: team.master.displayName },
      employmentStatus: status.code, employmentStatusLabel: status.title,
      jobTitle: job.code, jobTitleLabel: job.title,
    });
    const blocked = businessRules.employeeProfile.blockedStatuses.includes(status.code);
    employee.access = {
      blocked,
      reason: status.code === "suspended" ? "Доступ приостановлен HR." : status.code === "dismissed" ? "Сотрудник уволен." : "",
      updatedAt: now(),
    };
    employee.learningAccessBlocked = blocked;
    employee.practice.operationsBlocked = blocked;
    employee.version += 1;
    employee.updatedAt = now();

    let reassigned = 0;
    if (previousMasterId !== team.masterId) {
      for (const task of this.state.practicalTasks) {
        if (task.employee.id !== employeeId || task.status === PracticeStatus.CLOSED || task.assignedReviewer.id === team.masterId) continue;
        const previousReviewerId = task.assignedReviewer.id;
        task.assignedReviewer = { id: team.masterId, role: UserRole.MASTER, displayName: team.master.displayName };
        task.version += 1;
        task.auditTrail.push({
          type: "practice_reviewer_reassigned", actorId: actor.id, actorRole: actor.role,
          previousReviewerId, reviewerId: team.masterId, version: task.version, at: now(),
        });
        reassigned += 1;
      }
    }
    const piiFields = ["lastName", "firstName", "patronymic", "displayName"].filter((field) => JSON.stringify(before[field]) !== JSON.stringify(employee[field]));
    const changedFields = ["branchId", "teamId", "assignedMaster", "employmentStatus", "jobTitle", "access"]
      .filter((field) => JSON.stringify(before[field]) !== JSON.stringify(employee[field]));
    this.state.employeeAuditEvents.push({
      eventId: `${nextOperationId()}-employee`,
      operationId: `employee-profile-${employee.version}`,
      entityType: "employee",
      entityId: employee.id,
      action: "employee_profile_updated",
      actor: clone(actor),
      occurredAt: employee.updatedAt,
      metadata: {
        reason, changedFields, piiChangedFields: piiFields,
        piiExpiresAt: new Date(Date.now() + businessRules.employeeProfile.nameAuditRetentionDays * 86400000).toISOString(),
        piiChanges: { before: Object.fromEntries(piiFields.map((field) => [field, before[field]])), after: Object.fromEntries(piiFields.map((field) => [field, employee[field]])) },
        reassignedOpenTaskCount: reassigned,
      },
    });
    return envelope({
      operationId: `employee-profile-${employee.version}`, status: "completed", entityId: employee.id,
      version: employee.version, employmentStatus: employee.employmentStatus, branchId: employee.branchId,
      teamId: employee.teamId, masterId: employee.assignedMaster.id, accessBlocked: blocked,
    });
  }

  /**
   * Toggles the "Наставник" attribute on an already-hired employee's own card.
   * A mentor is still the same employee — this only marks that they also curate
   * other hired staff. HR/admin assign it directly on the employee.
   * @param {string} employeeId
   * @param {{ isMentor: boolean, reason: string, expectedVersion: number }} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async setMentorStatus(employeeId, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Назначать наставника может только HR или администратор.");
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { employeeId });
    if (employee.archived) {
      throw new RepositoryError("employee_archived", "Карточка сотрудника удалена и недоступна для изменений.", 409);
    }
    assertVersion(employee, input.expectedVersion);
    const reason = String(input.reason ?? "").trim();
    if (reason.length < businessRules.employeeProfile.minimumReasonLength) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Укажите основание изменения не короче 10 символов.", 422);
    }
    const previousMenteeIds = [...(employee.menteeIds ?? [])];
    const menteeIds = input.isMentor ? [...new Set((input.menteeIds ?? []).map((id) => String(id).trim()).filter(Boolean))] : [];
    if (menteeIds.includes(employeeId)) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Сотрудник не может быть закреплён сам за собой.", 422);
    }
    for (const menteeId of menteeIds) {
      const mentee = this.state.employees.find((item) => item.id === menteeId);
      if (!mentee || mentee.archived) {
        throw new RepositoryError(ErrorCode.VALIDATION, `Сотрудник ${menteeId} не найден или архивирован.`, 422);
      }
      const anotherMentor = this.state.employees.find((item) => item.id !== employeeId && item.isMentor && item.menteeIds?.includes(menteeId));
      if (anotherMentor) {
        throw new RepositoryError("mentee_already_assigned", `Сотрудник ${menteeId} уже закреплён за другим наставником.`, 409);
      }
    }
    employee.isMentor = Boolean(input.isMentor);
    employee.menteeIds = menteeIds;
    employee.mentorSupplementByn = input.isMentor ? 720 : 0;
    employee.mentorAssignedBy = actor.id;
    employee.mentorAssignedAt = now();
    employee.version += 1;
    employee.updatedAt = now();
    const selectedMenteeIds = new Set(menteeIds);
    for (const menteeId of new Set([...previousMenteeIds, ...menteeIds])) {
      const mentee = this.state.employees.find((item) => item.id === menteeId);
      if (!mentee) continue;
      let changed = false;
      if (selectedMenteeIds.has(menteeId)) {
        changed = mentee.assignedMaster?.id !== employee.id
          || mentee.assignedMaster?.role !== UserRole.EMPLOYEE
          || mentee.assignedMaster?.displayName !== employee.displayName;
        mentee.assignedMaster = { id: employee.id, role: UserRole.EMPLOYEE, displayName: employee.displayName };
      } else if (mentee.assignedMaster?.id === employee.id) {
        mentee.assignedMaster = null;
        changed = true;
      }
      if (!changed) continue;
      mentee.version += 1;
      mentee.updatedAt = now();
    }
    return envelope({
      operationId: `mentor-assignment-${employee.version}`, status: "completed",
      entityId: employee.id, version: employee.version,
    });
  }

  /**
   * Soft-delete employee card (archive). History remains available via includeArchived.
   * @param {string} employeeId
   * @param {{ reason: string, expectedVersion: number }} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async deleteEmployee(employeeId, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Удалять карточки сотрудников может только HR.");
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { employeeId });
    assertVersion(employee, input.expectedVersion);
    const reason = String(input.reason ?? "").trim();
    if (reason.length < businessRules.employeeProfile.minimumReasonLength) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Укажите основание удаления не короче 10 символов.", 422);
    }
    if (employee.archived) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Карточка сотрудника уже удалена.", 409);
    }
    const timestamp = now();
    employee.archived = true;
    employee.archivedAt = timestamp;
    employee.archivedReason = reason;
    employee.access = { blocked: true, reason: "Карточка сотрудника удалена.", updatedAt: timestamp };
    employee.learningAccessBlocked = true;
    employee.practice.operationsBlocked = true;
    employee.version += 1;
    employee.updatedAt = timestamp;
    const operationId = nextOperationId();
    this.state.employeeAuditEvents.push({
      eventId: `${operationId}-employee`,
      operationId,
      entityType: "employee",
      entityId: employee.id,
      action: "employee_archived",
      actor: clone(actor),
      occurredAt: timestamp,
      metadata: { reason },
    });
    return envelope({
      operationId, status: "completed", entityId: employee.id,
      version: employee.version, accessBlocked: true, archived: true,
    });
  }

  /**
   * @param {string} employeeId
   * @param {import("./contracts.js").AssignDevelopmentPlanInput} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async assignDevelopmentPlan(employeeId, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { employeeId });
    assertEmployeeAccess(employee);
    if (![UserRole.HR, UserRole.ADMIN].includes(actor.role)) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Назначать программу развития могут только HR и администратор.", 403);
    }
    employee.version ??= 1;
    assertVersion(employee, input.expectedVersion);
    if (![input.planId, input.planTitle, input.stageTitle].every((value) => value.trim())) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Заполните программу и название этапа.", 422);
    }
    if (!/^\d{4}-\d{2}-\d{2}$/.test(input.plannedEndDate) || Number.isNaN(Date.parse(`${input.plannedEndDate}T00:00:00Z`))) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Плановая дата должна быть в формате YYYY-MM-DD.", 422);
    }
    if (!Number.isInteger(input.position) || !Number.isInteger(input.total) || input.position < 1 || input.total < input.position) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Проверьте номер и общее число этапов.", 422);
    }
    const today = new Date().toISOString().slice(0, 10);
    const isOverdue = input.plannedEndDate < today;
    employee.developmentPlan = {
      id: input.planId.trim(), title: input.planTitle.trim(), status: "active",
      assignedBy: actor.id, assignedAt: now(), version: 1,
    };
    employee.stage = {
      id: input.stageId ?? "",
      title: input.stageTitle.trim(),
      status: isOverdue ? StageStatus.OVERDUE : StageStatus.IN_PROGRESS,
      statusLabel: isOverdue ? statusLabels.stage[StageStatus.OVERDUE] : statusLabels.stage[StageStatus.IN_PROGRESS],
      progressPercent: 0, plannedEndDate: input.plannedEndDate, position: input.position, total: input.total,
    };
    if (isOverdue) {
      employee.risk = {
        status: RiskStatus.AT_RISK, statusLabel: statusLabels.risk[RiskStatus.AT_RISK],
        severity: "high", reason: "Просрочена плановая дата этапа", owner: "HR",
        isInRiskZone: true, source: "stage_overdue",
      };
      employee.nextStep = { description: "Пересмотреть срок и план этапа", owner: "HR", scenario: "Просрочил этап" };
    } else {
      if (["none", "stage_overdue"].includes(employee.risk.source)) {
        employee.risk = {
          status: RiskStatus.NO_RISK, statusLabel: statusLabels.risk[RiskStatus.NO_RISK],
          severity: "safe", reason: "—", owner: "HR", isInRiskZone: false, source: "none",
        };
      }
      employee.nextStep = { description: "Открыть первый обязательный модуль", owner: "Сотрудник", scenario: "Идёт по плану" };
    }
    employee.version += 1;
    employee.updatedAt = now();
    return envelope({
      operationId: nextOperationId(), status: "completed", entityId: employeeId,
      version: employee.version, stageStatus: employee.stage.status, riskStatus: employee.risk.status,
    });
  }

  /**
   * @param {string} employeeId
   * @param {import("./contracts.js").PracticalTaskAssignmentInput} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async assignPracticalTask(employeeId, input, actor = { id: "EMP-040", role: UserRole.MASTER, displayName: "Орлов Денис Сергеевич" }) {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { employeeId });
    assertEmployeeAccess(employee);
    if (!isAssignedMentor(actor, employeeId)) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Назначать практику может только наставник.", 403);
    }
    employee.version ??= 1;
    assertVersion(employee, input.expectedVersion);
    if (this.state.practicalTasks.some((task) => task.employee.id === employeeId && task.status !== PracticeStatus.CLOSED)) {
      throw new RepositoryError(ErrorCode.CONFLICT, "У сотрудника уже есть незавершённое практическое задание.", 409);
    }
    if (![input.title, input.kitCode, input.criteriaVersion].every((value) => value.trim()) || !input.criteria.length) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Заполните задание и критерии.", 422);
    }
    const dueAt = new Date(input.dueAt);
    if (Number.isNaN(dueAt.getTime()) || dueAt <= new Date()) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Срок задания должен быть в будущем.", 422);
    }
    const taskId = `PT-MOCK-${String(this.state.practicalTasks.length + 1).padStart(3, "0")}`;
    const assignedAt = now();
    this.state.practicalTasks.push({
      id: taskId,
      rootTaskId: taskId,
      employee: { id: employee.id, displayName: employee.displayName },
      kitCode: input.kitCode.trim(),
      title: input.title.trim(),
      attemptNumber: 1,
      status: PracticeStatus.ASSIGNED,
      statusLabel: statusLabels.practice[PracticeStatus.ASSIGNED],
      assignedAt: assignedAt.slice(0, 10),
      dueAt: dueAt.toISOString(),
      criteriaVersion: input.criteriaVersion.trim(),
      evidence: [],
      criteria: input.criteria.map((item) => ({ ...item, id: item.id.trim(), label: item.label.trim(), passed: false })),
      draftComment: "",
      assignedReviewer: clone(actor),
      assessments: [],
      reviewHistory: [],
      auditTrail: [{ type: "practice_task_assigned", actorId: actor.id, at: assignedAt }],
      currentReview: null,
      version: 1,
    });
    employee.practice.summary = input.title.trim();
    employee.practice.status = PracticeStatus.ASSIGNED;
    employee.practice.statusLabel = statusLabels.practice[PracticeStatus.ASSIGNED];
    employee.nextStep = {
      description: "Выполнить практическое задание и отправить фотографии",
      owner: "Сотрудник",
      scenario: "Назначена практика",
    };
    employee.version += 1;
    employee.updatedAt = assignedAt;
    return envelope({
      operationId: nextOperationId(), status: "completed", entityId: taskId, version: 1,
    });
  }

  /**
   * @param {string} employeeId
   * @param {{ kitCode: string, title: string, reason: string }} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async createPracticeRequest(employeeId, input, actor = { id: "EMP-040", role: UserRole.MASTER, displayName: "Орлов Денис Сергеевич" }) {
    await this.pause();
    if (actor.role !== UserRole.MASTER && !(actor.role === UserRole.EMPLOYEE && actor.isMentor)) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Запрос практики может создать только наставник.", 403);
    }
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { employeeId });
    if (![input.kitCode, input.title, input.reason].every((value) => value?.trim())) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Название, комплект и причина запроса обязательны.", 422);
    }
    const id = `PR-MOCK-${String(this.state.practiceRequests.length + 1).padStart(3, "0")}`;
    const timestamp = now();
    this.state.practiceRequests.push({
      id, employee: { id: employee.id, displayName: employee.displayName },
      kitCode: input.kitCode.trim(), title: input.title.trim(), reason: input.reason.trim(),
      status: "open", statusLabel: "Открыт", requestedBy: clone(actor),
      createdAt: timestamp, updatedAt: timestamp, version: 1,
    });
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: id, version: 1 });
  }

  /** @param {{ status?: string, employeeId?: string, requestedById?: string }=} filters */
  async getPracticeRequests(filters = {}) {
    await this.pause();
    const items = this.state.practiceRequests
      .filter((item) => !filters.employeeId || item.employee.id === filters.employeeId)
      .filter((item) => !filters.requestedById || item.requestedBy.id === filters.requestedById)
      .filter((item) => !filters.status || filters.status === "all" || item.status === filters.status)
      .sort((left, right) => String(right.createdAt).localeCompare(String(left.createdAt)));
    const summary = this.state.practiceRequests.reduce((acc, item) => {
      acc.total += 1;
      acc[item.status] = (acc[item.status] ?? 0) + 1;
      return acc;
    }, { total: 0, open: 0, fulfilled: 0, declined: 0 });
    return envelope({ items, total: items.length, summary });
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").PracticalTaskAssignmentInput} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async fulfillPracticeRequest(id, input, actor = { id: "EMP-040", role: UserRole.MASTER, displayName: "Орлов Денис Сергеевич" }) {
    const request = this.state.practiceRequests.find((item) => item.id === id);
    if (!request) throw new RepositoryError(ErrorCode.NOT_FOUND, "Запрос практики не найден.", 404, { id });
    if (request.status !== "open") {
      throw new RepositoryError(ErrorCode.CONFLICT, "Запрос уже обработан.", 409);
    }
    const result = await this.assignPracticalTask(request.employee.id, input, actor);
    request.status = "fulfilled";
    request.statusLabel = "Выполнен";
    request.resolvedAt = now();
    request.resolvedBy = clone(actor);
    request.fulfilledTaskId = result.data.entityId;
    request.updatedAt = request.resolvedAt;
    request.version += 1;
    this.state.notifications.push({
      id: `NOTIFICATION-${String(this.state.notifications.length + 1).padStart(6, "0")}`,
      employeeId: request.requestedBy.id,
      text: `HR назначил практику по запросу «${request.title}» для ${request.employee.displayName}.`,
      href: "/team",
      author: clone(actor),
      createdAt: request.resolvedAt,
    });
    return result;
  }

  /**
   * @param {string} id
   * @param {{ reason: string }} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async declinePracticeRequest(id, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    if (actor.role !== UserRole.HR && actor.role !== UserRole.MASTER) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Отклонить запрос может HR или наставник.", 403);
    }
    const request = this.state.practiceRequests.find((item) => item.id === id);
    if (!request) throw new RepositoryError(ErrorCode.NOT_FOUND, "Запрос практики не найден.", 404, { id });
    if (request.status !== "open") {
      throw new RepositoryError(ErrorCode.CONFLICT, "Запрос уже обработан.", 409);
    }
    if (!input.reason?.trim()) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Укажите причину отклонения.", 422);
    }
    request.status = "declined";
    request.statusLabel = "Отклонён";
    request.resolutionNote = input.reason.trim();
    request.resolvedAt = now();
    request.resolvedBy = clone(actor);
    request.updatedAt = request.resolvedAt;
    request.version += 1;
    this.state.notifications.push({
      id: `NOTIFICATION-${String(this.state.notifications.length + 1).padStart(6, "0")}`,
      employeeId: request.requestedBy.id,
      text: `HR отклонил запрос практики «${request.title}» для ${request.employee.displayName}: ${request.resolutionNote}`,
      href: "/team",
      author: clone(actor),
      createdAt: request.resolvedAt,
    });
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: id, version: request.version });
  }

  /** @param {string=} employeeId */
  async getMyDevelopment(employeeId = "EMP-011") {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Траектория сотрудника не найдена.", 404, { employeeId });
    assertEmployeeAccess(employee);
    const tasks = this.state.practicalTasks
      .filter((item) => item.employee.id === employeeId)
      .sort((left, right) => right.attemptNumber - left.attemptNumber);
    const task = tasks.find((item) => item.status !== PracticeStatus.CLOSED) ?? tasks[0] ?? null;
    return envelope({ employee, nextPracticeTask: task });
  }

  /** @param {string} id */
  async getPracticalTask(id) {
    await this.pause();
    const task = this.state.practicalTasks.find((item) => item.id === id);
    if (!task) throw new RepositoryError(ErrorCode.NOT_FOUND, "Практическое задание не найдено.", 404, { id });
    return envelope(task);
  }

  /** @param {import("./contracts.js").PracticalTaskListFilters=} filters */
  async getPracticalTasks(filters = {}) {
    await this.pause();
    const query = filters.query?.trim().toLowerCase() ?? "";
    const status = filters.status ?? "all";
    const contextItems = this.state.practicalTasks.filter((task) => {
      if (filters.employeeId && task.employee.id !== filters.employeeId) return false;
      if (filters.reviewerId && task.assignedReviewer.id !== filters.reviewerId) return false;
      const searchable = [task.id, task.kitCode, task.title, task.employee.id, task.employee.displayName].join(" ").toLowerCase();
      return !query || searchable.includes(query);
    });
    const items = contextItems
      .filter((task) => status === "all" || task.status === status)
      .sort((left, right) => String(right.assignedAt).localeCompare(String(left.assignedAt)));
    return envelope({
      items,
      total: items.length,
      summary: {
        total: contextItems.length,
        open: contextItems.filter((task) => ![PracticeStatus.AWAITING_REVIEW, PracticeStatus.CLOSED].includes(task.status)).length,
        awaitingReview: contextItems.filter((task) => task.status === PracticeStatus.AWAITING_REVIEW).length,
        closed: contextItems.filter((task) => task.status === PracticeStatus.CLOSED).length,
      },
    });
  }

  /**
   * @param {import("./contracts.js").AuditEventListFilters=} filters
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async getAuditEvents(filters = {}, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    if (actor.role !== UserRole.HR && actor.role !== UserRole.ADMIN) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Журнал действий доступен только HR и администратору.", 403);
    }
    const viewer = filters.asAdmin
      ? { id: "ADMIN-01", role: UserRole.ADMIN, displayName: "Администратор" }
      : actor;
    const events = this.state.practicalTasks.flatMap((task) => task.auditTrail.map((event, index) => ({
      eventId: `${task.id}-event-${index + 1}`,
      operationId: `${task.id}-operation-${index + 1}`,
      entityType: "practical_task",
      entityId: task.id,
      action: event.type,
      actor: {
        id: event.actorId ?? "",
        role: event.actorRole ?? "",
        displayName: event.actorName ?? "",
      },
      occurredAt: event.at,
      metadata: Object.fromEntries(Object.entries(event).filter(([key]) => !["type", "actorId", "actorRole", "actorName", "at"].includes(key))),
    }))).concat(this.state.employeeAuditEvents ?? []).concat(this.state.adminAuditEvents ?? []);
    const adminScopedEntity = new Set(["user_account", "news_item", "tenant_settings"]);
    const adminScopedAction = new Set(["learning_material_published", "learning_course_published"]);
    const query = filters.query?.trim().toLowerCase() ?? "";
    const items = events
      .filter((event) => viewer.role === UserRole.ADMIN
        || (!adminScopedEntity.has(event.entityType) && !adminScopedAction.has(event.action)))
      .filter((event) => !filters.action || event.action === filters.action)
      .filter((event) => !filters.entityType || event.entityType === filters.entityType)
      .filter((event) => !filters.actorId || event.actor.id === filters.actorId)
      .filter((event) => !filters.actorRole || event.actor.role === filters.actorRole)
      .filter((event) => !filters.from || String(event.occurredAt) >= filters.from)
      .filter((event) => !filters.to || String(event.occurredAt) <= filters.to)
      .filter((event) => !query || JSON.stringify(event).toLowerCase().includes(query))
      .sort((left, right) => String(right.occurredAt).localeCompare(String(left.occurredAt)))
      .slice(0, Math.min(Math.max(filters.limit ?? 100, 1), 1000));
    return envelope({ items, total: items.length });
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").PracticeSubmissionInput} input
   */
  async submitPracticeAttempt(id, input) {
    await this.pause();
    const task = this.state.practicalTasks.find((item) => item.id === id);
    if (!task) throw new RepositoryError(ErrorCode.NOT_FOUND, "Практическое задание не найдено.", 404, { id });
    const employee = this.state.employees.find((item) => item.id === task.employee.id);
    if (employee) assertEmployeeAccess(employee);
    assertVersion(task, input.expectedVersion);
    if (![PracticeStatus.ASSIGNED, PracticeStatus.IN_PROGRESS].includes(task.status)) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Попытка уже отправлена и не может быть изменена.", 409);
    }
    if (!input.comment.trim()) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Комментарий к выполненной практике обязателен.", 422);
    }
    if (input.photos.length < businessRules.practiceSubmission.minimumFiles || input.photos.length > businessRules.practiceSubmission.maximumFiles) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Приложите от 1 до 5 фотографий.", 422);
    }
    for (const photo of input.photos) {
      if (!businessRules.practiceSubmission.allowedMimeTypes.includes(photo.type) || photo.size > businessRules.practiceSubmission.maximumFileBytes) {
        throw new RepositoryError(ErrorCode.VALIDATION, "Допустимы JPEG, PNG или WebP до 10 МБ.", 422);
      }
    }
    const submittedAt = now();
    task.evidence = input.photos.map((photo, index) => ({
      id: `${task.id}-E${index + 1}`, type: "image", label: photo.name,
      mimeType: photo.type, sizeBytes: photo.size,
    }));
    task.draftComment = input.comment.trim();
    task.status = PracticeStatus.AWAITING_REVIEW;
    task.statusLabel = statusLabels.practice[PracticeStatus.AWAITING_REVIEW];
    task.version += 1;
    task.auditTrail.push({ type: "submission_created", actorId: task.employee.id, at: submittedAt });
    if (employee) {
      employee.practice.status = PracticeStatus.AWAITING_REVIEW;
      employee.practice.statusLabel = statusLabels.practice[PracticeStatus.AWAITING_REVIEW];
      employee.nextStep = { description: "Дождаться проверки практики наставником", owner: "Наставник", scenario: "Практика отправлена" };
    }
    return envelope({
      operationId: nextOperationId(), status: "completed", entityId: task.id, version: task.version,
    });
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").PracticeReviewInput} input
   * @param {import("./contracts.js").ReviewActor} actor
   */
  async submitPracticeReview(id, input, actor) {
    await this.pause();
    const task = this.state.practicalTasks.find((item) => item.id === id);
    if (!task) throw new RepositoryError(ErrorCode.NOT_FOUND, "Практическое задание не найдено.", 404, { id });
    const employee = this.state.employees.find((item) => item.id === task.employee.id);
    if (employee) assertEmployeeAccess(employee);
    assertAssignedReviewer(task, actor);
    assertVersion(task, input.expectedVersion);
    if (task.status !== PracticeStatus.AWAITING_REVIEW || task.currentReview || task.assessments.length > 0) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Результат уже сохранён или задание ещё не готово к проверке.", 409);
    }
    if (task.evidence.length === 0) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Сотрудник ещё не отправил материалы завершённой попытки.", 409);
    }
    assertScore(input.score, businessRules.practiceReview.scoreRange);

    if (!businessRules.practiceReview.decisions.includes(input.decision)) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Передано неизвестное решение по практике.", 422);
    }

    const submittedCriteria = new Map(input.criteria.map((criterion) => [criterion.id, criterion.passed]));
    const missingCriteria = task.criteria.filter((criterion) => !submittedCriteria.has(criterion.id));
    if (missingCriteria.length) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Переданы не все критерии проверки.", 422, {
        missingCriteria: missingCriteria.map((criterion) => criterion.id),
      });
    }

    const allRequiredPassed = task.criteria
      .filter((criterion) => criterion.required)
      .every((criterion) => submittedCriteria.get(criterion.id) === true);
    if (input.decision === PracticeDecision.ACCEPTED && !allRequiredPassed) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Для решения «Принято» отметьте все обязательные критерии.", 422);
    }
    if (businessRules.practiceReview.commentRequiredFor.includes(input.decision) && !input.comment.trim()) {
      throw new RepositoryError(
        ErrorCode.VALIDATION,
        "Для выбранного решения обязателен комментарий.",
        422,
      );
    }

    const updatedAt = now();
    const assessment = {
      id: `${task.id}-ASSESSMENT-1`,
      reviewerId: actor.id,
      reviewerRole: actor.role,
      reviewerName: actor.displayName,
      decision: input.decision,
      score: input.score,
      comment: input.comment.trim(),
      criteria: clone(input.criteria),
      updatedAt,
      version: task.version + 1,
    };

    task.assessments.push(assessment);
    task.currentReview = assessment;
    task.status = PracticeStatus.CLOSED;
    task.statusLabel = statusLabels.practice[task.status];
    task.version += 1;
    task.auditTrail.push({
      type: "review_created",
      actorId: actor.id,
      actorRole: actor.role,
      decision: input.decision,
      score: input.score,
      version: task.version,
      at: updatedAt,
    });

    if (employee) {
      employee.practice.status = PracticeStatus.CLOSED;
      employee.practice.statusLabel = statusLabels.practice[PracticeStatus.CLOSED];
      employee.practice.decision = input.decision;
      employee.practice.decisionLabel = statusLabels.practiceDecision[input.decision];
      employee.reviewHistory = Array.isArray(employee.reviewHistory) ? employee.reviewHistory : [];
      employee.reviewHistory.push({
        id: assessment.id,
        taskId: task.id,
        reviewedAt: updatedAt,
        taskTitle: task.title,
        decision: input.decision,
        decisionLabel: statusLabels.practiceDecision[input.decision],
        score: input.score,
        reviewerId: actor.id,
        comment: assessment.comment || undefined,
      });
      employee.updatedAt = updatedAt;
    }

    return envelope({
      operationId: nextOperationId(),
      status: "completed",
      entityId: task.id,
      version: task.version,
      effectiveScore: input.score,
      effectiveDecision: input.decision,
    });
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").ConfirmationCancellationInput} input
   * @param {import("./contracts.js").ReviewActor} actor
   */
  async cancelPracticeConfirmation(id, input, actor) {
    await this.pause();
    const task = this.state.practicalTasks.find((item) => item.id === id);
    if (!task) throw new RepositoryError(ErrorCode.NOT_FOUND, "Практическое задание не найдено.", 404, { id });
    assertAssignedReviewer(task, actor);
    throw new RepositoryError(
      ErrorCode.FORBIDDEN,
      "Финальный результат практики неизменяем. Изменение возможно только будущим комиссионным процессом.",
      403,
    );
  }

  /**
   * @param {string} employeeId
   * @param {import("./contracts.js").AttestationInput} input
   * @param {import("./contracts.js").ReviewActor} actor
   */
  async recordAttestation(employeeId, input, actor) {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { employeeId });
    assertEmployeeAccess(employee);
    if (!isAssignedMentor(actor, employeeId)) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Результат аттестации может сохранить только наставник.", 403, { role: actor.role });
    }
    assertVersion(employee.coefficient.attestation, input.expectedVersion);
    assertScore(input.score, businessRules.attestation.scoreRange);
    if (![AttestationStatus.PASSED, AttestationStatus.FAILED].includes(input.status)) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Допустимы результаты аттестации passed или failed.", 422);
    }

    const attestation = employee.coefficient.attestation;
    attestation.history ??= [];
    attestation.history.push({
      status: attestation.status,
      score: attestation.score,
      comment: attestation.comment,
      recordedBy: attestation.recordedBy,
      version: attestation.version,
    });
    attestation.status = input.status;
    attestation.statusLabel = statusLabels.attestation[input.status];
    attestation.score = input.score;
    attestation.comment = input.comment.trim();
    attestation.recordedBy = actor.id;
    attestation.recordedAt = now();
    attestation.version += 1;
    employee.coefficient.eligibleAfterAttestation = input.status === businessRules.coefficient.requiredAttestationStatus;

    return envelope({ operationId: nextOperationId(), status: "completed", entityId: employeeId, version: attestation.version, attestationStatus: input.status });
  }

  /**
   * @param {string} employeeId
   * @param {import("./contracts.js").CoefficientChangeInput} input
   * @param {import("./contracts.js").ReviewActor} actor
   */
  async changeCoefficient(employeeId, input, actor) {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { employeeId });
    if (actor.role !== businessRules.coefficient.changedByRole) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Коэффициент изменяет HR.", 403, { role: actor.role });
    }
    assertVersion(employee.coefficient, input.expectedVersion);
    if (employee.coefficient.attestation.status !== businessRules.coefficient.requiredAttestationStatus) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Коэффициент можно изменить только после успешной аттестации.", 422);
    }
    if (!Number.isFinite(input.value) || input.value <= 0) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Коэффициент должен быть положительным числом.", 422);
    }
    if (input.reason.trim().length < businessRules.coefficient.minimumReasonLength) {
      throw new RepositoryError(ErrorCode.VALIDATION, `Укажите основание изменения коэффициента не короче ${businessRules.coefficient.minimumReasonLength} символов.`, 422);
    }

    const changedAt = now();
    employee.coefficient.history.push({
      previousValue: employee.coefficient.current,
      newValue: input.value,
      reason: input.reason.trim(),
      changedBy: actor.id,
      changedAt,
    });
    employee.coefficient.current = input.value;
    employee.coefficient.version += 1;
    employee.coefficient.eligibleAfterAttestation = false;

    return envelope({ operationId: nextOperationId(), status: "completed", entityId: employeeId, version: employee.coefficient.version, coefficient: input.value });
  }

  async getUsers(filters = {}) {
    await this.pause();
    const query = filters.query?.trim().toLowerCase() ?? "";
    const items = this.state.users
      .filter((item) => !filters.status || item.status === filters.status)
      .filter((item) => !filters.role || item.role === filters.role)
      .filter((item) => !query || JSON.stringify(item).toLowerCase().includes(query))
      .sort((a, b) => a.email.localeCompare(b.email));
    return envelope({ items: clone(items), total: items.length });
  }

  async getUser(id) {
    await this.pause();
    const item = this.state.users.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Учётная запись не найдена.", 404);
    return envelope(clone(item));
  }

  async createUser(input) {
    await this.pause();
    if (this.state.users.some((item) => item.id === input.id || item.email === input.email)) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Учётная запись с таким ID или email уже существует.", 409);
    }
    const timestamp = now();
    const item = { ...clone(input), status: "active", version: 1, createdAt: timestamp, updatedAt: timestamp };
    this.state.users.push(item);
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: item.id, version: 1 });
  }

  async updateUser(id, input) {
    await this.pause();
    const item = this.state.users.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Учётная запись не найдена.", 404);
    assertVersion(item, input.expectedVersion);
    const nextRole = input.role ?? item.role;
    Object.assign(item, {
      role: nextRole,
      displayName: input.displayName ?? item.displayName,
      status: input.status ?? item.status,
      linkedEmployeeId: (nextRole === "employee" || nextRole === "master")
        ? (input.linkedEmployeeId ?? item.linkedEmployeeId)
        : undefined,
      version: item.version + 1,
      updatedAt: now(),
    });
    if (nextRole !== "employee" && nextRole !== "master") {
      delete item.linkedEmployeeId;
    }
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: id, version: item.version });
  }

  async registerStudent(input) {
    await this.pause();
    const expectedInvite = (typeof process !== "undefined" && process.env?.NEXT_PUBLIC_REGISTRATION_INVITE_CODE)
      || "dev-invite-local";
    if ((input.inviteCode ?? "").trim() !== expectedInvite) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Неверный код приглашения.", 403);
    }
    const email = input.email?.trim().toLowerCase();
    if (!email || !input.fullName?.trim() || input.password?.length < 8
      || !/[A-Za-zА-Яа-яЁё]/.test(input.password) || !/\d/.test(input.password)) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Проверьте ФИО, email и пароль: не менее 8 символов, буквы и цифры.", 422);
    }
    const duplicate = this.state.registrations.find((item) => item.email === email && !(item.status === "rejected" && item.retryAllowed));
    if (duplicate || this.state.users.some((item) => item.email === email)) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Заявка или учётная запись с таким email уже существует.", 409);
    }
    this.state.registrationSeq += 1;
    const id = `REG-${String(this.state.registrationSeq).padStart(6, "0")}`;
    this.state.registrations.push({
      id, email, fullName: input.fullName.trim(), phone: input.phone?.trim() ?? "",
      status: "pending", createdAt: now(), retryAllowed: false,
      passwordDigest: await passwordDigest(input.password),
    });
    return envelope({ operationId: nextOperationId(), status: "pending", entityId: id });
  }

  async getRegistrations(status = "pending") {
    await this.pause();
    const items = this.state.registrations.filter((item) => !status || item.status === status);
    return envelope({ items: clone(items), total: items.length });
  }

  async approveRegistration(id, input) {
    await this.pause();
    const item = this.state.registrations.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Заявка не найдена.", 404);
    if (!input.curatorId?.trim() || !input.curatorName?.trim()) {
      throw new RepositoryError(ErrorCode.VALIDATION, "При одобрении обязательно назначьте куратора.", 422);
    }
    const studentId = `STUDENT-${id.replace("REG-", "")}`;
    await this.createStudent({
      id: studentId, fullName: item.fullName, email: item.email, phone: item.phone,
      curatorId: input.curatorId.trim(), curatorName: input.curatorName.trim(),
    });
    Object.assign(item, {
      status: "approved", curatorId: input.curatorId.trim(), curatorName: input.curatorName.trim(),
      decidedAt: now(), decidedBy: "HR-01",
    });
    this.state.users.push({
      id: studentId, email: item.email, role: UserRole.STUDENT, displayName: item.fullName,
      status: "active", version: 1, createdAt: now(), updatedAt: now(),
    });
    return envelope({ operationId: nextOperationId(), status: "approved", entityId: id });
  }

  async rejectRegistration(id, input) {
    await this.pause();
    const item = this.state.registrations.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Заявка не найдена.", 404);
    if (!input.reason?.trim()) throw new RepositoryError(ErrorCode.VALIDATION, "Внутренняя причина отказа обязательна.", 422);
    Object.assign(item, {
      status: "rejected", rejectReason: input.reason.trim(),
      studentMessage: input.studentMessage?.trim() ?? "", decidedAt: now(), decidedBy: "HR-01",
    });
    return envelope({ operationId: nextOperationId(), status: "rejected", entityId: id });
  }

  async allowRegistrationRetry(id) {
    await this.pause();
    const item = this.state.registrations.find((entry) => entry.id === id);
    if (!item || item.status !== "rejected") {
      throw new RepositoryError(ErrorCode.VALIDATION, "Повторную регистрацию можно разрешить только после отказа.", 422);
    }
    item.retryAllowed = true;
    return envelope({ operationId: nextOperationId(), status: "retry_allowed", entityId: id });
  }

  async loginRegisteredStudent(email, password) {
    await this.pause();
    const normalized = email?.trim().toLowerCase();
    const registration = this.state.registrations.find((item) => item.email === normalized);
    if (!registration || registration.status !== "approved" || registration.passwordDigest !== await passwordDigest(password)) return null;
    const user = this.state.users.find((item) => item.email === normalized && item.role === UserRole.STUDENT);
    if (!user) return null;
    return {
      ...clone(user),
      testMode: true,
      testerEmail: user.email,
      testerName: user.displayName,
    };
  }

  async loginWithGoogle(input) {
    await this.pause();
    const email = input?.devProfile?.email?.trim().toLowerCase()
      || (input?.credential?.startsWith("dev:") ? input.credential.slice(4).trim().toLowerCase() : "");
    const fullName = input?.devProfile?.fullName?.trim() || email;
    if (!email) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Для mock Google укажите email.", 422);
    }
    const approverEmails = (process.env.NEXT_PUBLIC_REGISTRATION_APPROVER_EMAILS ?? "marsianinp6@gmail.com")
      .split(",")
      .map((item) => item.trim().toLowerCase())
      .filter(Boolean);
    const isApprover = approverEmails.includes(email);

    let item = this.state.registrations.find((entry) => entry.email === email);
    if (!item) {
      this.state.registrationSeq += 1;
      const id = `REG-${String(this.state.registrationSeq).padStart(6, "0")}`;
      item = {
        id, email, fullName, phone: "", status: "pending", createdAt: now(), retryAllowed: false,
        provider: "google",
      };
      this.state.registrations.push(item);
      if (!isApprover) {
        return { status: "pending", registrationId: id, message: "Заявка создана. Доступ откроется после одобрения апрувером." };
      }
    }
    if (isApprover && item.status === "pending") {
      await this.approveRegistration(item.id, {
        curatorId: "EMP-036", curatorName: "Козлов Денис Васильевич",
      });
    }
    if (item.status === "approved") {
      const user = this.state.users.find((entry) => entry.email === email && entry.role === UserRole.STUDENT);
      return {
        status: "approved",
        registrationId: item.id,
        message: isApprover
          ? "Вы апрувер доступа. Можно одобрять заявки других пользователей."
          : "Доступ открыт. Можно пользоваться тестовым контуром.",
        accessToken: isApprover ? `mock-approver:${email}` : "",
        user: user ? {
          ...clone(user), testMode: true, isApprover, testerEmail: user.email, testerName: user.displayName,
        } : null,
      };
    }
    if (item.status === "rejected" && !item.retryAllowed) {
      return { status: "rejected", registrationId: item.id, message: "Заявка отклонена. Обратитесь к апруверу за повторным доступом." };
    }
    if (item.status === "rejected" && item.retryAllowed) {
      Object.assign(item, { status: "pending", rejectReason: "", retryAllowed: false, provider: "google" });
    }
    return { status: "pending", registrationId: item.id, message: "Заявка уже отправлена. Доступ откроется после одобрения апрувером." };
  }

  setSessionAccessToken() {
    // no-op for mock; approval UI is gated by email on the client
  }

  async getStudents(filters = {}) {
    await this.pause();
    const query = filters.query?.trim().toLowerCase() ?? "";
    const items = this.state.students
      .filter((item) => !filters.status || item.status === filters.status)
      .filter((item) => !filters.stage || item.stage === filters.stage)
      .filter((item) => !filters.curatorId || item.curatorId === filters.curatorId)
      .filter((item) => !query || JSON.stringify(item).toLowerCase().includes(query))
      .sort((a, b) => a.enrolledAt.localeCompare(b.enrolledAt));
    return envelope({ items: clone(items), total: items.length });
  }

  async getStudent(id) {
    await this.pause();
    const item = this.state.students.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Студент не найден.", 404);
    return envelope(clone(item));
  }

  async createStudent(input) {
    await this.pause();
    if (this.state.students.some((item) => item.id === input.id || item.email === input.email)) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Студент с таким ID или email уже зачислен.", 409);
    }
    const timestamp = now();
    const item = {
      ...clone(input), stage: "theory", status: "in_progress", notes: "",
      enrolledAt: timestamp, version: 1, createdAt: timestamp, updatedAt: timestamp,
    };
    this.state.students.push(item);
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: item.id, version: 1 });
  }

  async updateStudent(id, input) {
    await this.pause();
    const item = this.state.students.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Студент не найден.", 404);
    assertVersion(item, input.expectedVersion);
    Object.assign(item, {
      stage: input.stage ?? item.stage,
      status: input.status ?? item.status,
      curatorId: input.curatorId ?? item.curatorId,
      curatorName: input.curatorName ?? item.curatorName,
      notes: input.notes ?? item.notes,
      curatorRecommendation: input.curatorRecommendation ?? item.curatorRecommendation,
      recommendationComment: input.recommendationComment ?? item.recommendationComment,
      recommendedBy: input.curatorRecommendation ? "EMP-036" : item.recommendedBy,
      recommendedAt: input.curatorRecommendation ? now() : item.recommendedAt,
      version: item.version + 1,
      updatedAt: now(),
    });
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: id, version: item.version });
  }

  async getStudentTasks(studentId) {
    await this.pause();
    const items = this.state.studentTasks
      .filter((item) => item.studentId === studentId)
      .sort((a, b) => b.createdAt.localeCompare(a.createdAt));
    return envelope({ items: clone(items), total: items.length });
  }

  async createStudentTask(studentId, input) {
    await this.pause();
    const student = this.state.students.find((item) => item.id === studentId);
    if (!student) throw new RepositoryError(ErrorCode.NOT_FOUND, "Студент не найден.", 404);
    const timestamp = now();
    this.state.studentTaskSeq += 1;
    const item = {
      id: `STUDENT-TASK-${this.state.studentTaskSeq}`, studentId, curatorId: student.curatorId,
      title: input.title.trim(), skillTag: input.skillTag ?? "", dueAt: input.dueAt ?? "",
      status: "assigned", attempt: 1, evidenceComment: "", evidenceSubmittedAt: "",
      reviewResult: "", reviewComment: "", reviewedBy: "", reviewedAt: "",
      version: 1, createdAt: timestamp, updatedAt: timestamp,
    };
    this.state.studentTasks.push(item);
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: item.id, version: 1 });
  }

  async submitStudentTask(id, input) {
    await this.pause();
    const item = this.state.studentTasks.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Задание не найдено.", 404);
    assertVersion(item, input.expectedVersion);
    if (!input.comment?.trim()) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Опишите, что было сделано, перед отправкой на проверку.", 422);
    }
    Object.assign(item, {
      evidenceComment: input.comment.trim(),
      evidenceSubmittedAt: now(),
      status: "submitted",
      version: item.version + 1,
      updatedAt: now(),
    });
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: id, version: item.version });
  }

  async reviewStudentTask(id, input) {
    await this.pause();
    const item = this.state.studentTasks.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Задание не найдено.", 404);
    assertVersion(item, input.expectedVersion);
    if (!["passed", "needs_rework", "failed"].includes(input.result)) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Результат проверки должен быть passed, needs_rework или failed.", 422);
    }
    item.reviewResult = input.result;
    item.reviewComment = input.comment?.trim() ?? "";
    item.reviewedBy = "EMP-036";
    item.reviewedAt = now();
    if (input.result === "needs_rework" && item.attempt < 3) {
      item.status = "assigned";
      item.attempt += 1;
      item.evidenceComment = "";
      item.evidenceSubmittedAt = "";
    } else {
      item.status = "reviewed";
    }
    item.version += 1;
    item.updatedAt = now();
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: id, version: item.version });
  }

  async getNews(filters = {}) {
    await this.pause();
    const items = this.state.news.filter((item) => filters.includeArchived || item.status !== "archived");
    return envelope({ items, total: items.length });
  }

  async createNews(input) {
    await this.pause();
    const timestamp = now();
    const item = { id: `NEWS-${Date.now()}`, date: new Date().toLocaleDateString("ru-RU"), text: input.text.trim(), important: Boolean(input.important), status: "active", version: 1, createdAt: timestamp, updatedAt: timestamp };
    this.state.news.unshift(item);
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: item.id, version: 1 });
  }

  async updateNews(id, input) {
    await this.pause();
    const item = this.state.news.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Новость не найдена.", 404);
    assertVersion(item, input.expectedVersion);
    if (input.text) item.text = input.text.trim();
    if (input.important !== undefined) item.important = input.important;
    if (input.status) item.status = input.status;
    item.version += 1;
    item.updatedAt = now();
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: id, version: item.version, archived: item.status === "archived" });
  }

  async archiveNews(id, input) {
    return this.updateNews(id, { ...input, status: "archived" });
  }

  async restoreNews(id, input) {
    return this.updateNews(id, { ...input, status: "active" });
  }

  async getSettings() {
    await this.pause();
    return envelope(clone(this.state.settings));
  }

  async getFeatureFlags() {
    await this.pause();
    return envelope(clone(this.state.settings.featureFlags || {}));
  }

  async getOrgReferences() {
    await this.pause();
    return envelope({
      branches: clone(this.state.settings.branches || []),
      masters: clone(this.state.settings.masters || []),
    });
  }

  async getAdminMetrics(filters = {}) {
    await this.pause();
    const days = Number(filters.days) || 30;
    const to = new Date();
    const from = new Date(to);
    from.setDate(from.getDate() - (days - 1));
    const fromKey = filters.from || from.toISOString().slice(0, 10);
    const toKey = filters.to || to.toISOString().slice(0, 10);
    const usersByRole = {};
    for (const user of this.state.users || []) {
      if (user.status === "blocked") continue;
      usersByRole[user.role] = (usersByRole[user.role] || 0) + 1;
    }
    const studentsByStage = {};
    for (const student of this.state.students || []) {
      studentsByStage[student.stage] = (studentsByStage[student.stage] || 0) + 1;
    }
    const materials = this.state.learningMaterials || [];
    const materialsDraft = materials.filter((item) => item.status !== "archived" && item.reviewStatus === "draft").length;
    const materialsReviewed = materials.filter((item) => item.status !== "archived" && item.reviewStatus === "reviewed").length;
    const newsActive = (this.state.news || []).filter((item) => item.status !== "archived").length;
    const practice = this.state.practicalTasks || [];
    const practiceOpen = practice.filter((item) => item.status === "assigned" || item.status === "in_progress").length;
    const practiceAwaiting = practice.filter((item) => item.status === "awaiting_review").length;
    const practiceClosed = practice.filter((item) => item.status === "closed").length;
    const activityByDay = [];
    const cursor = new Date(`${fromKey}T12:00:00`);
    const end = new Date(`${toKey}T12:00:00`);
    while (cursor <= end) {
      const date = cursor.toISOString().slice(0, 10);
      activityByDay.push({ date, events: Math.max(0, Math.round(2 + Math.sin(cursor.getDate()) * 3)) });
      cursor.setDate(cursor.getDate() + 1);
    }
    const roleLabels = { employee: "Сотрудник", master: "Наставник", hr: "HR", admin: "Админ", student: "Студент", curator: "Куратор" };
    const stageLabels = { theory: "Теория", practicum: "Практикум", decision: "Решение" };
    return envelope({
      period: { from: fromKey, to: toKey },
      kpis: {
        usersTotal: Object.values(usersByRole).reduce((sum, value) => sum + value, 0),
        usersByRole,
        studentsByStage,
        materialsDraft,
        materialsReviewed,
        newsActive,
        practiceOpen,
        practiceAwaitingReview: practiceAwaiting,
        employeesRisk: 2,
        employeesOverdue: 1,
      },
      series: {
        activityByDay,
        actionsTop: [
          { key: "news_created", label: "news_created", value: 4 },
          { key: "settings_updated", label: "settings_updated", value: 2 },
          { key: "learning_material_updated", label: "learning_material_updated", value: 3 },
        ],
        usersByRole: Object.entries(usersByRole).map(([key, value]) => ({ key, label: roleLabels[key] || key, value })),
        studentsByStage: Object.entries(studentsByStage).map(([key, value]) => ({ key, label: stageLabels[key] || key, value })),
        practiceByStatus: [
          { key: "open", label: "Открыто", value: practiceOpen },
          { key: "awaiting_review", label: "На проверке", value: practiceAwaiting },
          { key: "closed", label: "Закрыто", value: practiceClosed },
        ],
        learningTests: (this.state.learningTests || []).slice(0, 8).map((test) => ({
          key: test.id, label: test.title, attempts: 3, passed: 2, passRate: 2 / 3,
        })),
      },
    });
  }

  async updateSettings(input) {
    await this.pause();
    assertVersion(this.state.settings, input.expectedVersion);
    Object.assign(this.state.settings, {
      tenantName: input.tenantName ?? this.state.settings.tenantName,
      branches: input.branches ?? this.state.settings.branches,
      masters: input.masters ?? this.state.settings.masters,
      featureFlags: input.featureFlags ?? this.state.settings.featureFlags,
      version: this.state.settings.version + 1,
      updatedAt: now(),
    });
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: this.state.settings.tenantId, version: this.state.settings.version });
  }

  async publishLearningMaterial(id, input) {
    await this.pause();
    const item = this.state.learningMaterials.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Материал не найден.", 404);
    assertVersion(item, input.expectedVersion);
    if (input.reason.trim().length < 10) throw new RepositoryError(ErrorCode.VALIDATION, "Укажите основание не короче 10 символов.", 422);
    item.reviewStatus = "reviewed";
    item.version += 1;
    item.updatedAt = now();
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: id, version: item.version });
  }

  async uploadLearningMaterialMedia(id, { file, expectedVersion, reason }) {
    await this.pause();
    const item = this.state.learningMaterials.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Материал не найден.", 404);
    assertVersion(item, expectedVersion);
    if (!file) throw new RepositoryError(ErrorCode.VALIDATION, "Приложите видеофайл.", 422);
    item.mediaFileName = file.name || "video.mp4";
    item.mediaRelativePath = `learning-media/${id}/${item.mediaFileName}`;
    item.mediaContentType = file.type || "video/mp4";
    item.mediaSizeBytes = file.size || 1;
    item.version += 1;
    item.updatedAt = now();
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: id, version: item.version });
  }

  async clearLearningMaterialMedia(id, input) {
    await this.pause();
    const item = this.state.learningMaterials.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Материал не найден.", 404);
    assertVersion(item, input.expectedVersion);
    if (!item.mediaRelativePath) throw new RepositoryError(ErrorCode.VALIDATION, "У материала нет загруженного медиа.", 422);
    delete item.mediaFileName;
    delete item.mediaRelativePath;
    delete item.mediaContentType;
    delete item.mediaSizeBytes;
    delete item.mediaDurationSeconds;
    item.version += 1;
    item.updatedAt = now();
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: id, version: item.version });
  }

  async publishLearningCourse(id, input) {
    await this.pause();
    const item = this.state.learningCourses.find((entry) => entry.id === id);
    if (!item) throw new RepositoryError(ErrorCode.NOT_FOUND, "Курс не найден.", 404);
    assertVersion(item, input.expectedVersion);
    if (input.reason.trim().length < 10) throw new RepositoryError(ErrorCode.VALIDATION, "Укажите основание не короче 10 символов.", 422);
    item.status = "active";
    item.version += 1;
    item.updatedAt = now();
    return envelope({ operationId: nextOperationId(), status: "completed", entityId: id, version: item.version });
  }

  async exportAuditEvents(filters = {}) {
    const response = await this.getAuditEvents(filters, { id: "ADMIN-01", role: UserRole.ADMIN, displayName: "Администратор" });
    return response.data.items;
  }

  async setCuratorStatus(employeeId, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    assertHR(actor, "Назначать куратора может только HR или администратор.");
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { employeeId });
    if (employee.archived) throw new RepositoryError("employee_archived", "Карточка сотрудника удалена и недоступна для изменений.", 409);
    assertVersion(employee, input.expectedVersion);
    const reason = String(input.reason ?? "").trim();
    if (reason.length < businessRules.employeeProfile.minimumReasonLength) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Укажите основание изменения не короче 10 символов.", 422);
    }
    employee.isCurator = Boolean(input.isCurator);
    employee.curatedStudentIds = input.isCurator ? [...(input.studentIds ?? [])] : [];
    employee.curatorAssignedBy = actor.id;
    employee.curatorAssignedAt = now();
    employee.version += 1;
    employee.updatedAt = now();
    return envelope({
      operationId: `curator-assignment-${employee.version}`, status: "completed",
      entityId: employee.id, version: employee.version,
    });
  }

  async getNotifications(audience = "employee", employeeId = "EMP-011") {
    await this.pause();
    const items = this.state.notifications.filter((item) => item.employeeId === employeeId);
    return envelope({ items: clone(items).reverse(), total: items.length });
  }

  async sendEmployeeNotification(employeeId, input, audience = "hr") {
    await this.pause();
    if (!["hr", "admin"].includes(audience)) throw new RepositoryError(ErrorCode.FORBIDDEN, "Отправлять уведомления могут только HR и администратор.", 403);
    const text = input.text?.trim() ?? "";
    if (text.length < 3 || text.length > 500) throw new RepositoryError(ErrorCode.VALIDATION, "Текст уведомления должен содержать от 3 до 500 символов.", 422);
    const item = {
      id: `NOTIFICATION-${String(this.state.notifications.length + 1).padStart(6, "0")}`,
      employeeId, text, href: "/my-stage",
      author: { id: audience === "admin" ? "ADMIN-01" : "HR-01", role: audience, displayName: audience === "admin" ? "Администратор" : "HR" },
      createdAt: now(),
    };
    this.state.notifications.push(item);
    return envelope(item);
  }

  /**
   * Naive keyword-match stand-in for the real /api/v1/ai/chat (retrieval +
   * Claude tool-use). Same response shape (confident/escalate/sources) so
   * the UI behaves identically in mock and real API mode; the "no confident
   * answer" honesty rule holds here too — no keyword hits, no invented answer.
   * @param {string} question
   */
  async askAIMentor(question) {
    await this.pause();
    const trimmed = String(question ?? "").trim();
    if (!trimmed) throw new RepositoryError(ErrorCode.VALIDATION, "Введите вопрос.", 422);
    const words = trimmed.toLowerCase().split(/[^a-zа-яё0-9]+/).filter((word) => word.length > 3);
    const scored = this.state.learningMaterials
      .filter((material) => material.status === "active")
      .map((material) => {
        const haystack = [material.title, material.summary, ...(material.content ?? [])].join(" ").toLowerCase();
        const hits = words.filter((word) => haystack.includes(word)).length;
        return { material, hits };
      })
      .filter((entry) => entry.hits > 0)
      .sort((a, b) => b.hits - a.hits)
      .slice(0, 2);

    if (!scored.length) {
      const response = {
        answer: "В базе знаний нет уверенного ответа на этот вопрос. Обратитесь к своему наставнику или куратору.",
        confident: false, escalate: true, sources: [],
      };
      this.aiChatHistory ??= [];
      this.aiChatHistory.push({ id: `CHAT-${Date.now()}`, question: trimmed, answer: response, createdAt: now() });
      return envelope(response);
    }
    const answer = scored
      .map(({ material }) => (material.content ?? [])[0] ?? material.summary)
      .filter(Boolean)
      .join(" ");
    const response = {
      answer,
      confident: true, escalate: false,
      sources: scored.map(({ material }) => ({ materialId: material.id, title: material.title, courseTitle: material.courseTitle })),
    };
    this.aiChatHistory ??= [];
    this.aiChatHistory.push({ id: `CHAT-${Date.now()}`, question: trimmed, answer: response, createdAt: now() });
    return envelope(response);
  }

  async getAIMentorHistory() {
    await this.pause();
    return { items: [...(this.aiChatHistory ?? [])], meta: { source: "mock" } };
  }

  async clearAIMentorHistory() {
    await this.pause();
    this.aiChatHistory = [];
  }

  async getAIMentorAdminStatus() {
    await this.pause();
    const completed = Object.keys(unicraftTranscriptContent).length;
    const total = unicraftMediaFiles.length;
    return envelope({
      releaseReady: false,
      runtime: {
        ready: true,
        searchAvailable: true,
        chatAvailable: true,
        geminiModel: "mock",
      },
      credentials: {
        voyageConfigured: false,
        geminiConfigured: false,
      },
      index: {
        available: true,
        provider: "mock:keyword",
        dimensions: 0,
        chunks: learningMaterials.filter((material) => material.hasTranscript).length,
        materials: learningMaterials.length,
        generatedAt: now(),
      },
      transcription: {
        available: true,
        state: completed === total ? "complete" : "running",
        completed,
        failed: 0,
        total,
        progressPercent: total ? completed / total * 100 : 0,
        current: null,
        failures: [],
        updatedAt: now(),
      },
      evaluation: {
        available: false,
        passed: false,
        search: { passed: 0, total: 0 },
        groundedChat: { passed: 0, total: 0 },
        refusalChat: { passed: 0, total: 0 },
      },
    });
  }
}

export const developmentRepository = new MockDevelopmentRepository();
