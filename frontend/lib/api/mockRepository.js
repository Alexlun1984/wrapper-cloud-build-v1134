// @ts-check

import { API_CONTRACT_VERSION } from "./contracts.js";
import { createMockDataSet, getFixtureEmployeeIds, getFixturePracticalTaskIds } from "./adapters.js";
import { ErrorCode, RepositoryError } from "./errors.js";
import {
  AttestationStatus,
  PracticeDecision,
  PracticeStatus,
  RiskStatus,
  StageStatus,
  UserRole,
  businessRules,
  resolveConflictingScores,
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
function assertAssignedMaster(task, actor) {
  if (actor.role !== UserRole.MASTER || !businessRules.practiceReview.allowedReviewerRoles.includes(actor.role)) {
    throw new RepositoryError(ErrorCode.FORBIDDEN, "Проверять практику может только мастер.", 403, { role: actor.role });
  }
  if (businessRules.practiceReview.assignedReviewerOnly && actor.id !== task.assignedReviewer.id) {
    throw new RepositoryError(
      ErrorCode.FORBIDDEN,
      `Практику может проверить только назначенный мастер ${task.assignedReviewer.displayName}.`,
      403,
      { reviewerId: actor.id, assignedReviewerId: task.assignedReviewer.id },
    );
  }
}

export class MockDevelopmentRepository {
  /** @param {{ latencyMs?: number }=} options */
  constructor(options = {}) {
    this.latencyMs = options.latencyMs ?? 120;
    this.state = createMockDataSet();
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
    const allItems = this.state.employees;
    const items = allItems.filter((employee) => {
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
    });

    return envelope({
      items,
      total: items.length,
      summary: {
        total: allItems.length,
        risk: allItems.filter((employee) => employee.risk.isInRiskZone).length,
        overdue: allItems.filter((employee) => employee.stage.status === "overdue").length,
        readyAfterAttestation: allItems.filter((employee) => employee.coefficient.eligibleAfterAttestation).length,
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

  /**
   * @param {import("./contracts.js").CreateEmployeeInput} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async createEmployee(input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    if (actor.role !== UserRole.HR) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Создавать карточки сотрудников может только HR.", 403);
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
   * @param {import("./contracts.js").AssignDevelopmentPlanInput} input
   * @param {import("./contracts.js").ReviewActor=} actor
   */
  async assignDevelopmentPlan(employeeId, input, actor = { id: "HR-01", role: UserRole.HR, displayName: "HR-01" }) {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { employeeId });
    if (actor.role !== UserRole.HR) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Назначать программу развития может только HR.", 403);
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
  async assignPracticalTask(employeeId, input, actor = { id: "MASTER-02", role: UserRole.MASTER, displayName: "Мастер-02" }) {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { employeeId });
    if (actor.role !== UserRole.MASTER) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Назначать практику может только мастер.", 403);
    }
    employee.version ??= 1;
    assertVersion(employee, input.expectedVersion);
    if (this.state.practicalTasks.some((task) => task.employee.id === employeeId && ![PracticeStatus.CONFIRMED, PracticeStatus.CHECK_FAILED].includes(task.status))) {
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

  /** @param {string=} employeeId */
  async getMyDevelopment(employeeId = "EMP-TEST-002") {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) throw new RepositoryError(ErrorCode.NOT_FOUND, "Траектория сотрудника не найдена.", 404, { employeeId });
    const tasks = this.state.practicalTasks
      .filter((item) => item.employee.id === employeeId)
      .sort((left, right) => right.attemptNumber - left.attemptNumber);
    const task = tasks.find((item) => ![PracticeStatus.CONFIRMED, PracticeStatus.CHECK_FAILED].includes(item.status)) ?? tasks[0] ?? null;
    return envelope({ employee, nextPracticeTask: task });
  }

  /** @param {string} id */
  async getPracticalTask(id) {
    await this.pause();
    const task = this.state.practicalTasks.find((item) => item.id === id);
    if (!task) throw new RepositoryError(ErrorCode.NOT_FOUND, "Практическое задание не найдено.", 404, { id });
    return envelope(task);
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").PracticeSubmissionInput} input
   */
  async submitPracticeAttempt(id, input) {
    await this.pause();
    const task = this.state.practicalTasks.find((item) => item.id === id);
    if (!task) throw new RepositoryError(ErrorCode.NOT_FOUND, "Практическое задание не найдено.", 404, { id });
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
    const employee = this.state.employees.find((item) => item.id === task.employee.id);
    if (employee) {
      employee.practice.status = PracticeStatus.AWAITING_REVIEW;
      employee.practice.statusLabel = statusLabels.practice[PracticeStatus.AWAITING_REVIEW];
      employee.nextStep = { description: "Дождаться проверки практики мастером", owner: "Мастер", scenario: "Практика отправлена" };
    }
    return envelope({
      operationId: nextOperationId(), status: "completed", entityId: task.id, version: task.version,
    });
  }

  /** @param {any} task */
  createNextAttempt(task) {
    const attemptNumber = task.attemptNumber + 1;
    const id = `${task.rootTaskId}-A${attemptNumber}`;
    const existing = this.state.practicalTasks.find((item) => item.id === id);
    if (existing) return existing;
    const createdAt = now();
    const nextAttempt = {
      ...clone(task),
      id,
      rootTaskId: task.rootTaskId,
      attemptNumber,
      status: PracticeStatus.ASSIGNED,
      statusLabel: statusLabels.practice[PracticeStatus.ASSIGNED],
      assignedAt: createdAt.slice(0, 10),
      evidence: [],
      criteria: task.criteria.map((criterion) => ({ ...criterion, passed: false })),
      draftComment: "",
      assessments: [],
      reviewHistory: [],
      currentReview: null,
      auditTrail: [{ type: "attempt_created", sourceAttemptId: task.id, createdAt }],
      version: 1,
    };
    task.nextAttemptId = nextAttempt.id;
    this.state.practicalTasks.push(nextAttempt);
    return nextAttempt;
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
    assertAssignedMaster(task, actor);
    assertVersion(task, input.expectedVersion);
    assertScore(input.score, businessRules.practiceReview.scoreRange);

    if (![PracticeDecision.CONFIRMED, PracticeDecision.CHECK_FAILED].includes(input.decision)) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Отклонение задания не поддерживается.", 422);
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
    if (input.decision === PracticeDecision.CONFIRMED && !allRequiredPassed) {
      throw new RepositoryError(ErrorCode.VALIDATION, "Для подтверждения отметьте все обязательные критерии.", 422);
    }
    if (
      input.decision === PracticeDecision.CHECK_FAILED
      && input.comment.trim().length < businessRules.practiceReview.minimumFailureCommentLength
    ) {
      throw new RepositoryError(
        ErrorCode.VALIDATION,
        `Для непройденной проверки нужен комментарий не короче ${businessRules.practiceReview.minimumFailureCommentLength} символов.`,
        422,
      );
    }

    const existingAssessmentIndex = task.assessments.findIndex((assessment) => assessment.reviewerId === actor.id);
    const previousAssessment = existingAssessmentIndex >= 0 ? task.assessments[existingAssessmentIndex] : null;
    if (previousAssessment?.decision === PracticeDecision.CHECK_FAILED) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Неудачная попытка уже закрыта. Используйте созданную следующую попытку.", 409);
    }
    if (previousAssessment && (input.revisionReason?.trim().length ?? 0) < businessRules.practiceReview.minimumEditReasonLength) {
      throw new RepositoryError(
        ErrorCode.VALIDATION,
        `Для изменения оценки укажите причину не короче ${businessRules.practiceReview.minimumEditReasonLength} символов.`,
        422,
      );
    }

    const updatedAt = now();
    const assessment = {
      id: previousAssessment?.id ?? `${task.id}-ASSESSMENT-${task.assessments.length + 1}`,
      reviewerId: actor.id,
      reviewerRole: actor.role,
      reviewerName: actor.displayName,
      decision: input.decision,
      score: input.score,
      comment: input.comment.trim(),
      criteria: clone(input.criteria),
      updatedAt,
    };

    if (previousAssessment) {
      task.reviewHistory.push({
        ...clone(previousAssessment),
        action: "review_revised",
        revisionReason: input.revisionReason.trim(),
        replacedAt: updatedAt,
      });
      task.assessments[existingAssessmentIndex] = assessment;
    } else {
      task.assessments.push(assessment);
    }

    const effectiveScore = resolveConflictingScores(task.assessments.map((item) => item.score));
    const effectiveDecision = task.assessments.every((item) => item.decision === PracticeDecision.CONFIRMED)
      ? PracticeDecision.CONFIRMED
      : PracticeDecision.CHECK_FAILED;
    task.currentReview = assessment;
    task.status = effectiveDecision === PracticeDecision.CONFIRMED ? PracticeStatus.CONFIRMED : PracticeStatus.CHECK_FAILED;
    task.statusLabel = statusLabels.practice[task.status];
    task.version += 1;
    task.auditTrail.push({ type: previousAssessment ? "review_revised" : "review_created", actorId: actor.id, at: updatedAt });

    const employee = this.state.employees.find((item) => item.id === task.employee.id);
    let nextAttempt = null;
    if (employee) {
      if (effectiveDecision === PracticeDecision.CHECK_FAILED) {
        employee.practice.failedChecks += previousAssessment?.decision === PracticeDecision.CHECK_FAILED ? 0 : 1;
        if (employee.practice.failedChecks >= businessRules.risk.failedChecksThreshold) {
          employee.risk.status = RiskStatus.AT_RISK;
          employee.risk.statusLabel = statusLabels.risk[RiskStatus.AT_RISK];
          employee.risk.severity = "high";
          employee.risk.reason = `Не пройдены ${employee.practice.failedChecks} проверки`;
          employee.risk.owner = "HR";
          employee.risk.isInRiskZone = true;
          employee.risk.source = "failed_checks";
        }
        if (businessRules.practiceReview.failedCheckCreatesNewAttempt) {
          nextAttempt = this.createNextAttempt(task);
          employee.practice.status = PracticeStatus.ASSIGNED;
          employee.practice.statusLabel = statusLabels.practice[PracticeStatus.ASSIGNED];
        }
      } else {
        employee.practice.status = PracticeStatus.CONFIRMED;
        employee.practice.statusLabel = statusLabels.practice[PracticeStatus.CONFIRMED];
        employee.practice.failedChecks = 0;
        if (businessRules.risk.exitOnSuccessfulAttempt && employee.risk.source === "failed_checks") {
          employee.risk.status = RiskStatus.NO_RISK;
          employee.risk.statusLabel = statusLabels.risk[RiskStatus.NO_RISK];
          employee.risk.severity = "safe";
          employee.risk.reason = "—";
          employee.risk.isInRiskZone = false;
          employee.risk.source = "none";
        }
      }
    }

    return envelope({
      operationId: nextOperationId(),
      status: "completed",
      entityId: task.id,
      version: task.version,
      effectiveScore,
      effectiveDecision,
      nextAttempt: nextAttempt ? { id: nextAttempt.id, attemptNumber: nextAttempt.attemptNumber, status: nextAttempt.status } : undefined,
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
    assertAssignedMaster(task, actor);
    assertVersion(task, input.expectedVersion);
    if (!businessRules.practiceReview.confirmationCanBeCancelled || task.currentReview?.decision !== PracticeDecision.CONFIRMED) {
      throw new RepositoryError(ErrorCode.CONFLICT, "Отменить можно только действующее подтверждение.", 409);
    }
    if (input.reason.trim().length < businessRules.practiceReview.minimumCancellationReasonLength) {
      throw new RepositoryError(
        ErrorCode.VALIDATION,
        `Для отмены подтверждения укажите причину не короче ${businessRules.practiceReview.minimumCancellationReasonLength} символов.`,
        422,
      );
    }

    const cancelledAt = now();
    task.reviewHistory.push({
      ...clone(task.currentReview),
      action: "confirmation_cancelled",
      cancellationReason: input.reason.trim(),
      cancelledAt,
      cancelledBy: actor.id,
    });
    task.auditTrail.push({ type: "confirmation_cancelled", actorId: actor.id, reason: input.reason.trim(), at: cancelledAt });
    task.assessments = [];
    task.currentReview = null;
    task.status = PracticeStatus.AWAITING_REVIEW;
    task.statusLabel = statusLabels.practice[PracticeStatus.AWAITING_REVIEW];
    task.version += 1;

    const employee = this.state.employees.find((item) => item.id === task.employee.id);
    if (employee) {
      employee.practice.status = PracticeStatus.AWAITING_REVIEW;
      employee.practice.statusLabel = statusLabels.practice[PracticeStatus.AWAITING_REVIEW];
    }

    return envelope({
      operationId: nextOperationId(),
      status: "completed",
      entityId: task.id,
      version: task.version,
      cancelled: true,
    });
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
    if (actor.role !== businessRules.attestation.resultRecordedByRole) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Результат аттестации фиксирует мастер.", 403, { role: actor.role });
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
}

export const developmentRepository = new MockDevelopmentRepository();
