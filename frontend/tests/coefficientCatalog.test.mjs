import test from "node:test";
import assert from "node:assert/strict";
import { createDefaultCoefficientLevels, formatCatalogCoefficient } from "../lib/coefficientCatalog.js";
import { MockDevelopmentRepository } from "../lib/api/mockRepository.js";

const hr = { id: "HR-01", role: "hr", displayName: "HR-01" };

test("coefficient catalog seed contains the fixed 0…1.2 scale", () => {
  const items = createDefaultCoefficientLevels();
  assert.deepEqual(items.map((item) => item.value), [0, 1, 1.05, 1.1, 1.15, 1.2]);
  assert.equal(new Set(items.map((item) => item.id)).size, 6);
  assert.deepEqual(items.map((item) => formatCatalogCoefficient(item.value)), ["0", "1.0", "1.05", "1.1", "1.15", "1.2"]);
});

test("mock repository updates only coefficient label and writes audit", async () => {
  const repository = new MockDevelopmentRepository({ latencyMs: 0 });
  const before = (await repository.getCoefficient("COEFF-105")).data;
  const result = (await repository.updateCoefficientLabel("COEFF-105", {
    label: "Специалист",
    reason: "Название согласовано заказчиком",
    expectedVersion: before.version,
  }, hr)).data;
  const after = (await repository.getCoefficient("COEFF-105")).data;

  assert.equal(result.version, 2);
  assert.equal(after.label, "Специалист");
  assert.equal(after.value, before.value);
  assert.equal(after.position, before.position);
  const audit = (await repository.getAuditEvents({
    entityType: "coefficient_level",
    action: "coefficient_label_updated",
  }, hr)).data;
  assert.equal(audit.total, 1);
});
