// @ts-check

/**
 * Черновые frontend-контракты. Файл не выполняет сетевые запросы: JSDoc-типы
 * описывают форму данных, которую позднее должен вернуть backend.
 */

export const API_CONTRACT_VERSION = "development-draft-2026-07-24-v15";

/** @typedef {"employee" | "hr" | "master" | "mentor" | "manager" | "admin"} UserRole */
/** @typedef {"not_started" | "in_progress" | "blocked" | "overdue" | "ready_for_review" | "completed"} StageStatus */
/** @typedef {"not_required" | "assigned" | "in_progress" | "awaiting_review" | "closed"} PracticeStatus */
/** @typedef {"not_ready" | "ready" | "scheduled" | "passed" | "failed"} AttestationStatus */
/** @typedef {"no_risk" | "attention_required" | "at_risk"} RiskStatus */
/** @typedef {"accepted" | "accepted_with_comments" | "not_accepted"} PracticeDecision */
/** @typedef {"idle" | "loading" | "success" | "empty" | "pending" | "completed" | "failed" | "conflict"} OperationStatus */
/** @typedef {"not_started" | "viewed" | "completed" | "passed" | "approved"} LearningProgressStatus */
/** @typedef {"not_started" | "in_progress" | "completed"} LearningCourseProgressStatus */
/** @typedef {"not_started" | "submitted" | "reviewed" | "passed" | "failed"} LearningTestStatus */
/** @typedef {"self_study" | "master_class" | "continuous_pair" | "audit" | "peer_to_peer"} LearningFormat */
/** @typedef {"new" | "probation" | "active" | "suspended" | "dismissed"} EmployeeStatus */
/** @typedef {"active" | "inactive" | "archived"} DevelopmentStageCatalogStatus */
/** @typedef {"safety" | "preparation" | "application" | "finishing" | "quality" | "soft" | "leadership"} SkillCategory */
/** @typedef {"basic" | "intermediate" | "advanced" | "expert"} SkillLevel */
/** @typedef {"photo" | "video" | "checklist" | "practical_review" | "attestation"} SkillEvidenceType */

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
 * @property {boolean=} includeArchived
 */

/**
 * @typedef PracticalTaskListFilters
 * @property {string=} query
 * @property {"all" | "assigned" | "in_progress" | "awaiting_review" | "closed"=} status
 * @property {string=} employeeId
 * @property {string=} reviewerId
 */

/**
 * @typedef AuditEventListFilters
 * @property {string=} query
 * @property {string=} action
 * @property {string=} entityType
 * @property {string=} actorId
 * @property {number=} limit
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
 * @property {number} expectedVersion
 */

/**
 * @typedef DevelopmentStage
 * @property {string} id
 * @property {string} code
 * @property {string} title
 * @property {string} description
 * @property {number} position
 * @property {number} durationDays
 * @property {DevelopmentStageCatalogStatus} status
 * @property {number} version
 * @property {string} createdAt
 * @property {string} updatedAt
 */

/**
 * @typedef Skill
 * @property {string} id
 * @property {string} code
 * @property {string} title
 * @property {string} description
 * @property {SkillCategory} category
 * @property {SkillLevel} level
 * @property {string[]} criteria
 * @property {SkillEvidenceType[]} evidenceTypes
 * @property {number} validityDays
 * @property {number} position
 * @property {DevelopmentStageCatalogStatus} status
 * @property {number} version
 * @property {string} createdAt
 * @property {string} updatedAt
 */

/**
 * @typedef SkillKit
 * @property {string} id
 * @property {string} code
 * @property {string} title
 * @property {string} description
 * @property {number} position
 * @property {string[]} skillIds
 * @property {"confirmed_in_qualification_source" | "confirmed_in_learning_source" | "requires_catalog_owner_review"} confirmationStatus
 * @property {string} sourceRef
 * @property {"active"} status
 * @property {number} version
 * @property {string} createdAt
 * @property {string} updatedAt
 */

/**
 * @typedef CoefficientLevel
 * @property {string} id
 * @property {number} value
 * @property {string} label
 * @property {number} position
 * @property {string} sourceRef
 * @property {number} version
 * @property {string} createdAt
 * @property {string} updatedAt
 */

/**
 * @typedef LearningMaterial
 * @property {string} id
 * @property {string} slug
 * @property {string} courseId
 * @property {string} courseSlug
 * @property {string} courseTitle
 * @property {string} category
 * @property {string} title
 * @property {string} summary
 * @property {"text" | "video_summary" | "ocr_document" | "checklist" | "quality_standard" | "safety_instruction"} materialType
 * @property {boolean} required
 * @property {number} position
 * @property {number} estimatedMinutes
 * @property {string[]} tags
 * @property {string[]} content
 * @property {string} sourceMaterialKey
 * @property {string} sourceVersion
 * @property {"draft" | "reviewed" | "retired"} reviewStatus
 * @property {"active" | "archived"} status
 * @property {number} version
 * @property {string} createdAt
 * @property {string} updatedAt
 * @property {string=} mediaFileName
 * @property {string=} mediaRelativePath
 * @property {string=} mediaContentType
 * @property {number=} mediaSizeBytes
 * @property {number=} mediaDurationSeconds
 */

/**
 * @typedef CoefficientLabelUpdateInput
 * @property {string} label
 * @property {string} reason
 * @property {number} expectedVersion
 */

/**
 * @typedef SkillCreateInput
 * @property {string} id
 * @property {string} code
 * @property {string} title
 * @property {string} description
 * @property {SkillCategory} category
 * @property {SkillLevel} level
 * @property {string[]} criteria
 * @property {SkillEvidenceType[]} evidenceTypes
 * @property {number} validityDays
 * @property {number} position
 * @property {string} reason
 */

/**
 * @typedef SkillUpdateInput
 * @property {string} title
 * @property {string} description
 * @property {SkillCategory} category
 * @property {SkillLevel} level
 * @property {string[]} criteria
 * @property {SkillEvidenceType[]} evidenceTypes
 * @property {number} validityDays
 * @property {number} position
 * @property {"active" | "inactive"} status
 * @property {string} reason
 * @property {number} expectedVersion
 */

/**
 * @typedef StageCreateInput
 * @property {string} id
 * @property {string} code
 * @property {string} title
 * @property {string} description
 * @property {number} position
 * @property {number} durationDays
 * @property {string} reason
 */

/**
 * @typedef StageUpdateInput
 * @property {string} title
 * @property {string} description
 * @property {number} position
 * @property {number} durationDays
 * @property {"active" | "inactive"} status
 * @property {string} reason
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
 */

/**
 * @typedef ConfirmationCancellationInput
 * @deprecated Финальная оценка неизменяема; тип оставлен только для совместимости старого клиента.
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
 * @typedef EmployeeProfileUpdateInput
 * @property {string} lastName
 * @property {string} firstName
 * @property {string} patronymic
 * @property {string} branchId
 * @property {EmployeeStatus} employmentStatus
 * @property {string} jobTitle
 * @property {string} reason
 * @property {number} expectedVersion
 */

/**
 * @typedef AssignDevelopmentPlanInput
 * @property {string} planId
 * @property {string} planTitle
 * @property {string=} stageId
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

/**
 * @typedef PracticeRequestInput
 * @property {string} kitCode
 * @property {string} title
 * @property {string} reason
 */

/**
 * @typedef PracticeRequestDeclineInput
 * @property {string} reason
 */

/**
 * @typedef PracticeRequestListFilters
 * @property {string=} status
 * @property {string=} employeeId
 */

/**
 * Версионируемый источник учебного материала.
 * @typedef LearningSourceRef
 * @property {string} system
 * @property {string} sourceId
 * @property {string} contentVersion
 * @property {string} extractedAt
 * @property {"text" | "ocr" | "mixed"} extractionMethod
 */

/**
 * @typedef LearningCourseSummary
 * @property {string} id
 * @property {string} slug
 * @property {string} title
 * @property {string} category
 * @property {string} summary
 * @property {string[]} tags
 * @property {LearningSourceRef} source
 */

/**
 * Прогресс не является допуском или кадровым решением.
 * @typedef EmployeeLearningProgress
 * @property {string} employeeId
 * @property {string} courseId
 * @property {LearningProgressStatus} status
 * @property {string=} viewedAt
 * @property {string=} completedAt
 * @property {number=} testScore
 * @property {string=} approvedBy
 * @property {string=} approvedAt
 * @property {string} sourceVersion
 */

/**
 * @typedef EmployeeLearningLesson
 * @property {string} id
 * @property {string} title
 * @property {string} materialType
 * @property {boolean} required
 * @property {"not_started" | "viewed" | "completed"} status
 * @property {string=} viewedAt
 * @property {string=} completedAt
 * @property {string} sourceMaterialKey
 */

/**
 * @typedef EmployeeLearningTest
 * @property {string} id
 * @property {string} title
 * @property {string} questionType
 * @property {LearningTestStatus} status
 * @property {number=} scorePercent
 * @property {number} attemptCount
 * @property {string=} submittedAt
 * @property {string=} reviewedAt
 * @property {string=} reviewedBy
 * @property {boolean} requiresSubjectMatterReview
 */

/**
 * @typedef EmployeeLearningCourse
 * @property {string} courseId
 * @property {string} slug
 * @property {string} title
 * @property {string} category
 * @property {LearningCourseProgressStatus} status
 * @property {number} progressPercent
 * @property {number} completedLessons
 * @property {number} totalLessons
 * @property {EmployeeLearningLesson[]} lessons
 * @property {EmployeeLearningTest[]} tests
 * @property {string} sourceVersion
 */

/**
 * @typedef QualificationRequirement
 * @property {number} coefficient
 * @property {string} title
 * @property {string[]} requiredEvidence
 * @property {boolean} attestationRequired
 * @property {"human_only"} decisionMode
 */

/**
 * Отметка качества 1–5 не совпадает с баллом практики 0–10.
 * @typedef QualityInspectionMark
 * @property {1 | 2 | 3 | 4 | 5} mark
 * @property {string} title
 * @property {string[]} defectCodes
 * @property {string} reviewerId
 * @property {string} createdAt
 */

export {};
