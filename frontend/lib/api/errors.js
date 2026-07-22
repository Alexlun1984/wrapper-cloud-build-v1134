// @ts-check

export const ErrorCode = Object.freeze({
  NOT_FOUND: "not_found",
  FORBIDDEN: "forbidden",
  VALIDATION: "validation_error",
  CONFLICT: "version_conflict",
  NETWORK: "network_error",
  UNSUPPORTED: "operation_not_available",
});

export class RepositoryError extends Error {
  /**
   * @param {string} code
   * @param {string} message
   * @param {number} status
   * @param {Record<string, unknown>=} details
   */
  constructor(code, message, status, details = {}) {
    super(message);
    this.name = "RepositoryError";
    this.code = code;
    this.status = status;
    this.details = details;
  }
}

/** @param {unknown} error */
export function toErrorMessage(error) {
  return error instanceof Error ? error.message : "Не удалось выполнить операцию.";
}
