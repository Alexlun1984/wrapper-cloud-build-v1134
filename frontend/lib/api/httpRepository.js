// @ts-check

import { getFixtureEmployeeIds, getFixturePracticalTaskIds } from "./adapters.js";
import { ErrorCode, RepositoryError } from "./errors.js";

const DEFAULT_API_URL = "http://localhost:8080/api/v1";
const DEFAULT_REQUEST_TIMEOUT_MS = 10_000;

/** HTTP adapter for the current API contract. Supports signed session cookies and temporary development Bearer tokens. */
export class HttpDevelopmentRepository {
  /** @param {{ baseUrl?: string, fetchImpl?: typeof fetch, apiToken?: string, hrApiToken?: string, employeeApiToken?: string, adminApiToken?: string, studentApiToken?: string, curatorApiToken?: string, cookieProvider?: () => Promise<string> }=} options */
  constructor(options = {}) {
    this.baseUrl = (options.baseUrl ?? DEFAULT_API_URL).replace(/\/$/, "");
    // Bind fetch: bare `globalThis.fetch` throws "Illegal invocation" in the browser
    // when called as `this.fetchImpl(...)`.
    this.fetchImpl = options.fetchImpl ?? ((input, init) => globalThis.fetch(input, init));
    this.apiToken = options.apiToken ?? "";
    this.hrApiToken = options.hrApiToken ?? this.apiToken;
    this.employeeApiToken = options.employeeApiToken ?? "";
    this.adminApiToken = options.adminApiToken ?? this.hrApiToken;
    this.studentApiToken = options.studentApiToken ?? "";
    this.curatorApiToken = options.curatorApiToken ?? this.hrApiToken;
    this.cookieProvider = options.cookieProvider;
    this.sessionAccessToken = options.sessionAccessToken ?? "";
    this.isReadOnly = false;
    this.usesDevelopmentBearerToken = Boolean(
      this.apiToken || this.hrApiToken || this.employeeApiToken || this.adminApiToken || this.studentApiToken || this.curatorApiToken,
    );
  }

  /** @param {string} token */
  setSessionAccessToken(token) {
    this.sessionAccessToken = String(token ?? "").trim();
  }

  listEmployeeIds() {
    return getFixtureEmployeeIds();
  }

  listPracticalTaskIds() {
    return getFixturePracticalTaskIds();
  }

  /**
   * @param {string} path
   * @param {{ method?: string, body?: unknown, authenticated?: boolean, apiToken?: string, timeoutMs?: number }=} options
   */
  async request(path, options = {}) {
    if (typeof this.fetchImpl !== "function") {
      throw new RepositoryError(ErrorCode.NETWORK, "Fetch недоступен в текущем окружении.", 0);
    }
    let response;
    try {
      /** @type {Record<string, string>} */
      const headers = { Accept: "application/json" };
      const isFormData = typeof FormData !== "undefined" && options.body instanceof FormData;
      if (options.body !== undefined && !isFormData) headers["Content-Type"] = "application/json";
      const cookie = this.cookieProvider ? await this.cookieProvider() : "";
      const apiToken = cookie ? "" : (options.apiToken ?? (options.authenticated ? this.apiToken : ""));
      if (cookie) headers.Cookie = cookie;
      else if (apiToken) headers.Authorization = `Bearer ${apiToken}`;
      response = await this.fetchImpl(`${this.baseUrl}${path}`, {
        method: options.method ?? "GET",
        headers,
        body: options.body === undefined ? undefined : (isFormData ? options.body : JSON.stringify(options.body)),
        cache: "no-store",
        credentials: "include",
        signal: AbortSignal.timeout(options.timeoutMs ?? DEFAULT_REQUEST_TIMEOUT_MS),
      });
    } catch (error) {
      throw new RepositoryError(ErrorCode.NETWORK, "Сервис временно недоступен. Попробуйте позже.", 0, {
        cause: error instanceof Error ? error.message : String(error),
      });
    }

    if (response.status === 204) {
      return { data: null };
    }
    let body;
    try {
      body = await response.json();
    } catch {
      throw new RepositoryError(ErrorCode.NETWORK, "Не удалось прочитать ответ сервера. Попробуйте ещё раз.", response.status);
    }
    if (!response.ok) {
      throw new RepositoryError(
        body?.error?.code ?? ErrorCode.NETWORK,
        body?.error?.message ?? "Не удалось выполнить действие. Попробуйте ещё раз.",
        response.status,
        body?.error?.details ?? {},
      );
    }
    return body;
  }

  /** @param {import("./contracts.js").EmployeeListFilters=} filters */
  getEmployees(filters = {}) {
    const query = new URLSearchParams();
    if (filters.query?.trim()) query.set("query", filters.query.trim());
    if (filters.scope && filters.scope !== "all") query.set("scope", filters.scope);
    if (filters.includeArchived) query.set("includeArchived", "true");
    const suffix = query.size ? `?${query.toString()}` : "";
    return this.request(`/employees${suffix}`, { apiToken: this.hrApiToken || this.apiToken });
  }

  /** @param {string} id */
  getEmployee(id) {
    return this.request(`/employees/${encodeURIComponent(id)}`, {
      apiToken: this.hrApiToken || this.employeeApiToken || this.apiToken,
    });
  }

  /** @param {{ includeArchived?: boolean }=} filters */
  getStages(filters = {}) {
    const suffix = filters.includeArchived ? "?includeArchived=true" : "";
    return this.request(`/stages${suffix}`);
  }

  /** @param {string} id */
  getStage(id) {
    return this.request(`/stages/${encodeURIComponent(id)}`);
  }

  /** @param {import("./contracts.js").StageCreateInput} input */
  createStage(input) {
    return this.request("/stages", { method: "POST", body: input, apiToken: this.hrApiToken });
  }

  /** @param {string} id @param {import("./contracts.js").StageUpdateInput} input */
  updateStage(id, input) {
    return this.request(`/stages/${encodeURIComponent(id)}`, { method: "PATCH", body: input, apiToken: this.hrApiToken });
  }

  /** @param {string} id @param {{ reason: string, expectedVersion: number }} input */
  archiveStage(id, input) {
    return this.request(`/stages/${encodeURIComponent(id)}`, { method: "DELETE", body: input, apiToken: this.hrApiToken });
  }

  /** @param {{ includeArchived?: boolean }=} filters */
  getSkills(filters = {}) {
    const suffix = filters.includeArchived ? "?includeArchived=true" : "";
    return this.request(`/skills${suffix}`);
  }

  /** @param {string} id */
  getSkill(id) {
    return this.request(`/skills/${encodeURIComponent(id)}`);
  }

  /** @param {import("./contracts.js").SkillCreateInput} input */
  createSkill(input) {
    return this.request("/skills", { method: "POST", body: input, apiToken: this.hrApiToken });
  }

  /** @param {string} id @param {import("./contracts.js").SkillUpdateInput} input */
  updateSkill(id, input) {
    return this.request(`/skills/${encodeURIComponent(id)}`, { method: "PATCH", body: input, apiToken: this.hrApiToken });
  }

  /** @param {string} id @param {{ reason: string, expectedVersion: number }} input */
  archiveSkill(id, input) {
    return this.request(`/skills/${encodeURIComponent(id)}`, { method: "DELETE", body: input, apiToken: this.hrApiToken });
  }

  getSkillKits() {
    return this.request("/skill-kits");
  }

  getCoefficients() {
    return this.request("/coefficients");
  }

  /** @param {string} id */
  getCoefficient(id) {
    return this.request(`/coefficients/${encodeURIComponent(id)}`);
  }

  /** @param {{ query?: string, courseId?: string, category?: string, materialType?: string, includeArchived?: boolean }=} filters */
  getLearningMaterials(filters = {}) {
    const params = new URLSearchParams();
    for (const key of ["query", "courseId", "category", "materialType"]) {
      if (filters[key]) params.set(key, filters[key]);
    }
    if (filters.includeArchived) params.set("includeArchived", "true");
    const suffix = params.size ? `?${params.toString()}` : "";
    return this.request(`/learning-materials${suffix}`);
  }

  /** @param {string} id */
  getLearningMaterial(id) {
    return this.request(`/learning-materials/${encodeURIComponent(id)}`);
  }

  createLearningMaterial(input) {
    return this.request("/learning-materials", { method: "POST", body: input, apiToken: this.adminApiToken || this.hrApiToken });
  }

  updateLearningMaterial(id, input) {
    return this.request(`/learning-materials/${encodeURIComponent(id)}`, { method: "PATCH", body: input, apiToken: this.adminApiToken || this.hrApiToken });
  }

  archiveLearningMaterial(id, input) {
    return this.request(`/learning-materials/${encodeURIComponent(id)}`, { method: "DELETE", body: input, apiToken: this.adminApiToken || this.hrApiToken });
  }

  uploadLearningMaterialMedia(id, { file, expectedVersion, reason }) {
    const body = new FormData();
    body.append("file", file);
    body.append("expectedVersion", String(expectedVersion ?? 0));
    body.append("reason", reason || "Загрузка видеоматериала");
    return this.request(`/learning-materials/${encodeURIComponent(id)}/media`, {
      method: "POST",
      body,
      apiToken: this.adminApiToken || this.hrApiToken,
    });
  }

  clearLearningMaterialMedia(id, input) {
    return this.request(`/learning-materials/${encodeURIComponent(id)}/media`, {
      method: "DELETE",
      body: input,
      apiToken: this.adminApiToken || this.hrApiToken,
    });
  }

  getLearningCourses() { return this.request("/learning-courses"); }
  getLearningLessons(courseId = "") {
    const suffix = courseId ? `?courseId=${encodeURIComponent(courseId)}` : "";
    return this.request(`/learning-lessons${suffix}`);
  }
  updateLearningCourse(id, input) {
    return this.request(`/learning-courses/${encodeURIComponent(id)}`, { method: "PATCH", body: input, apiToken: this.hrApiToken });
  }
  updateLearningLesson(id, input) {
    return this.request(`/learning-lessons/${encodeURIComponent(id)}`, { method: "PATCH", body: input, apiToken: this.hrApiToken });
  }
  getLearningTests(courseId = "", audience = "admin") {
    const suffix = courseId ? `?courseId=${encodeURIComponent(courseId)}` : "";
    const apiToken = audience === "employee" ? this.employeeApiToken : this.adminApiToken;
    return this.request(`/learning-tests${suffix}`, { apiToken });
  }
  createLearningTest(input) {
    return this.request("/learning-tests", { method: "POST", body: input, apiToken: this.adminApiToken });
  }
  updateLearningTest(id, input) {
    return this.request(`/learning-tests/${encodeURIComponent(id)}`, { method: "PATCH", body: input, apiToken: this.adminApiToken });
  }
  getLearningTestAttempts(employeeId, testId = "") {
    const suffix = testId ? `?testId=${encodeURIComponent(testId)}` : "";
    return this.request(`/employees/${encodeURIComponent(employeeId)}/learning-test-attempts${suffix}`, { apiToken: this.employeeApiToken });
  }
  submitLearningTestAttempt(employeeId, input) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/learning-test-attempts`, {
      method: "POST", body: input, apiToken: this.employeeApiToken,
    });
  }

  /** @param {string} id @param {import("./contracts.js").CoefficientLabelUpdateInput} input */
  updateCoefficientLabel(id, input) {
    return this.request(`/coefficients/${encodeURIComponent(id)}`, {
      method: "PATCH",
      body: input,
      apiToken: this.hrApiToken,
    });
  }

  /** @param {string} id */
  getSkillKit(id) {
    return this.request(`/skill-kits/${encodeURIComponent(id)}`);
  }

  getTeams(filters = {}) {
    const suffix = filters.includeArchived ? "?includeArchived=true" : "";
    return this.request(`/teams${suffix}`);
  }

  /** @param {string} id */
  getTeam(id) {
    return this.request(`/teams/${encodeURIComponent(id)}`);
  }

  /** @param {{ id: string, title: string, branchId: string, masterId: string, reason: string }} input */
  createTeam(input) {
    return this.request("/teams", { method: "POST", body: input, apiToken: this.hrApiToken });
  }

  /** @param {string} id @param {{ title: string, branchId: string, masterId: string, status: string, reason: string, expectedVersion: number }} input */
  updateTeam(id, input) {
    return this.request(`/teams/${encodeURIComponent(id)}`, { method: "PATCH", body: input, apiToken: this.hrApiToken });
  }

  /** @param {string} id @param {{ reason: string, expectedVersion: number }} input */
  archiveTeam(id, input) {
    return this.request(`/teams/${encodeURIComponent(id)}`, { method: "DELETE", body: input, apiToken: this.hrApiToken });
  }

  /** @param {import("./contracts.js").CreateEmployeeInput} input */
  createEmployee(input) {
    return this.request("/employees", {
      method: "POST",
      body: input,
      apiToken: this.hrApiToken,
    });
  }

  /**
   * @param {string} employeeId
   * @param {import("./contracts.js").EmployeeProfileUpdateInput} input
   */
  updateEmployeeProfile(employeeId, input) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}`, {
      method: "PATCH",
      body: input,
      apiToken: this.hrApiToken,
    });
  }

  /**
   * Soft-delete: archives the employee card while preserving history.
   * @param {string} employeeId
   * @param {{ reason: string, expectedVersion: number }} input
   */
  deleteEmployee(employeeId, input) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}`, {
      method: "DELETE",
      body: input,
      apiToken: this.hrApiToken,
    });
  }

  /**
   * Toggles the "Наставник" attribute on an already-hired employee's own card.
   * @param {string} employeeId
   * @param {{ isMentor: boolean, reason: string, expectedVersion: number }} input
   */
  setMentorStatus(employeeId, input) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/mentor-assignment`, {
      method: "POST",
      body: input,
      apiToken: this.hrApiToken,
    });
  }

  /**
   * @param {string} employeeId
   * @param {import("./contracts.js").AssignDevelopmentPlanInput} input
   */
  assignDevelopmentPlan(employeeId, input) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/development-plan-assignments`, {
      method: "POST",
      body: input,
      apiToken: this.hrApiToken,
    });
  }

  /**
   * @param {string} employeeId
   * @param {import("./contracts.js").PracticalTaskAssignmentInput} input
   */
  assignPracticalTask(employeeId, input) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/practical-task-assignments`, {
      method: "POST",
      body: input,
      apiToken: this.apiToken,
    });
  }

  /**
   * @param {string} employeeId
   * @param {import("./contracts.js").PracticeRequestInput} input
   */
  createPracticeRequest(employeeId, input, actor) {
    const apiToken = actor?.role === "employee" ? this.employeeApiToken : this.apiToken;
    return this.request(`/employees/${encodeURIComponent(employeeId)}/practice-requests`, {
      method: "POST",
      body: input,
      apiToken,
    });
  }

  /** @param {import("./contracts.js").PracticeRequestListFilters & { scope?: "master" | "hr" }=} filters */
  getPracticeRequests(filters = {}) {
    const query = new URLSearchParams();
    if (filters.status && filters.status !== "all") query.set("status", filters.status);
    if (filters.employeeId) query.set("employeeId", filters.employeeId);
    const suffix = query.size ? `?${query.toString()}` : "";
    const apiToken = filters.scope === "master"
      ? (filters.requestedById?.startsWith("MASTER") ? this.apiToken : this.employeeApiToken)
      : this.hrApiToken;
    return this.request(`/practice-requests${suffix}`, { apiToken });
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").PracticalTaskAssignmentInput} input
   */
  fulfillPracticeRequest(id, input) {
    return this.request(`/practice-requests/${encodeURIComponent(id)}/fulfillments`, {
      method: "POST",
      body: input,
      apiToken: this.apiToken,
    });
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").PracticeRequestDeclineInput} input
   */
  declinePracticeRequest(id, input) {
    return this.request(`/practice-requests/${encodeURIComponent(id)}/declines`, {
      method: "POST",
      body: input,
      apiToken: this.hrApiToken,
    });
  }

  /** @param {string=} employeeId */
  getMyDevelopment(employeeId = "EMP-011") {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/current-stage`, {
      apiToken: this.hrApiToken || this.employeeApiToken || this.apiToken,
    });
  }

  /** @param {string} employeeId */
  getAssessmentHistory(employeeId) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/assessment-history`, {
      apiToken: this.hrApiToken || this.employeeApiToken || this.apiToken,
    });
  }

  /** @param {string} employeeId */
  getEmployeeLearningProgress(employeeId) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/learning-progress`, {
      apiToken: this.hrApiToken,
    });
  }

  getMyLearningProgress(employeeId) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/learning-progress`, { apiToken: this.employeeApiToken });
  }

  completeLearningLesson(employeeId, input) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/learning-completions`, { method: "POST", body: input, apiToken: this.employeeApiToken });
  }

  /** @param {string} id */
  getPracticalTask(id) {
    return this.request(`/practical-tasks/${encodeURIComponent(id)}`);
  }

  /** @param {import("./contracts.js").PracticalTaskListFilters=} filters */
  getPracticalTasks(filters = {}) {
    const query = new URLSearchParams();
    if (filters.query?.trim()) query.set("query", filters.query.trim());
    if (filters.status && filters.status !== "all") query.set("status", filters.status);
    if (filters.employeeId) query.set("employeeId", filters.employeeId);
    if (filters.reviewerId) query.set("reviewerId", filters.reviewerId);
    const suffix = query.size ? `?${query.toString()}` : "";
    const apiToken = filters.reviewerId
      ? (filters.reviewerId.startsWith("MASTER") ? this.apiToken : this.employeeApiToken)
      : filters.employeeId
        ? this.employeeApiToken
        : this.hrApiToken;
    return this.request(`/practical-tasks${suffix}`, { apiToken });
  }

  /** @param {import("./contracts.js").AuditEventListFilters=} filters */
  getAuditEvents(filters = {}) {
    const query = new URLSearchParams();
    if (filters.query?.trim()) query.set("query", filters.query.trim());
    if (filters.action) query.set("action", filters.action);
    if (filters.entityType) query.set("entityType", filters.entityType);
    if (filters.actorId) query.set("actorId", filters.actorId);
    if (filters.actorRole) query.set("actorRole", filters.actorRole);
    if (filters.from) query.set("from", filters.from);
    if (filters.to) query.set("to", filters.to);
    if (filters.limit) query.set("limit", String(filters.limit));
    const suffix = query.size ? `?${query.toString()}` : "";
    const apiToken = filters.asAdmin
      ? (this.adminApiToken || this.hrApiToken)
      : this.hrApiToken;
    return this.request(`/audit-events${suffix}`, { apiToken });
  }

  exportAuditEvents(filters = {}) {
    const query = new URLSearchParams();
    if (filters.query?.trim()) query.set("query", filters.query.trim());
    if (filters.action) query.set("action", filters.action);
    if (filters.entityType) query.set("entityType", filters.entityType);
    if (filters.actorId) query.set("actorId", filters.actorId);
    if (filters.actorRole) query.set("actorRole", filters.actorRole);
    if (filters.from) query.set("from", filters.from);
    if (filters.to) query.set("to", filters.to);
    if (filters.limit) query.set("limit", String(filters.limit ?? 1000));
    const suffix = query.size ? `?${query.toString()}` : "";
    return this.request(`/audit-events/export${suffix}`, { apiToken: this.adminApiToken });
  }

  getUsers(filters = {}) {
    const query = new URLSearchParams();
    if (filters.query?.trim()) query.set("query", filters.query.trim());
    if (filters.status) query.set("status", filters.status);
    if (filters.role) query.set("role", filters.role);
    const suffix = query.size ? `?${query.toString()}` : "";
    return this.request(`/users${suffix}`, { apiToken: this.adminApiToken });
  }

  getUser(id) {
    return this.request(`/users/${encodeURIComponent(id)}`, { apiToken: this.adminApiToken });
  }

  createUser(input) {
    return this.request("/users", { method: "POST", body: input, apiToken: this.adminApiToken });
  }

  updateUser(id, input) {
    return this.request(`/users/${encodeURIComponent(id)}`, { method: "PATCH", body: input, apiToken: this.adminApiToken });
  }

  getNews(filters = {}) {
    const suffix = filters.includeArchived ? "?includeArchived=true" : "";
    return this.request(`/news${suffix}`);
  }

  createNews(input) {
    return this.request("/news", { method: "POST", body: input, apiToken: this.adminApiToken });
  }

  updateNews(id, input) {
    return this.request(`/news/${encodeURIComponent(id)}`, { method: "PATCH", body: input, apiToken: this.adminApiToken });
  }

  archiveNews(id, input) {
    return this.request(`/news/${encodeURIComponent(id)}`, { method: "DELETE", body: input, apiToken: this.adminApiToken });
  }

  restoreNews(id, input) {
    return this.updateNews(id, { ...input, status: "active" });
  }

  getSettings() {
    return this.request("/settings", { apiToken: this.adminApiToken });
  }

  getFeatureFlags() {
    return this.request("/feature-flags");
  }

  getOrgReferences() {
    return this.request("/org-references");
  }

  getAdminMetrics(filters = {}) {
    const params = new URLSearchParams();
    if (filters.from) params.set("from", filters.from);
    if (filters.to) params.set("to", filters.to);
    const suffix = params.toString() ? `?${params}` : "";
    return this.request(`/admin/metrics${suffix}`, { apiToken: this.adminApiToken });
  }

  updateSettings(input) {
    return this.request("/settings", { method: "PATCH", body: input, apiToken: this.adminApiToken });
  }

  publishLearningMaterial(id, input) {
    return this.request(`/learning-materials/${encodeURIComponent(id)}/publish`, { method: "POST", body: input, apiToken: this.adminApiToken });
  }

  publishLearningCourse(id, input) {
    return this.request(`/learning-courses/${encodeURIComponent(id)}/publish`, { method: "POST", body: input, apiToken: this.adminApiToken });
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").PracticeSubmissionInput} input
   */
  submitPracticeAttempt(id, input) {
    const formData = new FormData();
    formData.set("comment", input.comment);
    formData.set("expectedVersion", String(input.expectedVersion));
    for (const photo of input.photos) formData.append("photos", photo, photo.name);
    return this.request(`/practical-tasks/${encodeURIComponent(id)}/submissions`, {
      method: "POST",
      body: formData,
      apiToken: this.employeeApiToken,
    });
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").PracticeReviewInput} input
   * @param {import("./contracts.js").ReviewActor} actor
   */
  submitPracticeReview(id, input, actor) {
    const apiToken = actor?.role === "employee" ? this.employeeApiToken : this.apiToken;
    return this.request(`/practical-tasks/${encodeURIComponent(id)}/reviews`, {
      method: "POST",
      body: input,
      apiToken,
    });
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").ConfirmationCancellationInput} input
   * @param {import("./contracts.js").ReviewActor} actor
   */
  cancelPracticeConfirmation(id, input, _actor) {
    return this.request(`/practical-tasks/${encodeURIComponent(id)}/confirmation-cancellations`, {
      method: "POST",
      body: input,
      authenticated: true,
    });
  }

  /**
   * @param {string} employeeId
   * @param {import("./contracts.js").AttestationInput} input
   * @param {import("./contracts.js").ReviewActor} actor
   */
  recordAttestation(employeeId, input, _actor) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/attestations`, {
      method: "POST",
      body: input,
      apiToken: this.apiToken,
    });
  }

  /**
   * @param {string} employeeId
   * @param {import("./contracts.js").CoefficientChangeInput} input
   * @param {import("./contracts.js").ReviewActor} actor
   */
  changeCoefficient(employeeId, input, _actor) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/coefficient-changes`, {
      method: "POST",
      body: input,
      apiToken: this.hrApiToken,
    });
  }

  /** @param {{ query?: string, status?: string, stage?: string, curatorId?: string }=} filters */
  getStudents(filters = {}) {
    const query = new URLSearchParams();
    if (filters.query?.trim()) query.set("query", filters.query.trim());
    if (filters.status) query.set("status", filters.status);
    if (filters.stage) query.set("stage", filters.stage);
    if (filters.curatorId) query.set("curatorId", filters.curatorId);
    const suffix = query.size ? `?${query.toString()}` : "";
    return this.request(`/students${suffix}`, { apiToken: this.hrApiToken });
  }

  registerStudent(input) {
    return this.request("/auth/register", { method: "POST", body: input });
  }

  async loginRegisteredStudent(email, password) {
    try {
      const response = await this.request("/auth/tester-login", {
        method: "POST",
        body: { email, password },
      });
      const user = response?.data?.user;
      if (!user?.id) return null;
      return {
        id: user.id,
        email: user.email,
        role: user.role,
        displayName: user.displayName,
        testMode: Boolean(user.testMode),
        testerEmail: user.email,
        testerName: user.displayName,
      };
    } catch (error) {
      if (error?.status === 401 || error?.code === "unauthorized") return null;
      throw error;
    }
  }

  async loginWithGoogle(input) {
    const response = await this.request("/auth/google", {
      method: "POST",
      body: input,
    });
    return response?.data ?? null;
  }

  getRegistrations(status = "pending") {
    const suffix = status ? `?status=${encodeURIComponent(status)}` : "";
    return this.request(`/registrations${suffix}`, { apiToken: this.sessionAccessToken });
  }

  approveRegistration(id, input) {
    return this.request(`/registrations/${encodeURIComponent(id)}/approve`, {
      method: "POST", body: input, apiToken: this.sessionAccessToken,
    });
  }

  rejectRegistration(id, input) {
    return this.request(`/registrations/${encodeURIComponent(id)}/reject`, {
      method: "POST", body: input, apiToken: this.sessionAccessToken,
    });
  }

  allowRegistrationRetry(id) {
    return this.request(`/registrations/${encodeURIComponent(id)}/allow-retry`, {
      method: "POST", body: {}, apiToken: this.sessionAccessToken,
    });
  }

  /** @param {string} id @param {"student" | "curator"=} audience */
  getStudent(id, audience = "curator") {
    const apiToken = audience === "student" ? this.studentApiToken : this.curatorApiToken;
    return this.request(`/students/${encodeURIComponent(id)}`, { apiToken });
  }

  createStudent(input) {
    return this.request("/students", { method: "POST", body: input, apiToken: this.hrApiToken });
  }

  /** @param {string} id @param {object} input @param {"curator" | "hr"=} audience */
  updateStudent(id, input, audience = "curator") {
    const apiToken = audience === "hr" ? this.hrApiToken : this.curatorApiToken;
    return this.request(`/students/${encodeURIComponent(id)}`, { method: "PATCH", body: input, apiToken });
  }

  /** @param {string} studentId @param {"student" | "curator" | "hr"=} audience */
  getStudentTasks(studentId, audience = "curator") {
    const apiToken = audience === "student" ? this.studentApiToken : audience === "hr" ? this.hrApiToken : this.curatorApiToken;
    return this.request(`/students/${encodeURIComponent(studentId)}/practicum-tasks`, { apiToken });
  }

  createStudentTask(studentId, input) {
    return this.request(`/students/${encodeURIComponent(studentId)}/practicum-tasks`, {
      method: "POST", body: input, apiToken: this.hrApiToken,
    });
  }

  submitStudentTask(id, input) {
    return this.request(`/practicum-tasks/${encodeURIComponent(id)}/submissions`, {
      method: "POST", body: input, apiToken: this.studentApiToken,
    });
  }

  reviewStudentTask(id, input) {
    return this.request(`/practicum-tasks/${encodeURIComponent(id)}/reviews`, {
      method: "POST", body: input, apiToken: this.hrApiToken,
    });
  }

  setCuratorStatus(employeeId, input) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/curator-assignment`, {
      method: "POST",
      body: input,
      apiToken: this.hrApiToken,
    });
  }

  getNotifications(audience = "employee") {
    const apiToken = audience === "employee" ? this.employeeApiToken : this.hrApiToken;
    return this.request("/notifications", { apiToken });
  }

  sendEmployeeNotification(employeeId, input, audience = "hr") {
    const apiToken = audience === "admin" ? this.adminApiToken : this.hrApiToken;
    return this.request(`/employees/${encodeURIComponent(employeeId)}/notifications`, {
      method: "POST", body: input, apiToken,
    });
  }

  /**
   * Asks the AI mentor a question grounded in the learning material index.
   * Backed by /api/v1/ai/chat, which is registered when the backend has
   * GEMINI_API_KEY configured.
   * @param {string} question
   */
  askAIMentor(question) {
    return this.request("/ai/chat", {
      method: "POST", body: { question }, apiToken: this.employeeApiToken,
      timeoutMs: 30_000,
    });
  }

  /** @param {string} email @param {string} password */
  login(email, password) {
    return this.request("/auth/login", {
      method: "POST",
      body: { email, password },
      timeoutMs: 15_000,
    });
  }

  getSession() {
    return this.request("/auth/session");
  }

  logout() {
    return this.request("/auth/session", { method: "DELETE" });
  }

  getAIMentorHistory() {
    return this.request("/ai/chat", { apiToken: this.employeeApiToken });
  }

  clearAIMentorHistory() {
    return this.request("/ai/chat", {
      method: "DELETE", apiToken: this.employeeApiToken,
    });
  }

  getAIMentorAdminStatus() {
    return this.request("/admin/ai-mentor/status", {
      apiToken: this.adminApiToken,
    });
  }
}
