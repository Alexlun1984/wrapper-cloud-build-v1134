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

test("HTTP repository преобразует API-ошибки и блокирует запись", async () => {
  const repository = new HttpDevelopmentRepository({
    fetchImpl: async () => jsonResponse({ error: { code: "not_found", message: "Нет сотрудника" }, meta: {} }, 404),
  });

  await assert.rejects(repository.getEmployee("EMP-404"), (error) => error.code === "not_found" && error.status === 404);
  await assert.rejects(repository.submitPracticeReview(), (error) => error.code === "operation_not_available" && error.status === 501);
});
