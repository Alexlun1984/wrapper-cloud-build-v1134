import test from "node:test";
import assert from "node:assert/strict";
import { MockDevelopmentRepository } from "../lib/api/mockRepository.js";

test("student registration requires policy and HR approval assigns curator", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  await assert.rejects(
    repository.registerStudent({ fullName: "Новый Студент", email: "new@example.com", password: "password", inviteCode: "dev-invite-local" }),
  );
  await assert.rejects(
    repository.registerStudent({ fullName: "Новый Студент", email: "new@example.com", password: "Student8", inviteCode: "wrong" }),
  );
  const created = await repository.registerStudent({
    fullName: "Новый Студент", email: "new@example.com", phone: "+375 29 000-00-00", password: "Student8", inviteCode: "dev-invite-local",
  });
  const queue = await repository.getRegistrations("pending");
  assert.equal(queue.data.total, 1);
  await repository.approveRegistration(created.data.entityId, { curatorId: "CURATOR-01", curatorName: "Ольга Петрова" });
  const students = await repository.getStudents({ query: "new@example.com" });
  assert.equal(students.data.items[0].curatorId, "CURATOR-01");
  assert.equal(students.data.items[0].status, "in_progress");
  const account = await repository.loginRegisteredStudent("NEW@example.com", "Student8");
  assert.equal(account.id, students.data.items[0].id);
  assert.equal(account.testMode, true);
});

const master2 = { id: "MASTER-02", role: "master", displayName: "Мастер-02" };
const master3 = { id: "MASTER-03", role: "master", displayName: "Мастер-03" };
const mentor = { id: "MENTOR-01", role: "mentor", displayName: "Наставник-01" };
const hr = { id: "HR-01", role: "hr", displayName: "HR-01" };

function reviewInput(task, overrides = {}) {
  return {
    decision: "accepted",
    criteria: task.criteria.map((item) => ({ id: item.id, passed: true })),
    score: 9,
    comment: "",
    expectedVersion: task.version,
    ...overrides,
  };
}

test("HR назначает сотрудника наставником вместе с доплатой и рабочими полномочиями", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const beforeMentor = (await repository.getEmployee("EMP-040")).data;
  await repository.setMentorStatus("EMP-040", {
    isMentor: true,
    menteeIds: ["EMP-013"],
    reason: "Обновление закрепления наставника",
    expectedVersion: beforeMentor.version,
  }, hr);

  const mentorEmployee = (await repository.getEmployee("EMP-040")).data;
  const mentee = (await repository.getEmployee("EMP-013")).data;
  assert.equal(mentorEmployee.isMentor, true);
  assert.equal(mentorEmployee.mentorSupplementByn, 720);
  assert.deepEqual(mentorEmployee.menteeIds, ["EMP-013"]);
  assert.equal(mentee.assignedMaster.id, mentorEmployee.id);
  assert.equal(mentee.assignedMaster.role, "employee");

  const actor = {
    id: mentorEmployee.id,
    role: "employee",
    displayName: mentorEmployee.displayName,
    isMentor: true,
    menteeIds: mentorEmployee.menteeIds,
  };
  const attestation = await repository.recordAttestation(mentee.id, {
    status: "passed",
    score: 90,
    comment: "Аттестация пройдена",
    expectedVersion: mentee.coefficient.attestation.version,
  }, actor);
  assert.equal(attestation.data.attestationStatus, "passed");

  const assignment = await repository.assignPracticalTask(mentee.id, {
    title: "Проверка наставником",
    kitCode: "MENTOR-TEST",
    dueAt: "2099-12-31T18:00:00Z",
    criteriaVersion: "v1",
    criteria: [{ id: "quality", label: "Качество", required: true }],
    expectedVersion: mentee.version,
  }, actor);
  const task = (await repository.getPracticalTask(assignment.data.entityId)).data;
  assert.equal(task.assignedReviewer.id, mentorEmployee.id);
  assert.equal(task.assignedReviewer.role, "employee");
});

test("практику оценивает только назначенный проверяющий", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const task = (await repository.getPracticalTask("PT-2026-019")).data;

  await assert.rejects(repository.submitPracticeReview(task.id, reviewInput(task), mentor), (error) => error.code === "forbidden");
  await assert.rejects(repository.submitPracticeReview(task.id, reviewInput(task), master3), (error) => error.code === "forbidden");
  await assert.rejects(repository.submitPracticeReview(task.id, reviewInput(task, { score: 11 }), master2), (error) => error.code === "validation_error");

  repository.state.practicalTasks.find((item) => item.id === task.id).assignedReviewer = mentor;
  const reassigned = (await repository.getPracticalTask(task.id)).data;
  const accepted = (await repository.submitPracticeReview(task.id, reviewInput(reassigned), mentor)).data;
  assert.equal(accepted.effectiveDecision, "accepted");
});

test("журнал практики фильтруется отдельно по сотруднику и проверяющему", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const employeeJournal = (await repository.getPracticalTasks({ employeeId: "EMP-TEST-002" })).data;
  assert.equal(employeeJournal.total, 2);
  assert.equal(employeeJournal.items[0].employee.id, "EMP-TEST-002");
  assert.equal(employeeJournal.summary.open, 1);
  assert.equal(employeeJournal.summary.closed, 1);

  const masterQueue = (await repository.getPracticalTasks({
    reviewerId: "MASTER-02", status: "awaiting_review",
  })).data;
  assert.equal(masterQueue.total, 1);
  assert.equal(masterQueue.items[0].id, "PT-2026-019");
  assert.equal(masterQueue.summary.total, 2);
});

test("журнал действий доступен HR и сохраняет контекст события", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const response = await repository.getAuditEvents({ action: "review_created" }, hr);
  assert.equal(response.data.total, 1);
  assert.equal(response.data.items[0].entityId, "PT-2026-001");
  assert.equal(response.data.items[0].metadata.score, 9);
  await assert.rejects(repository.getAuditEvents({}, master2), (error) => error.code === "forbidden");
});

test("решения с замечаниями требуют непустой комментарий и не создают новую попытку", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const task = (await repository.getPracticalTask("PT-2026-019")).data;
  const failedCriteria = task.criteria.map((item) => ({ id: item.id, passed: item.id !== "folds" }));

  await assert.rejects(
    repository.submitPracticeReview(task.id, reviewInput(task, {
      criteria: failedCriteria,
      score: 7,
    }), master2),
    (error) => error.code === "validation_error",
  );
  await assert.rejects(
    repository.submitPracticeReview(task.id, reviewInput(task, {
      decision: "accepted_with_comments",
      criteria: failedCriteria,
      score: 7,
      comment: " ",
    }), master2),
    (error) => error.code === "validation_error",
  );

  const reviewed = (await repository.submitPracticeReview(task.id, reviewInput(task, {
    decision: "accepted_with_comments",
    criteria: failedCriteria,
    score: 7,
    comment: "Обнаружен залом на правой кромке.",
  }), master2)).data;

  assert.equal(reviewed.effectiveScore, 7);
  assert.equal(reviewed.nextAttempt, undefined);
  assert.equal((await repository.getPracticalTask(task.id)).data.status, "closed");
  await assert.rejects(repository.submitPracticeReview(task.id, reviewInput(task, { expectedVersion: 2 }), master2), (error) => error.code === "version_conflict");
});

test("оценка практики не меняет риск и счётчик неудачных проверок", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const task = (await repository.getPracticalTask("PT-2026-019")).data;
  const before = (await repository.getEmployee(task.employee.id)).data;
  await repository.submitPracticeReview(task.id, reviewInput(task, {
    decision: "not_accepted",
    criteria: task.criteria.map((item) => ({ id: item.id, passed: false })),
    score: 3,
    comment: "Результат пока не соответствует критериям.",
  }), master2);
  const after = (await repository.getEmployee(task.employee.id)).data;
  assert.deepEqual(after.risk, before.risk);
  assert.equal(after.practice.failedChecks, before.practice.failedChecks);
  assert.equal(after.practice.decision, "not_accepted");
  const synced = after.reviewHistory.at(-1);
  assert.equal(synced.taskId, task.id);
  assert.equal(synced.decision, "not_accepted");
  assert.equal(synced.score, 3);
  assert.equal(synced.reviewerId, master2.id);
  assert.match(synced.comment, /не соответствует/);
});

test("финальную оценку нельзя изменить или отменить", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const task = (await repository.getPracticalTask("PT-2026-019")).data;
  const accepted = (await repository.submitPracticeReview(task.id, reviewInput(task, { score: 10 }), master2)).data;

  await assert.rejects(
    repository.submitPracticeReview(task.id, reviewInput(task, { score: 8, expectedVersion: accepted.version }), master2),
    (error) => error.code === "version_conflict",
  );
  await assert.rejects(
    repository.cancelPracticeConfirmation(task.id, { reason: "Ошибка", expectedVersion: accepted.version }, master2),
    (error) => error.code === "forbidden",
  );
  const reloaded = (await repository.getPracticalTask(task.id)).data;
  assert.equal(reloaded.status, "closed");
  assert.equal(reloaded.currentReview.score, 10);
  assert.equal(reloaded.auditTrail.at(-1).type, "review_created");
});

test("аттестацию фиксирует мастер, коэффициент изменяет HR", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const employee = (await repository.getEmployee("EMP-TEST-002")).data;
  const attestation = { status: "passed", score: 87, comment: "Аттестация успешно пройдена.", expectedVersion: employee.coefficient.attestation.version };

  await assert.rejects(repository.recordAttestation(employee.id, attestation, hr), (error) => error.code === "forbidden");
  await repository.recordAttestation(employee.id, attestation, master2);
  await assert.rejects(repository.changeCoefficient(employee.id, { value: 1.05, reason: "Аттестация пройдена", expectedVersion: 1 }, master2), (error) => error.code === "forbidden");
  await repository.changeCoefficient(employee.id, { value: 1.05, reason: "Коэффициент изменён после аттестации", expectedVersion: 1 }, hr);

  const updated = (await repository.getEmployee(employee.id)).data;
  assert.equal(updated.coefficient.current, 1.05);
  assert.equal(updated.coefficient.eligibleAfterAttestation, false);
  assert.equal(updated.coefficient.history.at(-1).changedBy, hr.id);
});

test("HR создаёт сотрудника, назначает этап и получает автоматический риск", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const created = (await repository.createEmployee({
    id: "EMP-2026-011", displayName: "Сотрудник-11", branchId: "MSQ-01",
    employmentStatus: "стажёр", jobTitle: "оклейщик", initialCoefficient: 0,
  }, hr)).data;
  assert.equal(created.version, 1);

  const assigned = (await repository.assignDevelopmentPlan(created.entityId, {
    planId: "BASE", planTitle: "Базовая программа", stageTitle: "Онбординг",
    plannedEndDate: "2020-01-01", position: 1, total: 5, expectedVersion: created.version,
  }, hr)).data;
  const employee = (await repository.getEmployee(created.entityId)).data;
  assert.equal(assigned.stageStatus, "overdue");
  assert.equal(employee.risk.status, "at_risk");
  assert.equal(employee.risk.source, "stage_overdue");
  await assert.rejects(repository.assignDevelopmentPlan(created.entityId, {
    planId: "BASE", planTitle: "Базовая программа", stageTitle: "Онбординг",
    plannedEndDate: "2030-01-01", position: 1, total: 5, expectedVersion: 1,
  }, hr), (error) => error.code === "version_conflict");
});

test("HR редактирует анкету, переносит открытые задания и создаёт аудит", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const before = (await repository.getEmployee("EMP-TEST-002")).data;
  const openTask = repository.state.practicalTasks.find((item) => item.employee.id === before.id && item.status !== "closed");
  const closedTask = repository.state.practicalTasks.find((item) => item.employee.id === before.id && item.status === "closed");
  openTask.assignedReviewer = { id: "MASTER-01", role: "master", displayName: "Мастер-01" };
  const closedReviewer = closedTask.assignedReviewer.id;
  const result = (await repository.updateEmployeeProfile(before.id, {
    lastName: "Петров", firstName: "Пётр", patronymic: "Иванович",
    branchId: "MSQ-02", teamId: "TEAM-MSQ-02", employmentStatus: "suspended", jobTitle: "senior_wrapper",
    reason: "Согласованный перевод сотрудника", expectedVersion: before.version,
  }, hr)).data;

  const employee = (await repository.getEmployee(before.id)).data;
  assert.equal(result.accessBlocked, true);
  assert.equal(employee.displayName, "Петров Пётр Иванович");
  assert.equal(employee.teamId, "TEAM-MSQ-02");
  assert.equal(openTask.assignedReviewer.id, "MASTER-02");
  assert.equal(closedTask.assignedReviewer.id, closedReviewer);
  await assert.rejects(repository.getMyDevelopment(before.id), (error) => error.code === "access_blocked");
  const audit = await repository.getAuditEvents({ action: "employee_profile_updated" }, hr);
  assert.equal(audit.data.total, 1);
  assert.equal(audit.data.items[0].metadata.reassignedOpenTaskCount, 1);
  assert.ok(audit.data.items[0].metadata.piiExpiresAt);
});

test("HR удаляет сотрудника (soft-delete) и скрывает из активного списка", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const before = (await repository.getEmployees()).data.total;
  const employee = (await repository.getEmployee("EMP-TEST-001")).data;
  const deleted = (await repository.deleteEmployee(employee.id, {
    reason: "Дубликат карточки после миграции",
    expectedVersion: employee.version,
  }, hr)).data;
  assert.equal(deleted.archived, true);
  assert.equal((await repository.getEmployees()).data.total, before - 1);
  assert.equal((await repository.getEmployees({ includeArchived: true })).data.total, before);
  const archived = (await repository.getEmployee(employee.id)).data;
  assert.equal(archived.archived, true);
  await assert.rejects(repository.updateEmployeeProfile(employee.id, {
    lastName: "Иванов", firstName: "Иван", patronymic: "",
    branchId: "MSQ-01", teamId: "TEAM-MSQ-01", employmentStatus: "active", jobTitle: "wrapper",
    reason: "Попытка изменить удалённую карточку", expectedVersion: deleted.version,
  }, hr), (error) => error.code === "employee_archived");
  await assert.rejects(repository.deleteEmployee(employee.id, {
    reason: "Повторное удаление карточки", expectedVersion: deleted.version,
  }, hr), (error) => error.code === "version_conflict");
  const audit = await repository.getAuditEvents({ action: "employee_archived" }, hr);
  assert.equal(audit.data.total, 1);
});

test("HR выполняет CRUD этапов, а используемый этап защищён от архивирования", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const initial = await repository.getStages();
  assert.equal(initial.data.total, 5);
  const created = (await repository.createStage({
    id: "STAGE-PRO", code: "PRO", title: "Профессиональный уровень",
    description: "Сложные элементы.", position: 6, durationDays: 30,
    reason: "Согласованное добавление этапа",
  }, hr)).data;
  const updated = (await repository.updateStage(created.entityId, {
    title: "Профессиональный уровень оклейщика", description: "Сложные элементы и самостоятельная работа.",
    position: 6, durationDays: 45, status: "active",
    reason: "Уточнение содержания этапа", expectedVersion: created.version,
  }, hr)).data;
  const archived = (await repository.archiveStage(created.entityId, {
    reason: "Этап заменён новой программой", expectedVersion: updated.version,
  }, hr)).data;
  assert.equal(archived.archived, true);
  assert.equal((await repository.getStages()).data.total, 5);
  assert.equal((await repository.getStages({ includeArchived: true })).data.total, 6);
  await assert.rejects(repository.archiveStage("STAGE-ONBOARDING", {
    reason: "Попытка удалить используемый этап", expectedVersion: 1,
  }, hr), (error) => error.code === "stage_in_use");
  const audit = await repository.getAuditEvents({ entityType: "development_stage" }, hr);
  assert.equal(audit.data.total, 3);
});

test("HR выполняет CRUD команд и закрепляет сотрудника за мастером через teamId", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const created = (await repository.createTeam({
    id: "TEAM-ALPHA", title: "Команда Альфа", branchId: "MSQ-01", masterId: "MASTER-03",
    reason: "Создание новой команды филиала",
  }, hr)).data;
  const updated = (await repository.updateTeam(created.entityId, {
    title: "Команда Альфа+", branchId: "MSQ-01", masterId: "MASTER-01", status: "active",
    reason: "Смена мастера команды", expectedVersion: created.version,
  }, hr)).data;
  const archived = (await repository.archiveTeam(created.entityId, {
    reason: "Команда расформирована после пилота", expectedVersion: updated.version,
  }, hr)).data;
  assert.equal(archived.archived, true);
  await assert.rejects(repository.archiveTeam("TEAM-MSQ-01", {
    reason: "Попытка архивировать занятую команду", expectedVersion: 1,
  }, hr), (error) => error.code === "team_in_use");

  const before = (await repository.getEmployee("EMP-TEST-001")).data;
  const assigned = (await repository.updateEmployeeProfile(before.id, {
    lastName: before.lastName ?? "Сотрудник", firstName: before.firstName ?? "001", patronymic: before.patronymic ?? "",
    branchId: "MSQ-02", teamId: "TEAM-MSQ-02", employmentStatus: before.employmentStatus ?? "active",
    jobTitle: before.jobTitle ?? "wrapper", reason: "Закрепление за мастером второй команды",
    expectedVersion: before.version,
  }, hr)).data;
  assert.equal(assigned.teamId, "TEAM-MSQ-02");
  assert.equal(assigned.masterId, "MASTER-02");
  const after = (await repository.getEmployee(before.id)).data;
  assert.equal(after.assignedMaster.id, "MASTER-02");

  const teamBefore = (await repository.getTeams()).data.items.find((item) => item.id === "TEAM-MSQ-02");
  await repository.updateTeam("TEAM-MSQ-02", {
    title: teamBefore.title, branchId: teamBefore.branchId, masterId: "MASTER-03", status: "active",
    reason: "Смена мастера команды с синхронизацией состава", expectedVersion: teamBefore.version,
  }, hr);
  const afterMasterChange = (await repository.getEmployee(before.id)).data;
  assert.equal(afterMasterChange.teamId, "TEAM-MSQ-02");
  assert.equal(afterMasterChange.assignedMaster.id, "MASTER-03");

  await repository.createTeam({
    id: "TEAM-MSQ-02B", title: "Вторая команда филиала 2", branchId: "MSQ-02", masterId: "MASTER-02",
    reason: "Создание команды для перевода состава",
  }, hr);
  const moved = (await repository.updateEmployeeProfile(before.id, {
    lastName: afterMasterChange.lastName, firstName: afterMasterChange.firstName, patronymic: afterMasterChange.patronymic ?? "",
    branchId: "MSQ-02", teamId: "TEAM-MSQ-02B", employmentStatus: afterMasterChange.employmentStatus,
    jobTitle: afterMasterChange.jobTitle, reason: "Перевод в другую команду филиала",
    expectedVersion: afterMasterChange.version,
  }, hr)).data;
  assert.equal(moved.teamId, "TEAM-MSQ-02B");
  assert.equal(moved.masterId, "MASTER-02");
});

test("мастер назначает практику, сотрудник отправляет неизменяемую попытку", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const assignment = (await repository.assignPracticalTask("EMP-TEST-001", {
    title: "Оклейка элемента",
    kitCode: "K2.1",
    dueAt: "2099-12-31T18:00:00Z",
    criteriaVersion: "v1",
    criteria: [{ id: "quality", label: "Качество", required: true }],
    expectedVersion: 1,
  }, master2)).data;
  const photo = new Blob(["synthetic-image"], { type: "image/png" });
  Object.defineProperties(photo, {
    name: { value: "result.png" },
    lastModified: { value: 1 },
  });
  const submission = (await repository.submitPracticeAttempt(assignment.entityId, {
    comment: "Работа выполнена, результат приложен.",
    photos: [photo],
    expectedVersion: assignment.version,
  })).data;
  const task = (await repository.getPracticalTask(assignment.entityId)).data;

  assert.equal(submission.version, 2);
  assert.equal(task.status, "awaiting_review");
  assert.equal(task.evidence.length, 1);
  await assert.rejects(repository.submitPracticeAttempt(task.id, {
    comment: "Повторная отправка",
    photos: [photo],
    expectedVersion: task.version,
  }), (error) => error.code === "version_conflict");
});

test("HR performs skill CRUD while seeded kits protect linked skills", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  assert.equal((await repository.getSkills()).data.total, 10);

  const kits = (await repository.getSkillKits()).data;
  assert.equal(kits.total, 5);
  assert.equal(kits.items.find((item) => item.code === "K2.1").confirmationStatus, "requires_catalog_owner_review");

  const created = (await repository.createSkill({
    id: "SKILL-TEST-CUSTOM",
    code: "TEST_CUSTOM",
    title: "Тестовый навык",
    description: "Синтетический навык для проверки CRUD.",
    category: "quality",
    level: "basic",
    criteria: ["Результат соответствует тестовому критерию"],
    evidenceTypes: ["photo", "practical_review"],
    validityDays: 365,
    position: 99,
    reason: "Создание навыка для проверки каталога",
  }, hr)).data;
  assert.equal(created.version, 1);

  const updated = (await repository.updateSkill(created.entityId, {
    title: "Тестовый навык качества",
    description: "Обновлённый синтетический навык для проверки CRUD.",
    category: "quality",
    level: "intermediate",
    criteria: ["Результат соответствует тестовому критерию", "Дефекты отсутствуют"],
    evidenceTypes: ["photo", "video", "practical_review"],
    validityDays: 180,
    position: 99,
    status: "active",
    reason: "Уточнение критериев тестового навыка",
    expectedVersion: created.version,
  }, hr)).data;
  assert.equal(updated.version, 2);

  const archived = (await repository.archiveSkill(created.entityId, {
    reason: "Тестовый навык больше не используется",
    expectedVersion: updated.version,
  }, hr)).data;
  assert.equal(archived.archived, true);
  assert.equal((await repository.getSkills()).data.total, 10);
  assert.equal((await repository.getSkills({ includeArchived: true })).data.total, 11);

  await assert.rejects(repository.archiveSkill("SKILL-SURFACE-PREP", {
    reason: "Проверка защиты связанного навыка",
    expectedVersion: 1,
  }, hr), (error) => error.code === "skill_in_use");
  await assert.rejects(repository.createSkill({
    id: "SKILL-FORBIDDEN",
    code: "FORBIDDEN",
    title: "Недоступный навык",
    description: "",
    category: "quality",
    level: "basic",
    criteria: ["Критерий"],
    evidenceTypes: ["photo"],
    validityDays: 0,
    position: 100,
    reason: "Проверка ролевого ограничения каталога",
  }, master2), (error) => error.code === "forbidden");

  const audit = await repository.getAuditEvents({ entityType: "skill" }, hr);
  assert.equal(audit.data.total, 3);
});

test("HR creates, edits and archives a learning material with audit", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const input = {
    id: "COURSE-ORG-MAT-99", slug: "work-organization-99", courseId: "COURSE-ORG",
    courseSlug: "work-organization", courseTitle: "Организация работы", category: "Рабочие процессы",
    title: "Тестовый материал", summary: "Описание", materialType: "checklist", required: true,
    position: 99, estimatedMinutes: 10, tags: ["процесс"], content: ["Первый пункт"],
    sourceMaterialKey: "02-work-organization:099", sourceVersion: "test-v1", reviewStatus: "draft",
    reason: "Добавление тестового материала",
  };
  const created = (await repository.createLearningMaterial(input, hr)).data;
  assert.equal(created.version, 1);
  const updated = (await repository.updateLearningMaterial(created.entityId, {
    ...input, id: undefined, title: "Проверенный материал", reviewStatus: "reviewed",
    reason: "Материал проверен владельцем", expectedVersion: 1,
  }, hr)).data;
  assert.equal(updated.version, 2);
  const archived = (await repository.archiveLearningMaterial(created.entityId, {
    reason: "Материал заменён новой редакцией", expectedVersion: 2,
  }, hr)).data;
  assert.equal(archived.archived, true);
  assert.equal((await repository.getLearningMaterials()).data.total, 247);
  assert.equal((await repository.getLearningMaterials({ includeArchived: true })).data.total, 248);
  assert.equal((await repository.getAuditEvents({ entityType: "learning_material" }, hr)).data.total, 3);
});

test("HR orders lessons and employee completes an assigned lesson", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const lessons = (await repository.getLearningLessons()).data.items;
  const lesson = lessons[0];
  const updated = await repository.updateLearningLesson(lesson.id, {
    title: lesson.title, position: 2, materialId: lesson.materialId, required: true,
    reason: "Меняем порядок учебной программы", expectedVersion: lesson.version,
  });
  assert.equal(updated.data.version, 2);

  const before = (await repository.getMyLearningProgress("EMP-TEST-002")).data;
  const target = before.courses.flatMap((course) => course.lessons).find((item) => item.status !== "completed");
  const completed = await repository.completeLearningLesson("EMP-TEST-002", {
    lessonId: target.id, expectedVersion: before.version,
  });
  assert.equal(completed.data.progress.version, before.version + 1);
  assert.equal(completed.data.progress.courses.flatMap((course) => course.lessons).find((item) => item.id === target.id).status, "completed");
});

test("employee passes a published LMS test after required lessons", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  let progress = (await repository.getMyLearningProgress("EMP-TEST-001")).data;
  const course = progress.courses.find((item) => item.courseId === "COURSE-ORG");
  for (const lesson of course.lessons) {
    const response = await repository.completeLearningLesson("EMP-TEST-001", {
      lessonId: lesson.id,
      expectedVersion: progress.version,
    });
    progress = response.data.progress;
  }
  const testItem = (await repository.getLearningTests("COURSE-ORG", "employee")).data.items[0];
  assert.equal("correctOptionId" in testItem.questions[0], false);
  const result = (await repository.submitLearningTestAttempt("EMP-TEST-001", {
    testId: testItem.id,
    testVersion: testItem.version,
    answers: [
      { questionId: "UQ-001-Q1", optionId: "UQ-001-Q1-A" },
      { questionId: "UQ-001-Q2", optionId: "UQ-001-Q2-B" },
    ],
  })).data;
  assert.equal(result.attempt.status, "passed");
  assert.equal(result.progress.courses[0].tests[0].status, "passed");
});

test("mock repository exposes safe AI mentor diagnostics", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const response = await repository.getAIMentorAdminStatus();
  assert.equal(response.data.runtime.ready, true);
  assert.equal(response.data.index.provider, "mock:keyword");
  assert.equal(response.data.transcription.total, 214);
  assert.ok(response.data.transcription.completed > 0);
  assert.deepEqual(response.data.transcription.failures, []);
});
