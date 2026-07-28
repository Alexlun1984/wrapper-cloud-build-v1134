// Единая точка подключения данных для UI. По умолчанию используется mock;
// NEXT_PUBLIC_DATA_SOURCE=api включает HTTP API v1.3 с постоянными write-операциями.
import { HttpDevelopmentRepository } from "./httpRepository.js";
import { developmentRepository as mockDevelopmentRepository } from "./mockRepository.js";

const configuredSource = (process.env.NEXT_PUBLIC_DATA_SOURCE ?? "mock").trim().toLowerCase();
if (!["mock", "api"].includes(configuredSource)) {
  throw new Error(`NEXT_PUBLIC_DATA_SOURCE должен быть mock или api, получено: ${configuredSource}`);
}

export const repositoryDataSource = configuredSource;
const configuredApiUrl = process.env.NEXT_PUBLIC_API_URL;
const apiBaseUrl = typeof window === "undefined" ? configuredApiUrl : "/backend";
export const developmentRepository = configuredSource === "api"
  ? new HttpDevelopmentRepository({
    baseUrl: apiBaseUrl,
    apiToken: process.env.NEXT_PUBLIC_API_TOKEN,
    hrApiToken: process.env.NEXT_PUBLIC_HR_API_TOKEN,
    employeeApiToken: process.env.NEXT_PUBLIC_EMPLOYEE_API_TOKEN,
    adminApiToken: process.env.NEXT_PUBLIC_ADMIN_API_TOKEN,
    studentApiToken: process.env.NEXT_PUBLIC_STUDENT_API_TOKEN,
    curatorApiToken: process.env.NEXT_PUBLIC_CURATOR_API_TOKEN,
  })
  : mockDevelopmentRepository;
