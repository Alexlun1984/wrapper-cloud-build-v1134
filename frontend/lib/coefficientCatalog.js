export const coefficientCatalogSource = "unicraft-qualification-2026-07-23";

const seed = [
  ["COEFF-000", 0, "Обучение"],
  ["COEFF-100", 1, "Базовый уровень"],
  ["COEFF-105", 1.05, "Начальный уровень"],
  ["COEFF-110", 1.1, "Начальный уровень"],
  ["COEFF-115", 1.15, "Мастер оклейки"],
  ["COEFF-120", 1.2, "Гуру оклейки"],
];

export function createDefaultCoefficientLevels() {
  return seed.map(([id, value, label], index) => ({
    id,
    value,
    label,
    position: index + 1,
    sourceRef: coefficientCatalogSource,
    version: 1,
    createdAt: "2026-07-24T00:00:00Z",
    updatedAt: "2026-07-24T00:00:00Z",
  }));
}

export function formatCatalogCoefficient(value) {
  if (value === 0) return "0";
  return Number(value).toFixed(2).replace(/0$/, "");
}
