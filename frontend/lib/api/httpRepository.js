// @ts-check

import { getFixtureEmployeeIds, getFixturePracticalTaskIds } from "./adapters.js";
import { ErrorCode, RepositoryError } from "./errors.js";

const DEFAULT_API_URL = "http://localhost:8080/api/v1";

/**
 * Read-only HTTP adapter for API v0.1. Write methods intentionally fail until
 * authentication, authorization, audit and persistence contracts are approved.
 */
export class HttpDevelopmentRepository {
  /** @param {{ baseUrl?: string, fetchImpl?: typeof fetch }=} options */
  constructor(options = {}) {
    this.baseUrl = (options.baseUrl ?? DEFAULT_API_URL).replace(/\/$/, "");
    this.fetchImpl = options.fetchImpl ?? globalThis.fetch;
    this.isReadOnly = true;
  }

  listEmployeeIds() {
    return getFixtureEmployeeIds();
  }

  listPracticalTaskIds() {
    return getFixturePracticalTaskIds();
  }

  /** @param {string} path */
  async request(path) {
    if (typeof this.fetchImpl !== "function") {
      throw new RepositoryError(ErrorCode.NETWORK, "Fetch недоступен в текущем окружении.", 0);
    }
    let response;
    try {
      response = await this.fetchImpl(`${this.baseUrl}${path}`, {
        method: "GET",
        headers: { Accept: "application/json" },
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

  submitPracticeReview() {
    return this.unsupportedWrite();
  }

  cancelPracticeConfirmation() {
    return this.unsupportedWrite();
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
      "API v0.1 работает только на чтение. Операция записи пока недоступна.",
      501,
    ));
  }
}
