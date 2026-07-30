import test from "node:test";
import assert from "node:assert/strict";
import { HttpDevelopmentRepository } from "../lib/api/httpRepository.js";

function jsonResponse(body, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

test("HTTP repository формирует фильтры списка", async () => {
  let requestedUrl = "";
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1/",
    fetchImpl: async (url) => {
      requestedUrl = String(url);
      return jsonResponse({ data: { items: [], total: 0, summary: {} }, meta: { source: "fixture" } });
    },
  });

  const response = await repository.getEmployees({ query: " Сотрудник-02 ", scope: "risk" });
  assert.equal(requestedUrl, "http://api.test/api/v1/employees?query=%D0%A1%D0%BE%D1%82%D1%80%D1%83%D0%B4%D0%BD%D0%B8%D0%BA-02&scope=risk");
  assert.equal(response.meta.source, "fixture");
});

test("HTTP repository формирует фильтры журнала практики", async () => {
  let requestedUrl = "";
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    apiToken: "test-master-token",
    employeeApiToken: "test-employee-token",
    fetchImpl: async (url) => {
      requestedUrl = String(url);
      return jsonResponse({ data: { items: [], total: 0, summary: {} }, meta: {} });
    },
  });
  await repository.getPracticalTasks({
    query: " капот ", status: "awaiting_review", employeeId: "EMP/1", reviewerId: "MASTER-1",
  });
  assert.equal(
    requestedUrl,
    "http://api.test/api/v1/practical-tasks?query=%D0%BA%D0%B0%D0%BF%D0%BE%D1%82&status=awaiting_review&employeeId=EMP%2F1&reviewerId=MASTER-1",
  );
});

test("HTTP repository выбирает токен роли для журнала практики", async () => {
  const authorizations = [];
  const repository = new HttpDevelopmentRepository({
    apiToken: "master-token",
    hrApiToken: "hr-token",
    employeeApiToken: "employee-token",
    fetchImpl: async (_url, options) => {
      authorizations.push(options.headers.Authorization);
      return jsonResponse({ data: { items: [], total: 0, summary: {} }, meta: {} });
    },
  });
  await repository.getPracticalTasks({ employeeId: "EMP-1" });
  await repository.getPracticalTasks({ reviewerId: "MASTER-1" });
  await repository.getPracticalTasks();
  assert.deepEqual(authorizations, ["Bearer employee-token", "Bearer master-token", "Bearer hr-token"]);
});

test("HTTP repository читает аудит с HR-токеном", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    hrApiToken: "test-hr-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: { items: [], total: 0 }, meta: {} });
    },
  });
  await repository.getAuditEvents({ actorId: "MASTER-1", action: "review_created", limit: 50 });
  assert.equal(requests[0].url, "http://api.test/api/v1/audit-events?action=review_created&actorId=MASTER-1&limit=50");
  assert.equal(requests[0].options.headers.Authorization, "Bearer test-hr-token");
});

test("HTTP repository читает учебный прогресс сотрудника с HR-токеном", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    hrApiToken: "test-hr-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: { employeeId: "EMP/1", courses: [], summary: {} }, meta: {} });
    },
  });
  await repository.getEmployeeLearningProgress("EMP/1");
  assert.equal(requests[0].url, "http://api.test/api/v1/employees/EMP%2F1/learning-progress");
  assert.equal(requests[0].options.headers.Authorization, "Bearer test-hr-token");
});

test("HTTP repository использует read-only detail endpoints", async () => {
  const requested = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    fetchImpl: async (url) => {
      requested.push(String(url));
      return jsonResponse({ data: {}, meta: {} });
    },
  });

  await repository.getEmployee("EMP/1");
  await repository.getMyDevelopment("EMP-2");
  await repository.getAssessmentHistory("EMP-2");
  await repository.getPracticalTask("PT-1");
  assert.deepEqual(requested, [
    "http://api.test/api/v1/employees/EMP%2F1",
    "http://api.test/api/v1/employees/EMP-2/current-stage",
    "http://api.test/api/v1/employees/EMP-2/assessment-history",
    "http://api.test/api/v1/practical-tasks/PT-1",
  ]);
});

test("HTTP repository преобразует API-ошибки", async () => {
  const repository = new HttpDevelopmentRepository({
    fetchImpl: async () => jsonResponse({ error: { code: "not_found", message: "Нет сотрудника" }, meta: {} }, 404),
  });

  await assert.rejects(repository.getEmployee("EMP-404"), (error) => error.code === "not_found" && error.status === 404);
});

test("HTTP repository отправляет финальную оценку практики с dev Bearer-токеном", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    apiToken: "test-master-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: { operationId: "op-1", status: "completed", version: 2 }, meta: {} }, 201);
    },
  });
  const actor = { id: "MASTER-02", role: "master", displayName: "Мастер-02" };
  const review = {
    decision: "accepted_with_comments",
    criteria: [{ id: "safe", passed: true }],
    score: 8,
    comment: "Принято, но нужно аккуратнее обработать кромку.",
    expectedVersion: 1,
  };

  await repository.submitPracticeReview("PT/1", review, actor);

  assert.equal(repository.isReadOnly, false);
  assert.deepEqual(requests.map((item) => item.url), [
    "http://api.test/api/v1/practical-tasks/PT%2F1/reviews",
  ]);
  assert.equal(requests[0].options.method, "POST");
  assert.equal(requests[0].options.headers.Authorization, "Bearer test-master-token");
  assert.equal(requests[0].options.headers["X-Actor-ID"], undefined);
  assert.equal(requests[0].options.headers["X-Actor-Role"], undefined);
  assert.deepEqual(JSON.parse(requests[0].options.body), review);
});

test("HTTP repository использует токены мастера и HR для аттестации и коэффициента", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    apiToken: "test-master-token",
    hrApiToken: "test-hr-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: { operationId: "op", status: "completed", version: 2 }, meta: {} }, 201);
    },
  });

  const attestation = { status: "passed", score: 88, comment: "Аттестация пройдена", expectedVersion: 1 };
  const coefficient = { value: 1.05, reason: "Аттестация успешно пройдена", expectedVersion: 1 };
  await repository.recordAttestation("EMP/1", attestation, { id: "MASTER-1", role: "master" });
  await repository.changeCoefficient("EMP/1", coefficient, { id: "HR-1", role: "hr" });

  assert.deepEqual(requests.map((item) => item.url), [
    "http://api.test/api/v1/employees/EMP%2F1/attestations",
    "http://api.test/api/v1/employees/EMP%2F1/coefficient-changes",
  ]);
  assert.equal(requests[0].options.headers.Authorization, "Bearer test-master-token");
  assert.equal(requests[1].options.headers.Authorization, "Bearer test-hr-token");
  assert.deepEqual(JSON.parse(requests[0].options.body), attestation);
  assert.deepEqual(JSON.parse(requests[1].options.body), coefficient);
});

test("HTTP repository создаёт сотрудника и назначает этап с HR-токеном", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    apiToken: "test-master-token",
    hrApiToken: "test-hr-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: { operationId: "op", status: "completed", entityId: "EMP-11", version: requests.length }, meta: {} }, 201);
    },
  });
  const employee = {
    id: "EMP-11", displayName: "Сотрудник-11", branchId: "MSQ-01",
    employmentStatus: "стажёр", jobTitle: "оклейщик", initialCoefficient: 0,
  };
  const plan = {
    planId: "BASE", planTitle: "Базовая программа", stageTitle: "Онбординг",
    plannedEndDate: "2026-08-23", position: 1, total: 5, expectedVersion: 1,
  };
  await repository.createEmployee(employee);
  await repository.assignDevelopmentPlan(employee.id, plan);

  assert.deepEqual(requests.map((item) => item.url), [
    "http://api.test/api/v1/employees",
    "http://api.test/api/v1/employees/EMP-11/development-plan-assignments",
  ]);
  assert.equal(requests[0].options.headers.Authorization, "Bearer test-hr-token");
  assert.equal(requests[1].options.headers.Authorization, "Bearer test-hr-token");
  assert.deepEqual(JSON.parse(requests[0].options.body), employee);
  assert.deepEqual(JSON.parse(requests[1].options.body), plan);
});

test("HTTP repository обновляет анкету сотрудника PATCH-запросом с HR-токеном", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    hrApiToken: "test-hr-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: { operationId: "op-profile", status: "completed", entityId: "EMP-1", version: 2 }, meta: {} });
    },
  });
  const input = {
    lastName: "Петров", firstName: "Пётр", patronymic: "Иванович",
    branchId: "MSQ-02", teamId: "TEAM-MSQ-02", employmentStatus: "active", jobTitle: "wrapper",
    reason: "Согласованный перевод", expectedVersion: 1,
  };
  await repository.updateEmployeeProfile("EMP/1", input);
  assert.equal(requests[0].url, "http://api.test/api/v1/employees/EMP%2F1");
  assert.equal(requests[0].options.method, "PATCH");
  assert.equal(requests[0].options.headers.Authorization, "Bearer test-hr-token");
  assert.deepEqual(JSON.parse(requests[0].options.body), input);
});

test("HTTP repository удаляет сотрудника DELETE-запросом с HR-токеном", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    hrApiToken: "test-hr-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: { operationId: "op-delete", status: "completed", entityId: "EMP-1", version: 3, archived: true }, meta: {} });
    },
  });
  const input = { reason: "Дубликат карточки после миграции", expectedVersion: 2 };
  await repository.deleteEmployee("EMP/1", input);
  await repository.getEmployees({ includeArchived: true });
  assert.equal(requests[0].url, "http://api.test/api/v1/employees/EMP%2F1");
  assert.equal(requests[0].options.method, "DELETE");
  assert.equal(requests[0].options.headers.Authorization, "Bearer test-hr-token");
  assert.deepEqual(JSON.parse(requests[0].options.body), input);
  assert.equal(requests[1].url, "http://api.test/api/v1/employees?includeArchived=true");
});

test("HTTP repository поддерживает CRUD справочника этапов", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    hrApiToken: "test-hr-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: { operationId: "op-stage", status: "completed", entityId: "STAGE-X", version: 1 }, meta: {} });
    },
  });
  const create = { id: "STAGE-X", code: "X", title: "Этап X", description: "", position: 6, durationDays: 30, reason: "Согласованное добавление" };
  const update = { title: "Этап X+", description: "", position: 6, durationDays: 45, status: "active", reason: "Согласованное изменение", expectedVersion: 1 };
  const archive = { reason: "Согласованное архивирование", expectedVersion: 2 };
  await repository.getStages({ includeArchived: true });
  await repository.getStage("STAGE/X");
  await repository.createStage(create);
  await repository.updateStage("STAGE/X", update);
  await repository.archiveStage("STAGE/X", archive);
  assert.deepEqual(requests.map((item) => item.url), [
    "http://api.test/api/v1/stages?includeArchived=true",
    "http://api.test/api/v1/stages/STAGE%2FX",
    "http://api.test/api/v1/stages",
    "http://api.test/api/v1/stages/STAGE%2FX",
    "http://api.test/api/v1/stages/STAGE%2FX",
  ]);
  assert.deepEqual(requests.map((item) => item.options.method), ["GET", "GET", "POST", "PATCH", "DELETE"]);
  assert.equal(requests[2].options.headers.Authorization, "Bearer test-hr-token");
  assert.equal(requests[4].options.headers.Authorization, "Bearer test-hr-token");
});

test("HTTP repository поддерживает CRUD команд", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    hrApiToken: "test-hr-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: { operationId: "op-team", status: "completed", entityId: "TEAM-X", version: 1 }, meta: {} });
    },
  });
  const create = { id: "TEAM-X", title: "Команда X", branchId: "MSQ-01", masterId: "MASTER-03", reason: "Согласованное добавление" };
  const update = { title: "Команда X+", branchId: "MSQ-01", masterId: "MASTER-01", status: "active", reason: "Согласованное изменение", expectedVersion: 1 };
  const archive = { reason: "Согласованное архивирование", expectedVersion: 2 };
  await repository.getTeams({ includeArchived: true });
  await repository.getTeam("TEAM/X");
  await repository.createTeam(create);
  await repository.updateTeam("TEAM/X", update);
  await repository.archiveTeam("TEAM/X", archive);
  assert.deepEqual(requests.map((item) => item.url), [
    "http://api.test/api/v1/teams?includeArchived=true",
    "http://api.test/api/v1/teams/TEAM%2FX",
    "http://api.test/api/v1/teams",
    "http://api.test/api/v1/teams/TEAM%2FX",
    "http://api.test/api/v1/teams/TEAM%2FX",
  ]);
  assert.deepEqual(requests.map((item) => item.options.method), ["GET", "GET", "POST", "PATCH", "DELETE"]);
});

test("HTTP repository назначает практику мастером и отправляет multipart от сотрудника", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    apiToken: "test-master-token",
    employeeApiToken: "test-employee-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: { operationId: "op", status: "completed", entityId: "PT-1", version: requests.length }, meta: {} }, 201);
    },
  });
  const assignment = {
    title: "Оклейка элемента",
    kitCode: "K2.1",
    dueAt: "2099-12-31T18:00:00Z",
    criteriaVersion: "v1",
    criteria: [{ id: "quality", label: "Качество", required: true }],
    expectedVersion: 2,
  };
  await repository.assignPracticalTask("EMP/1", assignment);

  const photo = new Blob(["synthetic-image"], { type: "image/png" });
  Object.defineProperty(photo, "name", { value: "result.png" });
  await repository.submitPracticeAttempt("PT/1", {
    comment: "Работа выполнена",
    photos: [photo],
    expectedVersion: 1,
  });

  assert.deepEqual(requests.map((item) => item.url), [
    "http://api.test/api/v1/employees/EMP%2F1/practical-task-assignments",
    "http://api.test/api/v1/practical-tasks/PT%2F1/submissions",
  ]);
  assert.equal(requests[0].options.headers.Authorization, "Bearer test-master-token");
  assert.deepEqual(JSON.parse(requests[0].options.body), assignment);
  assert.equal(requests[1].options.headers.Authorization, "Bearer test-employee-token");
  assert.equal(requests[1].options.headers["Content-Type"], undefined);
  assert.ok(requests[1].options.body instanceof FormData);
  assert.equal(requests[1].options.body.get("comment"), "Работа выполнена");
  assert.equal(requests[1].options.body.get("expectedVersion"), "1");
  assert.equal(requests[1].options.body.getAll("photos").length, 1);
});

test("HTTP repository supports skill CRUD and seeded kit reads", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    hrApiToken: "test-hr-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: { operationId: "op-skill", status: "completed", entityId: "SKILL-X", version: 1 }, meta: {} });
    },
  });
  const create = {
    id: "SKILL-X", code: "X_SKILL", title: "Навык X", description: "",
    category: "quality", level: "basic", criteria: ["Критерий"],
    evidenceTypes: ["photo"], validityDays: 0, position: 20,
    reason: "Согласованное добавление навыка",
  };
  const update = {
    title: "Навык X+", description: "Уточнённое описание.",
    category: "quality", level: "intermediate", criteria: ["Критерий"],
    evidenceTypes: ["photo", "practical_review"], validityDays: 365, position: 20,
    status: "active", reason: "Согласованное изменение навыка", expectedVersion: 1,
  };
  const archive = { reason: "Согласованное архивирование навыка", expectedVersion: 2 };

  await repository.getSkills({ includeArchived: true });
  await repository.getSkill("SKILL/X");
  await repository.createSkill(create);
  await repository.updateSkill("SKILL/X", update);
  await repository.archiveSkill("SKILL/X", archive);
  await repository.getSkillKits();
  await repository.getSkillKit("KIT/K21");

  assert.deepEqual(requests.map((item) => item.url), [
    "http://api.test/api/v1/skills?includeArchived=true",
    "http://api.test/api/v1/skills/SKILL%2FX",
    "http://api.test/api/v1/skills",
    "http://api.test/api/v1/skills/SKILL%2FX",
    "http://api.test/api/v1/skills/SKILL%2FX",
    "http://api.test/api/v1/skill-kits",
    "http://api.test/api/v1/skill-kits/KIT%2FK21",
  ]);
  assert.deepEqual(requests.map((item) => item.options.method), [
    "GET", "GET", "POST", "PATCH", "DELETE", "GET", "GET",
  ]);
  assert.equal(requests[2].options.headers.Authorization, "Bearer test-hr-token");
  assert.equal(requests[4].options.headers.Authorization, "Bearer test-hr-token");
});

test("HTTP repository reads coefficients and updates label with HR token", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    hrApiToken: "test-hr-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: {}, meta: {} });
    },
  });
  const update = {
    label: "Специалист",
    reason: "Название согласовано заказчиком",
    expectedVersion: 1,
  };

  await repository.getCoefficients();
  await repository.getCoefficient("COEFF/105");
  await repository.updateCoefficientLabel("COEFF/105", update);

  assert.deepEqual(requests.map((item) => item.url), [
    "http://api.test/api/v1/coefficients",
    "http://api.test/api/v1/coefficients/COEFF%2F105",
    "http://api.test/api/v1/coefficients/COEFF%2F105",
  ]);
  assert.deepEqual(requests.map((item) => item.options.method), ["GET", "GET", "PATCH"]);
  assert.equal(requests[2].options.headers.Authorization, "Bearer test-hr-token");
  assert.deepEqual(JSON.parse(requests[2].options.body), update);
});

test("HTTP repository reads filtered learning material list and card", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: {}, meta: {} });
    },
  });

  await repository.getLearningMaterials({
    query: "первая помощь",
    courseId: "COURSE-SAFETY",
    materialType: "text",
  });
  await repository.getLearningMaterial("COURSE-SAFETY/MAT-02");

  assert.deepEqual(requests.map((item) => item.url), [
    "http://api.test/api/v1/learning-materials?query=%D0%BF%D0%B5%D1%80%D0%B2%D0%B0%D1%8F+%D0%BF%D0%BE%D0%BC%D0%BE%D1%89%D1%8C&courseId=COURSE-SAFETY&materialType=text",
    "http://api.test/api/v1/learning-materials/COURSE-SAFETY%2FMAT-02",
  ]);
  assert.deepEqual(requests.map((item) => item.options.method), ["GET", "GET"]);
});

test("HTTP repository writes learning materials with the HR token", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1", hrApiToken: "test-hr-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: {}, meta: {} });
    },
  });
  await repository.createLearningMaterial({ id: "MAT-1" });
  await repository.updateLearningMaterial("MAT/1", { expectedVersion: 1 });
  await repository.archiveLearningMaterial("MAT/1", { reason: "Архивирование материала", expectedVersion: 2 });
  assert.deepEqual(requests.map((item) => item.options.method), ["POST", "PATCH", "DELETE"]);
  assert.ok(requests.every((item) => item.options.headers.Authorization === "Bearer test-hr-token"));
  assert.deepEqual(requests.map((item) => item.url), [
    "http://api.test/api/v1/learning-materials",
    "http://api.test/api/v1/learning-materials/MAT%2F1",
    "http://api.test/api/v1/learning-materials/MAT%2F1",
  ]);
});

test("HTTP repository manages courses and completes lessons with role tokens", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1", hrApiToken: "hr-token", employeeApiToken: "employee-token",
    fetchImpl: async (url, options) => { requests.push({ url: String(url), options }); return jsonResponse({ data: {}, meta: {} }); },
  });
  await repository.getLearningCourses();
  await repository.getLearningLessons("COURSE-SAFETY");
  await repository.updateLearningCourse("COURSE-SAFETY", { expectedVersion: 1 });
  await repository.updateLearningLesson("LESSON-1", { expectedVersion: 1 });
  await repository.getMyLearningProgress("EMP-TEST-002");
  await repository.completeLearningLesson("EMP-TEST-002", { lessonId: "LESSON-1", expectedVersion: 1 });
  assert.deepEqual(requests.map((item)=>item.options.headers.Authorization ?? ""), ["", "", "Bearer hr-token", "Bearer hr-token", "Bearer employee-token", "Bearer employee-token"]);
  assert.deepEqual(requests.map((item)=>item.options.method), ["GET","GET","PATCH","PATCH","GET","POST"]);
});

test("HTTP repository reads AI mentor diagnostics with the admin token", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    adminApiToken: "test-admin-token",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: { runtime: { ready: true } }, meta: {} });
    },
  });
  const response = await repository.getAIMentorAdminStatus();
  assert.equal(response.data.runtime.ready, true);
  assert.equal(requests[0].url, "http://api.test/api/v1/admin/ai-mentor/status");
  assert.equal(requests[0].options.method, "GET");
  assert.equal(requests[0].options.headers.Authorization, "Bearer test-admin-token");
});

test("HTTP repository uses the server session cookie without exposing a bearer token", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    adminApiToken: "must-not-be-used",
    cookieProvider: async () => "wrapper_session=signed-session",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      return jsonResponse({ data: { user: { id: "ADMIN-1", role: "admin" } }, meta: {} });
    },
  });
  await repository.getSession();
  assert.equal(requests[0].options.headers.Cookie, "wrapper_session=signed-session");
  assert.equal(requests[0].options.headers.Authorization, undefined);
  assert.equal(requests[0].options.credentials, "include");
});

test("HTTP repository logs in and clears the HttpOnly session through API endpoints", async () => {
  const requests = [];
  const repository = new HttpDevelopmentRepository({
    baseUrl: "http://api.test/api/v1",
    fetchImpl: async (url, options) => {
      requests.push({ url: String(url), options });
      if (options.method === "DELETE") return new Response(null, { status: 204 });
      return jsonResponse({ data: { user: { id: "ADMIN-1", role: "admin" } }, meta: {} });
    },
  });
  await repository.login("admin@example.test", "StrongPilot2026!");
  await repository.logout();
  assert.deepEqual(requests.map((item) => item.url), [
    "http://api.test/api/v1/auth/login",
    "http://api.test/api/v1/auth/session",
  ]);
  assert.deepEqual(requests.map((item) => item.options.method), ["POST", "DELETE"]);
});
