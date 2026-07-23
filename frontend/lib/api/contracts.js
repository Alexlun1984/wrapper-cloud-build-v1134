// @ts-check

/**
 * Черновые frontend-контракты. Файл не выполняет сетевые запросы: JSDoc-типы
 * описывают форму данных, которую позднее должен вернуть backend.
 */

export const API_CONTRACT_VERSION = "development-draft-2026-07-23-v6";

/** @typedef {"employee" | "hr" | "master" | "mentor" | "manager" | "admin"} UserRole */
/** @typedef {"not_started" | "in_progress" | "blocked" | "overdue" | "ready_for_review" | "completed"} StageStatus */
/** @typedef {"not_required" | "assigned" | "in_progress" | "awaiting_review" | "confirmed" | "check_failed"} PracticeStatus */
/** @typedef {"not_ready" | "ready" | "scheduled" | "passed" | "failed"} AttestationStatus */
/** @typedef {"no_risk" | "attention_required" | "at_risk"} RiskStatus */
/** @typedef {"confirmed" | "check_failed"} PracticeDecision */
/** @typedef {"idle" | "loading" | "success" | "empty" | "pending" | "completed" | "failed" | "conflict"} OperationStatus */

/**
 * @typedef ApiMeta
 * @property {string} contractVersion
 * @property {string} requestId
 * @property {string} generatedAt
 * @property {"mock" | "fixture" | "duckdb"} source
 */

/**
 * @template T
 * @typedef ApiEnvelope
 * @property {T} data
 * @property {ApiMeta} meta
 */

/**
 * @typedef EmployeeListFilters
 * @property {string=} query
 * @property {"all" | "risk" | "ready"=} scope
 */

/**
 * @typedef PracticeCriterionInput
 * @property {string} id
 * @property {boolean} passed
 */

/**
 * @typedef PracticeReviewInput
 * @property {PracticeDecision} decision
 * @property {PracticeCriterionInput[]} criteria
 * @property {number} score
 * @property {string} comment
 * @property {string=} revisionReason
 * @property {number} expectedVersion
 */

/**
 * @typedef ReviewActor
 * @property {string} id
 * @property {UserRole} role
 * @property {string} displayName
 */

/**
 * @typedef OperationResult
 * @property {string} operationId
 * @property {"completed"} status
 * @property {string} entityId
 * @property {number} version
 * @property {number=} effectiveScore
 * @property {PracticeDecision=} effectiveDecision
 * @property {{ id: string, attemptNumber: number, status: PracticeStatus }=} nextAttempt
 */

/**
 * @typedef ConfirmationCancellationInput
 * @property {string} reason
 * @property {number} expectedVersion
 */

/**
 * @typedef AttestationInput
 * @property {"passed" | "failed"} status
 * @property {number} score
 * @property {string} comment
 * @property {number} expectedVersion
 */

/**
 * @typedef CoefficientChangeInput
 * @property {number} value
 * @property {string} reason
 * @property {number} expectedVersion
 */

/**
 * @typedef CreateEmployeeInput
 * @property {string} id
 * @property {string} displayName
 * @property {string} branchId
 * @property {string} employmentStatus
 * @property {string} jobTitle
 * @property {number} initialCoefficient
 */

/**
 * @typedef AssignDevelopmentPlanInput
 * @property {string} planId
 * @property {string} planTitle
 * @property {string} stageTitle
 * @property {string} plannedEndDate
 * @property {number} position
 * @property {number} total
 * @property {number} expectedVersion
 */

/**
 * @typedef PracticalTaskAssignmentInput
 * @property {string} title
 * @property {string} kitCode
 * @property {string} dueAt
 * @property {string} criteriaVersion
 * @property {{ id: string, label: string, required: boolean }[]} criteria
 * @property {number} expectedVersion
 */

/**
 * @typedef PracticeSubmissionInput
 * @property {string} comment
 * @property {File[]} photos
 * @property {number} expectedVersion
 */

export {};
