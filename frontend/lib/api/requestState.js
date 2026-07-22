// @ts-check

import { OperationStatus } from "./statuses.js";

export const requestState = Object.freeze({
  idle: () => ({ status: OperationStatus.IDLE, data: null, error: null }),
  loading: (data = null) => ({ status: OperationStatus.LOADING, data, error: null }),
  success: (data) => ({ status: OperationStatus.SUCCESS, data, error: null }),
  empty: () => ({ status: OperationStatus.EMPTY, data: null, error: null }),
  pending: (data = null) => ({ status: OperationStatus.PENDING, data, error: null }),
  completed: (data) => ({ status: OperationStatus.COMPLETED, data, error: null }),
  failed: (error) => ({ status: OperationStatus.FAILED, data: null, error }),
  conflict: (error) => ({ status: OperationStatus.CONFLICT, data: null, error }),
});
