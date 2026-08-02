// @ts-check

import { employees, practicalTasks } from "../fixtures.js";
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

const stageStatusByLabel = Object.freeze({
  "Не начат": StageStatus.NOT_STARTED,
  "В работе": StageStatus.IN_PROGRESS,
  "Заблокирован": StageStatus.BLOCKED,
  "Просрочен": StageStatus.OVERDUE,
  "Готов к проверке": StageStatus.READY_FOR_REVIEW,
  "Завершён": StageStatus.COMPLETED,
});

const practiceStatusByLabel = Object.freeze({
  "Не требуется": PracticeStatus.NOT_REQUIRED,
  "Назначено": PracticeStatus.ASSIGNED,
  "В работе": PracticeStatus.IN_PROGRESS,
  "Отправлено": PracticeStatus.AWAITING_REVIEW,
  "На проверке": PracticeStatus.AWAITING_REVIEW,
  "Закрыто": PracticeStatus.CLOSED,
  "Подтверждено": PracticeStatus.CLOSED,
  "Переделка": PracticeStatus.CLOSED,
  "Не пройдено": PracticeStatus.CLOSED,
});

const stageIdByTitle = Object.freeze({
  "Организационный онбординг": "STAGE-ONBOARDING",
  "Первый месяц адаптации": "STAGE-ADAPTATION",
  "Подтверждение K2.1": "STAGE-K21",
  "Подтверждение K3.1": "STAGE-K31",
  "Развитие наставничества": "STAGE-MENTORING",
});

/** @param {string} value */
function toIsoDate(value) {
  const match = /^(\d{2})\.(\d{2})\.(\d{4})$/.exec(value);
  return match ? `${match[3]}-${match[2]}-${match[1]}` : value;
}

/** @param {string} value */
function toIsoDateTime(value) {
  const match = /^(\d{2})\.(\d{2})\.(\d{4}),\s*(\d{2}):(\d{2})$/.exec(value);
  return match ? `${match[3]}-${match[2]}-${match[1]}T${match[4]}:${match[5]}:00+03:00` : value;
}

/** @param {string} value */
function toCoefficient(value) {
  const parsed = Number(value.replace(",", "."));
  return Number.isFinite(parsed) ? parsed : 0;
}

/** @param {string} result */
function reviewDecision(result) {
  if (result === "Подтверждено") return PracticeDecision.ACCEPTED;
  if (result === "Переделка") return PracticeDecision.ACCEPTED_WITH_COMMENTS;
  return PracticeDecision.NOT_ACCEPTED;
}

/** @param {string} result */
function reviewScore(result) {
  if (result === "Подтверждено") return 10;
  if (result === "Переделка") return 7;
  return 0;
}

/** @param {string} result */
function reviewDecisionLabel(result) {
  return statusLabels.practiceDecision[reviewDecision(result)];
}

/** @param {(typeof employees)[number]} employee */
export function toEmployeeDto(employee) {
  const stageStatus = stageStatusByLabel[employee.stageStatus] ?? StageStatus.IN_PROGRESS;
  const practiceStatus = practiceStatusByLabel[employee.taskStatus] ?? PracticeStatus.ASSIGNED;
  const attestationStatus = employee.readiness ? AttestationStatus.PASSED : AttestationStatus.NOT_READY;
  const thresholdRisk = employee.failedChecks >= businessRules.risk.failedChecksThreshold;
  const riskStatus = thresholdRisk || employee.risk === "high"
    ? RiskStatus.AT_RISK
    : employee.risk === "safe"
      ? RiskStatus.NO_RISK
      : RiskStatus.ATTENTION_REQUIRED;
  const branch = employeeProfileReferences.branches.find((item) => item.id === employee.studio)
    ?? employeeProfileReferences.branches[0];
  const employmentStatus = employee.personStatus === "стажёр" ? "probation" : "active";
  const jobTitle = employee.role.includes("наставник") ? "master" : "wrapper";
  const statusLabel = employeeProfileReferences.statuses.find((item) => item.code === employmentStatus)?.title ?? employmentStatus;
  const jobTitleLabel = employeeProfileReferences.jobTitles.find((item) => item.code === jobTitle)?.title ?? jobTitle;

  return {
    id: employee.id,
    displayName: employee.name,
    lastName: employee.lastName,
    firstName: employee.firstName,
    patronymic: employee.patronymic,
    photo: employee.photo,
    qualification: employee.qualification,
    development: employee.development,
    sourceSheet: employee.sourceSheet,
    sourceCoefficients: employee.sourceCoefficients ?? {
      polyurethane: employee.coefficient ?? null,
      pvc: null,
    },
    ratings: employee.ratings ?? {},
    managerComment: employee.managerComment ?? "",
    expertAssessment: employee.expertAssessment ?? "",
    workQualities: employee.workQualities ?? "",
    hrDevelopmentComment: employee.hrDevelopmentComment ?? "",
    branchId: branch.id,
    branchTitle: employee.branchTitle || branch.title,
    teamId: employee.teamId ?? "TEAM-PRODUCTION",
    teamTitle: employee.teamTitle ?? "Производственная команда",
    assignedMaster: employee.assignedMaster ?? { id: "EMP-040", role: UserRole.MASTER, displayName: "Орлов Денис Сергеевич" },
    isMentor: Boolean(employee.isMentor),
    menteeIds: employee.menteeIds ?? [],
    mentorSupplementByn: Number(employee.mentorSupplementByn ?? (employee.isMentor ? 720 : 0)),
    isCurator: Boolean(employee.isCurator),
    curatedStudentIds: employee.curatedStudentIds ?? [],
    curatorSupplementByn: Number(employee.curatorSupplementByn ?? (employee.isCurator ? 720 : 0)),
    employmentStatus,
    employmentStatusLabel: statusLabel,
    jobTitle,
    jobTitleLabel,
    access: { blocked: false, reason: "", updatedAt: "2026-07-21T14:30:00+03:00" },
    learningAccessBlocked: false,
    version: 1,
    stage: {
      id: stageIdByTitle[employee.stage] ?? "",
      title: employee.stage,
      status: stageStatus,
      statusLabel: statusLabels.stage[stageStatus],
      progressPercent: employee.progress,
      plannedEndDate: toIsoDate(employee.plannedEnd),
      position: employee.skills.length ? 1 : 0,
      total: Math.max(employee.skills.length, 1),
    },
    coefficient: {
      current: toCoefficient(employee.coefficient),
      target: toCoefficient(employee.targetCoefficient),
      version: 1,
      history: [],
      attestation: {
        status: attestationStatus,
        statusLabel: statusLabels.attestation[attestationStatus],
        score: employee.readiness ? 100 : null,
        comment: "",
        recordedBy: employee.readiness ? "Комиссия" : null,
        version: 1,
      },
      eligibleAfterAttestation: attestationStatus === businessRules.coefficient.requiredAttestationStatus,
    },
    practice: {
      summary: employee.practice,
      status: practiceStatus,
      statusLabel: statusLabels.practice[practiceStatus],
      decision: practiceStatus === PracticeStatus.CLOSED ? reviewDecision(employee.taskStatus) : null,
      decisionLabel: practiceStatus === PracticeStatus.CLOSED ? reviewDecisionLabel(employee.taskStatus) : null,
      failedChecks: employee.failedChecks,
    },
    shift: { statusLabel: employee.shiftStatus },
    risk: {
      status: riskStatus,
      statusLabel: statusLabels.risk[riskStatus],
      severity: employee.risk,
      reason: thresholdRisk ? `Не пройдены ${employee.failedChecks} проверки` : employee.riskReason,
      owner: employee.owner,
      isInRiskZone: riskStatus !== RiskStatus.NO_RISK,
      source: thresholdRisk ? "failed_checks" : employee.risk === "safe" ? "none" : "development_signal",
    },
    nextStep: {
      description: employee.nextStep,
      owner: employee.owner,
      scenario: employee.scenario,
    },
    skills: employee.skills.map((skill, index) => ({
      id: `${employee.id}-SKILL-${index + 1}`,
      name: skill.name,
      statusLabel: skill.state,
    })),
    reviewHistory: employee.attempts.map((attempt, index) => ({
      id: `${employee.id}-REVIEW-${index + 1}`,
      reviewedAt: toIsoDate(attempt.date),
      taskTitle: attempt.task,
      decision: reviewDecision(attempt.result),
      decisionLabel: reviewDecisionLabel(attempt.result),
      score: reviewScore(attempt.result),
      reviewerId: attempt.reviewer,
    })),
    updatedAt: "2026-07-21T14:30:00+03:00",
  };
}

/** @param {(typeof practicalTasks)[keyof typeof practicalTasks]} task */
export function toPracticalTaskDto(task) {
  const status = practiceStatusByLabel[task.status] ?? PracticeStatus.ASSIGNED;
  const reviewerId = task.reviewerId ?? "EMP-040";
  const reviewerName = task.reviewerName ?? "Орлов Денис Сергеевич";
  const assessment = task.review ? {
    id: task.review.id,
    reviewerId,
    reviewerRole: UserRole.MASTER,
    reviewerName,
    decision: task.review.decision,
    score: task.review.score,
    comment: task.review.comment,
    criteria: task.criteria.map((criterion) => ({ id: criterion.id, passed: criterion.checked })),
    updatedAt: task.review.reviewedAt,
    version: task.review.version,
  } : null;
  return {
    id: task.id,
    rootTaskId: task.id,
    employee: { id: task.employeeId, displayName: task.employeeName },
    kitCode: task.kit,
    title: task.title,
    attemptNumber: task.attempt,
    status,
    statusLabel: statusLabels.practice[status],
    assignedAt: toIsoDate(task.assignedAt),
    dueAt: toIsoDateTime(task.dueAt),
    criteriaVersion: task.criteriaVersion,
    evidence: task.evidence.map((item, index) => ({
      id: `${task.id}-EVIDENCE-${index + 1}`,
      type: item.type,
      label: item.label,
      mimeType: item.type === "video" ? "video/mp4" : "image/jpeg",
    })),
    criteria: task.criteria.map((criterion) => ({
      id: criterion.id,
      label: criterion.label,
      required: true,
      passed: criterion.checked,
    })),
    draftComment: task.initialComment,
    assignedReviewer: {
      id: reviewerId,
      role: UserRole.MASTER,
      displayName: reviewerName,
    },
    assessments: assessment ? [assessment] : [],
    reviewHistory: [],
    auditTrail: assessment ? [{
      type: "review_created", actorId: reviewerId, actorRole: UserRole.MASTER,
      decision: assessment.decision, score: assessment.score, version: assessment.version, at: assessment.updatedAt,
    }] : [],
    currentReview: assessment,
    version: assessment?.version ?? 1,
  };
}

export function createMockDataSet() {
  const stageCreatedAt = "2026-07-24T00:00:00Z";
  return {
    employees: employees.map(toEmployeeDto),
    practicalTasks: Object.values(practicalTasks).map(toPracticalTaskDto),
    employeeAuditEvents: [],
    stages: [
      { id: "STAGE-ONBOARDING", code: "ONBOARDING", title: "Организационный онбординг", description: "Введение в правила, безопасность и процессы студии.", position: 1, durationDays: 7, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "STAGE-ADAPTATION", code: "ADAPTATION", title: "Первый месяц адаптации", description: "Базовое обучение и практика под контролем наставника.", position: 2, durationDays: 30, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "STAGE-K21", code: "K2.1", title: "Подтверждение K2.1", description: "Подтверждение базовых операций и качества.", position: 3, durationDays: 30, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "STAGE-K31", code: "K3.1", title: "Подтверждение K3.1", description: "Подтверждение сложных операций на целом элементе.", position: 4, durationDays: 45, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "STAGE-MENTORING", code: "MENTORING", title: "Развитие наставничества", description: "Развитие навыков обратной связи и наставничества.", position: 5, durationDays: 60, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
    ],
    skills: [
      { id: "SKILL-WORKSPACE-SAFETY", code: "WORKSPACE_SAFETY", title: "Безопасность рабочего места", description: "Подготовка безопасной рабочей зоны, инструмента и средств защиты.", category: "safety", level: "basic", criteria: ["Рабочая зона освобождена и защищена", "Инструмент и средства защиты подготовлены"], evidenceTypes: ["checklist", "practical_review"], validityDays: 0, position: 1, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "SKILL-SURFACE-PREP", code: "SURFACE_PREPARATION", title: "Подготовка поверхности", description: "Очистка, обезжиривание и финальный контроль поверхности перед оклейкой.", category: "preparation", level: "basic", criteria: ["Загрязнения удалены", "Поверхность обезжирена без остатка состава", "Выполнен визуальный контроль"], evidenceTypes: ["photo", "checklist", "practical_review"], validityDays: 0, position: 2, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "SKILL-FLAT-APPLICATION", code: "FLAT_APPLICATION", title: "Оклейка плоской поверхности", description: "Позиционирование и нанесение плёнки на плоский элемент без дефектов.", category: "application", level: "basic", criteria: ["Плёнка позиционирована без перекоса", "На рабочей поверхности нет складок и пузырей"], evidenceTypes: ["photo", "video", "practical_review"], validityDays: 0, position: 3, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "SKILL-EDGE-FINISH", code: "EDGE_FINISHING", title: "Обработка кромок", description: "Подворот, прогрев и завершение кромок по стандарту качества.", category: "finishing", level: "intermediate", criteria: ["Кромка равномерно подвернута", "Финишный прогрев выполнен без повреждения плёнки"], evidenceTypes: ["photo", "practical_review"], validityDays: 0, position: 4, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "SKILL-DEFECT-CONTROL", code: "DEFECT_CONTROL", title: "Контроль дефектов", description: "Самостоятельное выявление дефектов до сдачи работы.", category: "quality", level: "intermediate", criteria: ["Проведён осмотр всей рабочей поверхности", "Выявленные дефекты устранены или зафиксированы"], evidenceTypes: ["photo", "checklist", "practical_review"], validityDays: 0, position: 5, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "SKILL-HOOD-FULL", code: "HOOD_FULL", title: "Оклейка капота целиком", description: "Самостоятельная оклейка целого капота.", category: "application", level: "intermediate", criteria: ["Полотно уложено без видимых дефектов", "Геометрия и кромки соответствуют стандарту"], evidenceTypes: ["photo", "video", "practical_review"], validityDays: 0, position: 6, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "SKILL-MIRROR", code: "MIRROR_APPLICATION", title: "Оклейка зеркала", description: "Оклейка элемента со сложной криволинейной геометрией.", category: "application", level: "advanced", criteria: ["Плёнка сформована без перегрева", "Стыки и кромки соответствуют стандарту"], evidenceTypes: ["photo", "video", "practical_review"], validityDays: 0, position: 7, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "SKILL-BUMPER", code: "BUMPER_APPLICATION", title: "Оклейка бампера", description: "Оклейка сложного объёмного элемента.", category: "application", level: "advanced", criteria: ["Натяжение распределено без критических напряжений", "Углубления и кромки обработаны по стандарту"], evidenceTypes: ["photo", "video", "practical_review"], validityDays: 0, position: 8, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "SKILL-REAR-FENDER", code: "REAR_FENDER_FULL", title: "Оклейка заднего крыла целиком", description: "Оклейка крупного сложного элемента.", category: "application", level: "advanced", criteria: ["Рабочая поверхность оклеена без дефектов", "Сопряжения и кромки завершены по стандарту"], evidenceTypes: ["photo", "video", "practical_review"], validityDays: 0, position: 9, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "SKILL-TEAMWORK", code: "TEAMWORK", title: "Командная работа", description: "Согласованное выполнение общей работы и передача статуса.", category: "soft", level: "advanced", criteria: ["Роль и границы ответственности соблюдены", "Статус и риски своевременно сообщены команде"], evidenceTypes: ["practical_review", "attestation"], validityDays: 0, position: 10, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
    ],
    skillKits: [
      { id: "KIT-K21", code: "K2.1", title: "Комплект К2.1", description: "Базовая подготовка и нанесение на простую поверхность.", position: 1, skillIds: ["SKILL-WORKSPACE-SAFETY", "SKILL-SURFACE-PREP", "SKILL-FLAT-APPLICATION"], confirmationStatus: "requires_catalog_owner_review", sourceRef: "domain-dictionaries.json", status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "KIT-K31", code: "K3.1", title: "Комплект К3.1", description: "Работа с целым элементом и подтверждение качества кромок.", position: 2, skillIds: ["SKILL-WORKSPACE-SAFETY", "SKILL-SURFACE-PREP", "SKILL-FLAT-APPLICATION", "SKILL-EDGE-FINISH", "SKILL-DEFECT-CONTROL", "SKILL-HOOD-FULL"], confirmationStatus: "confirmed_in_qualification_source", sourceRef: "qualification-source", status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "KIT-K4", code: "K4", title: "Комплект К4", description: "Переход к сложной криволинейной геометрии.", position: 3, skillIds: ["SKILL-WORKSPACE-SAFETY", "SKILL-SURFACE-PREP", "SKILL-EDGE-FINISH", "SKILL-DEFECT-CONTROL", "SKILL-HOOD-FULL", "SKILL-MIRROR"], confirmationStatus: "confirmed_in_learning_source", sourceRef: "learning-source", status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "KIT-K6", code: "K6", title: "Комплект К6", description: "Сложные объёмные и крупные элементы автомобиля.", position: 4, skillIds: ["SKILL-WORKSPACE-SAFETY", "SKILL-SURFACE-PREP", "SKILL-EDGE-FINISH", "SKILL-DEFECT-CONTROL", "SKILL-HOOD-FULL", "SKILL-MIRROR", "SKILL-BUMPER", "SKILL-REAR-FENDER"], confirmationStatus: "confirmed_in_qualification_source", sourceRef: "qualification-source", status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
      { id: "KIT-K61", code: "K6.1", title: "Комплект К6.1", description: "Расширенный комплект К6 для сложных работ и взаимодействия в команде.", position: 5, skillIds: ["SKILL-WORKSPACE-SAFETY", "SKILL-SURFACE-PREP", "SKILL-EDGE-FINISH", "SKILL-DEFECT-CONTROL", "SKILL-HOOD-FULL", "SKILL-MIRROR", "SKILL-BUMPER", "SKILL-REAR-FENDER", "SKILL-TEAMWORK"], confirmationStatus: "requires_catalog_owner_review", sourceRef: "domain-dictionaries.json", status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
    ],
    teams: [
      { id: "TEAM-PRODUCTION", title: "Производственная команда", branchId: "MSQ-01", branchTitle: "Производство", masterId: "EMP-040", master: { id: "EMP-040", role: "master", displayName: "Орлов Денис Сергеевич" }, status: "active", version: 1, createdAt: stageCreatedAt, updatedAt: stageCreatedAt },
    ],
  };
}

export function getFixtureEmployeeIds() {
  return employees.map((employee) => employee.id);
}

export function getFixturePracticalTaskIds() {
  return Object.keys(practicalTasks);
}
