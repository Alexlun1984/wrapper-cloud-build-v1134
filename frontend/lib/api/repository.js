// Единая точка подключения данных для UI. По умолчанию используется mock;
// NEXT_PUBLIC_DATA_SOURCE=api включает HTTP API v1.3 с постоянными write-операциями.
import { HttpDevelopmentRepository } from "./httpRepository.js";
import { developmentRepository as mockDevelopmentRepository } from "./mockRepository.js";

const configuredSource = (process.env.NEXT_PUBLIC_DATA_SOURCE ?? "mock").trim().toLowerCase();
if (!["mock", "api"].includes(configuredSource)) {
  throw new Error(`NEXT_PUBLIC_DATA_SOURCE должен быть mock или api, получено: ${configuredSource}`);
}

export const repositoryDataSource = configuredSource;
export const repositoryAuthMode = (process.env.NEXT_PUBLIC_AUTH_MODE ?? "demo").trim().toLowerCase();
if (!["demo", "api_session"].includes(repositoryAuthMode)) {
  throw new Error(`NEXT_PUBLIC_AUTH_MODE должен быть demo или api_session, получено: ${repositoryAuthMode}`);
}
const configuredApiUrl = process.env.NEXT_PUBLIC_API_URL;
const apiBaseUrl = typeof window === "undefined" ? configuredApiUrl : "/backend";
const useDevelopmentTokens = repositoryAuthMode === "demo";

// Dev Bearer tokens: prefer .env.local, fall back to the same defaults as backend config
// so role pages (student/curator) never call the API without Authorization.
const defaultMasterToken = "local-master-02-token";
const defaultHrToken = "local-hr-01-token";
const defaultEmployeeToken = "local-employee-02-token";
const defaultAdminToken = "local-admin-01-token";
const defaultStudentToken = "local-student-01-token";
const defaultCuratorToken = "local-curator-01-token";

async function serverCookieHeader() {
  if (typeof window !== "undefined" || repositoryAuthMode !== "api_session") return "";
  const { cookies } = await import("next/headers");
  return (await cookies()).toString();
}

export const developmentRepository = configuredSource === "api"
  ? new HttpDevelopmentRepository({
    baseUrl: apiBaseUrl,
    apiToken: useDevelopmentTokens ? (process.env.NEXT_PUBLIC_API_TOKEN || defaultMasterToken) : "",
    hrApiToken: useDevelopmentTokens ? (process.env.NEXT_PUBLIC_HR_API_TOKEN || defaultHrToken) : "",
    employeeApiToken: useDevelopmentTokens ? (process.env.NEXT_PUBLIC_EMPLOYEE_API_TOKEN || defaultEmployeeToken) : "",
    adminApiToken: useDevelopmentTokens ? (process.env.NEXT_PUBLIC_ADMIN_API_TOKEN || defaultAdminToken) : "",
    studentApiToken: useDevelopmentTokens ? (process.env.NEXT_PUBLIC_STUDENT_API_TOKEN || defaultStudentToken) : "",
    curatorApiToken: useDevelopmentTokens ? (process.env.NEXT_PUBLIC_CURATOR_API_TOKEN || defaultCuratorToken) : "",
    cookieProvider: repositoryAuthMode === "api_session" && typeof window === "undefined"
      ? serverCookieHeader
      : undefined,
  })
  : mockDevelopmentRepository;
