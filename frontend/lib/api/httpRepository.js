// @ts-check

import { getFixtureEmployeeIds, getFixturePracticalTaskIds } from "./adapters.js";
import { ErrorCode, RepositoryError } from "./errors.js";

const DEFAULT_API_URL = "http://localhost:8080/api/v1";

/** HTTP adapter for API v0.2. Practice writes use temporary development actor headers. */
export class HttpDevelopmentRepository {
  /** @param {{ baseUrl?: string, fetchImpl?: typeof fetch }=} options */
  constructor(options = {}) {
    this.baseUrl = (options.baseUrl ?? DEFAULT_API_URL).replace(/\/$/, "");
    this.fetchImpl = options.fetchImpl ?? globalThis.fetch;
    this.isReadOnly = false;
    this.usesDevelopmentActorHeaders = true;
  }

  listEmployeeIds() {
    return getFixtureEmployeeIds();
  }

  listPracticalTaskIds() {
    return getFixturePracticalTaskIds();
  }

  /**
   * @param {string} path
   * @param {{ method?: string, body?: unknown, actor?: import("./contracts.js").ReviewActor }=} options
   */
  async request(path, options = {}) {
    if (typeof this.fetchImpl !== "function") {
      throw new RepositoryError(ErrorCode.NETWORK, "Fetch недоступен в текущем окружении.", 0);
    }
    let response;
    try {
      /** @type {Record<string, string>} */
      const headers = { Accept: "application/json" };
      if (options.body !== undefined) headers["Content-Type"] = "application/json";
      if (options.actor) {
        headers["X-Actor-ID"] = options.actor.id;
        headers["X-Actor-Role"] = options.actor.role;
        headers["X-Actor-Name"] = options.actor.displayName;
      }
      response = await this.fetchImpl(`${this.baseUrl}${path}`, {
        method: options.method ?? "GET",
        headers,
        body: options.body === undefined ? undefined : JSON.stringify(options.body),
        cache: "no-store",
      });
    } catch (error) {
      throw new RepositoryError(ErrorCode.NETWORK, "Backend API недоступен.", 0, {
        cause: error instanceof Error ? error.message : String(error),
      });
    }

    let body;
    try {
      body = await response.json();
    } catch {
      throw new RepositoryError(ErrorCode.NETWORK, "Backend вернул некорректный JSON.", response.status);
    }
    if (!response.ok) {
      throw new RepositoryError(
        body?.error?.code ?? ErrorCode.NETWORK,
        body?.error?.message ?? `Backend вернул HTTP ${response.status}.`,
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
    const suffix = query.size ? `?${query.toString()}` : "";
    return this.request(`/employees${suffix}`);
  }

  /** @param {string} id */
  getEmployee(id) {
    return this.request(`/employees/${encodeURIComponent(id)}`);
  }

  /** @param {string=} employeeId */
  getMyDevelopment(employeeId = "EMP-TEST-002") {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/current-stage`);
  }

  /** @param {string} employeeId */
  getAssessmentHistory(employeeId) {
    return this.request(`/employees/${encodeURIComponent(employeeId)}/assessment-history`);
  }

  /** @param {string} id */
  getPracticalTask(id) {
    return this.request(`/practical-tasks/${encodeURIComponent(id)}`);
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").PracticeReviewInput} input
   * @param {import("./contracts.js").ReviewActor} actor
   */
  submitPracticeReview(id, input, actor) {
    return this.request(`/practical-tasks/${encodeURIComponent(id)}/reviews`, {
      method: "POST",
      body: input,
      actor,
    });
  }

  /**
   * @param {string} id
   * @param {import("./contracts.js").ConfirmationCancellationInput} input
   * @param {import("./contracts.js").ReviewActor} actor
   */
  cancelPracticeConfirmation(id, input, actor) {
    return this.request(`/practical-tasks/${encodeURIComponent(id)}/confirmation-cancellations`, {
      method: "POST",
      body: input,
      actor,
    });
  }

  recordAttestation() {
    return this.unsupportedWrite();
  }

  changeCoefficient() {
    return this.unsupportedWrite();
  }

  unsupportedWrite() {
    return Promise.reject(new RepositoryError(
      ErrorCode.UNSUPPORTED,
      "Операция ещё не входит в API v0.2.",
      501,
    ));
  }
}
