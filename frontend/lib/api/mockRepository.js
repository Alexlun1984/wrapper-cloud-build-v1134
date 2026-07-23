// @ts-check

import { API_CONTRACT_VERSION } from "./contracts.js";
import { createMockDataSet, getFixtureEmployeeIds, getFixturePracticalTaskIds } from "./adapters.js";
import { ErrorCode, RepositoryError } from "./errors.js";
import {
  AttestationStatus,
  PracticeDecision,
  PracticeStatus,
  RiskStatus,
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
