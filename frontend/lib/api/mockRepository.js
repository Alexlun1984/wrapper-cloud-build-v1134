// @ts-check

import { API_CONTRACT_VERSION } from "./contracts.js";
import { createMockDataSet, getFixtureEmployeeIds, getFixturePracticalTaskIds } from "./adapters.js";
import { ErrorCode, RepositoryError } from "./errors.js";
import {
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

function nextRequestId() {
  requestSequence += 1;
  return `mock-request-${String(requestSequence).padStart(4, "0")}`;
}

/** @template T @param {T} data */
function envelope(data) {
  return {
    data: clone(data),
    meta: {
      contractVersion: API_CONTRACT_VERSION,
      requestId: nextRequestId(),
      generatedAt: new Date().toISOString(),
      source: "mock",
    },
  };
}

/** @param {number} milliseconds */
function wait(milliseconds) {
  return milliseconds > 0 ? new Promise((resolve) => setTimeout(resolve, milliseconds)) : Promise.resolve();
}

export class MockDevelopmentRepository {
  /** @param {{ latencyMs?: number }=} options */
  constructor(options = {}) {
    this.latencyMs = options.latencyMs ?? 120;
    this.state = createMockDataSet();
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

  /** @param {import("./contracts").EmployeeListFilters=} filters */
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
    if (!employee) {
      throw new RepositoryError(ErrorCode.NOT_FOUND, "Сотрудник не найден.", 404, { id });
    }
    return envelope(employee);
  }

  /** @param {string=} employeeId */
  async getMyDevelopment(employeeId = "EMP-TEST-002") {
    await this.pause();
    const employee = this.state.employees.find((item) => item.id === employeeId);
    if (!employee) {
      throw new RepositoryError(ErrorCode.NOT_FOUND, "Траектория сотрудника не найдена.", 404, { employeeId });
    }
    const task = this.state.practicalTasks.find((item) => item.employee.id === employeeId) ?? null;
    return envelope({ employee, nextPracticeTask: task });
  }

  /** @param {string} id */
  async getPracticalTask(id) {
    await this.pause();
    const task = this.state.practicalTasks.find((item) => item.id === id);
    if (!task) {
      throw new RepositoryError(ErrorCode.NOT_FOUND, "Практическое задание не найдено.", 404, { id });
    }
    return envelope(task);
  }

  /**
   * @param {string} id
   * @param {import("./contracts").PracticeReviewInput} input
   * @param {import("./contracts").ReviewActor} actor
   */
  async submitPracticeReview(id, input, actor) {
    await this.pause();
    const task = this.state.practicalTasks.find((item) => item.id === id);
    if (!task) {
      throw new RepositoryError(ErrorCode.NOT_FOUND, "Практическое задание не найдено.", 404, { id });
    }
    if (!businessRules.practiceReview.allowedReviewerRoles.includes(actor.role) || actor.role !== UserRole.MASTER) {
      throw new RepositoryError(ErrorCode.FORBIDDEN, "Подтверждать практику может только мастер.", 403, { role: actor.role });
    }
    if (input.expectedVersion !== task.version) {
      throw new RepositoryError(
        ErrorCode.CONFLICT,
        "Карточка была изменена. Обновите данные и повторите действие.",
        409,
        { expectedVersion: input.expectedVersion, actualVersion: task.version },
      );
    }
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
    if (
      previousAssessment
      && (input.revisionReason?.trim().length ?? 0) < businessRules.practiceReview.minimumEditReasonLength
    ) {
      throw new RepositoryError(
        ErrorCode.VALIDATION,
        `Для изменения оценки укажите причину не короче ${businessRules.practiceReview.minimumEditReasonLength} символов.`,
        422,
      );
    }

    const passedCount = input.criteria.filter((criterion) => criterion.passed).length;
    const score = Math.round((passedCount / task.criteria.length) * 100);
    const assessment = {
      id: previousAssessment?.id ?? `${task.id}-ASSESSMENT-${task.assessments.length + 1}`,
      reviewerId: actor.id,
      reviewerRole: actor.role,
      reviewerName: actor.displayName,
      decision: input.decision,
      score,
      comment: input.comment.trim(),
      criteria: clone(input.criteria),
      updatedAt: new Date().toISOString(),
    };

    if (previousAssessment) {
      task.reviewHistory.push({
        ...clone(previousAssessment),
        revisionReason: input.revisionReason.trim(),
        replacedAt: assessment.updatedAt,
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
    task.status = effectiveDecision === PracticeDecision.CONFIRMED
      ? PracticeStatus.CONFIRMED
      : PracticeStatus.CHECK_FAILED;
    task.statusLabel = statusLabels.practice[task.status];
    task.version += 1;

    const employee = this.state.employees.find((item) => item.id === task.employee.id);
    if (employee) {
      employee.practice.status = task.status;
      employee.practice.statusLabel = task.statusLabel;
      if (input.decision === PracticeDecision.CHECK_FAILED && previousAssessment?.decision !== PracticeDecision.CHECK_FAILED) {
        employee.practice.failedChecks += 1;
      }
      if (employee.practice.failedChecks >= businessRules.risk.failedChecksThreshold) {
        employee.risk.status = RiskStatus.AT_RISK;
        employee.risk.statusLabel = statusLabels.risk[RiskStatus.AT_RISK];
        employee.risk.severity = "high";
        employee.risk.reason = `Не пройдены ${employee.practice.failedChecks} проверки`;
        employee.risk.isInRiskZone = true;
      }
    }

    operationSequence += 1;
    return envelope({
      operationId: `mock-operation-${String(operationSequence).padStart(4, "0")}`,
      status: "completed",
      entityId: task.id,
      version: task.version,
      effectiveScore,
      effectiveDecision,
    });
  }
}

export const developmentRepository = new MockDevelopmentRepository();
