import { promises as fs } from "node:fs";
import path from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";
import { unicraftCourses } from "../frontend/lib/unicraftCatalog.js";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const defaultDatasetPath = path.join(root, "data", "evals", "ai-mentor-regression-v1.1.json");
const defaultOutputPath = path.join(root, ".cache", "ai-mentor-regression-report.json");

function argumentValue(name, fallback = "") {
  const index = process.argv.indexOf(name);
  return index >= 0 ? process.argv[index + 1] : fallback;
}

function hasArgument(name) {
  return process.argv.includes(name);
}

function positiveInteger(value, fallback, name) {
  if (value === "" || value === undefined) return fallback;
  const parsed = Number(value);
  if (!Number.isInteger(parsed) || parsed < 0) {
    throw new Error(`${name} must be a non-negative integer`);
  }
  return parsed;
}

function checksFor(testCase) {
  if (Array.isArray(testCase.checks)) return testCase.checks;
  return testCase.kind === "grounded" ? ["search", "chat"] : ["chat"];
}

function normalizedText(value) {
  return String(value ?? "")
    .normalize("NFKC")
    .toLocaleLowerCase("ru")
    .replaceAll("ё", "е")
    .replace(/\s+/g, " ")
    .trim();
}

function keywordsMatch(answer, groups = []) {
  const normalizedAnswer = normalizedText(answer);
  const details = groups.map((group) => {
    const terms = group.map(normalizedText);
    return {
      terms: group,
      matched: terms.some((term) => normalizedAnswer.includes(term)),
    };
  });
  return {
    passed: details.every((group) => group.matched),
    groups: details,
  };
}

function validateDataset(dataset) {
  const errors = [];
  const knownMaterialIDs = new Set(
    unicraftCourses.flatMap((course) => course.materials.map((material) => material.id)),
  );
  if (!dataset || typeof dataset !== "object") errors.push("dataset must be an object");
  if (!Array.isArray(dataset?.cases) || dataset.cases.length === 0) {
    errors.push("dataset.cases must be a non-empty array");
    return errors;
  }
  const ids = new Set();
  for (const [index, testCase] of dataset.cases.entries()) {
    const label = testCase?.id || `case at index ${index}`;
    if (!testCase?.id || typeof testCase.id !== "string") errors.push(`${label}: id is required`);
    if (ids.has(testCase?.id)) errors.push(`${label}: duplicate id`);
    ids.add(testCase?.id);
    if (!["grounded", "refusal"].includes(testCase?.kind)) {
      errors.push(`${label}: kind must be grounded or refusal`);
    }
    if (!testCase?.question || typeof testCase.question !== "string") {
      errors.push(`${label}: question is required`);
    }
    const checks = checksFor(testCase);
    if (checks.length === 0 || checks.some((check) => !["search", "chat"].includes(check))) {
      errors.push(`${label}: checks may contain only search and chat`);
    }
    if (testCase.kind === "grounded") {
      if (!Array.isArray(testCase.expectedMaterialIds) || testCase.expectedMaterialIds.length === 0) {
        errors.push(`${label}: grounded case requires expectedMaterialIds`);
      }
      for (const materialID of testCase.expectedMaterialIds ?? []) {
        if (!knownMaterialIDs.has(materialID)) errors.push(`${label}: unknown material id ${materialID}`);
      }
      if (testCase.answerKeywordGroups !== undefined) {
        if (
          !Array.isArray(testCase.answerKeywordGroups)
          || testCase.answerKeywordGroups.some(
            (group) => !Array.isArray(group) || group.length === 0 || group.some((term) => typeof term !== "string"),
          )
        ) {
          errors.push(`${label}: answerKeywordGroups must be arrays of non-empty string arrays`);
        }
      }
    } else if (Array.isArray(testCase.expectedMaterialIds) && testCase.expectedMaterialIds.length > 0) {
      errors.push(`${label}: refusal case must not declare expectedMaterialIds`);
    }
  }
  return errors;
}

function delay(milliseconds) {
  return new Promise((resolve) => setTimeout(resolve, milliseconds));
}

function createThrottler(intervalMilliseconds) {
  let lastRequestAt = 0;
  return async () => {
    const remaining = lastRequestAt + intervalMilliseconds - Date.now();
    if (remaining > 0) await delay(remaining);
    lastRequestAt = Date.now();
  };
}

async function requestJSON(url, { token, method = "GET", body, timeoutMilliseconds = 90_000 }) {
  const response = await fetch(url, {
    method,
    headers: {
      Accept: "application/json",
      Authorization: `Bearer ${token}`,
      ...(body === undefined ? {} : { "Content-Type": "application/json" }),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
    signal: AbortSignal.timeout(timeoutMilliseconds),
  });
  const responseText = await response.text();
  let payload;
  try {
    payload = responseText ? JSON.parse(responseText) : null;
  } catch {
    payload = null;
  }
  if (!response.ok) {
    const message = payload?.error?.message || payload?.message || responseText.slice(0, 300);
    throw new Error(`${method} ${url} returned ${response.status}: ${message}`);
  }
  return payload;
}

function errorMessage(error) {
  return error?.message ?? String(error);
}

function summarize(results, defaults, strict) {
  const search = results.filter((result) => result.check === "search");
  const groundedChat = results.filter((result) => result.check === "chat" && result.kind === "grounded");
  const refusalChat = results.filter((result) => result.check === "chat" && result.kind === "refusal");
  const passed = (items) => items.filter((item) => item.passed).length;
  const ratio = (items) => items.length ? passed(items) / items.length : null;
  const reciprocalRanks = search
    .filter((item) => Number.isInteger(item.rank) && item.rank > 0)
    .map((item) => 1 / item.rank);
  const metrics = {
    search: {
      total: search.length,
      passed: passed(search),
      hitRate: ratio(search),
      top1Rate: search.length
        ? search.filter((item) => item.rank === 1).length / search.length
        : null,
      meanReciprocalRank: search.length
        ? reciprocalRanks.reduce((sum, value) => sum + value, 0) / search.length
        : null,
    },
    groundedChat: {
      total: groundedChat.length,
      passed: passed(groundedChat),
      passRate: ratio(groundedChat),
    },
    refusalChat: {
      total: refusalChat.length,
      passed: passed(refusalChat),
      passRate: ratio(refusalChat),
    },
  };
  const thresholds = {
    minimumSearchHitRate: Number(defaults.minimumSearchHitRate ?? 0.8),
    minimumGroundedChatPassRate: Number(defaults.minimumGroundedChatPassRate ?? 0.75),
    minimumRefusalPassRate: Number(defaults.minimumRefusalPassRate ?? 1),
  };
  const thresholdChecks = [
    metrics.search.total === 0 || metrics.search.hitRate >= thresholds.minimumSearchHitRate,
    metrics.groundedChat.total === 0
      || metrics.groundedChat.passRate >= thresholds.minimumGroundedChatPassRate,
    metrics.refusalChat.total === 0
      || metrics.refusalChat.passRate >= thresholds.minimumRefusalPassRate,
  ];
  return {
    passed: strict ? results.every((result) => result.passed) : thresholdChecks.every(Boolean),
    strict,
    thresholds,
    metrics,
  };
}

function percentage(value) {
  return value === null ? "—" : `${(value * 100).toFixed(1)}%`;
}

function markdownReport(report) {
  const failures = report.results.filter((result) => !result.passed);
  const lines = [
    "# Отчёт регрессии AI-наставника",
    "",
    `Дата: ${report.generatedAt}`,
    `Набор: ${report.datasetVersion}`,
    `Режим: ${report.mode}`,
    `Результат: **${report.summary.passed ? "пройден" : "не пройден"}**`,
    "",
    "## Метрики",
    "",
    "| Проверка | Пройдено | Доля | Дополнительно |",
    "|---|---:|---:|---:|",
    `| Поиск | ${report.summary.metrics.search.passed}/${report.summary.metrics.search.total} | ${percentage(report.summary.metrics.search.hitRate)} | Top-1 ${percentage(report.summary.metrics.search.top1Rate)}, MRR ${(report.summary.metrics.search.meanReciprocalRank ?? 0).toFixed(3)} |`,
    `| Ответы по материалам | ${report.summary.metrics.groundedChat.passed}/${report.summary.metrics.groundedChat.total} | ${percentage(report.summary.metrics.groundedChat.passRate)} | правильный источник и смысловые маркеры |`,
    `| Честные отказы | ${report.summary.metrics.refusalChat.passed}/${report.summary.metrics.refusalChat.total} | ${percentage(report.summary.metrics.refusalChat.passRate)} | без источников |`,
    "",
    "## Непройденные сценарии",
    "",
  ];
  if (failures.length === 0) {
    lines.push("Непройденных сценариев нет.");
  } else {
    for (const failure of failures) {
      lines.push(`- \`${failure.caseId}\` (${failure.check}): ${failure.reason || "условия не выполнены"}`);
    }
  }
  lines.push("");
  return `${lines.join("\n")}\n`;
}

const datasetPath = path.resolve(argumentValue("--dataset", defaultDatasetPath));
const outputPath = path.resolve(argumentValue("--output", defaultOutputPath));
const mode = argumentValue("--mode", "search");
const tag = argumentValue("--tag");
const caseID = argumentValue("--case");
const maximumCases = positiveInteger(argumentValue("--max"), 0, "--max");
const delayMilliseconds = positiveInteger(
  argumentValue("--delay-ms", process.env.AI_EVAL_DELAY_MS ?? "22000"),
  22_000,
  "--delay-ms",
);
const validateOnly = hasArgument("--validate-only");
const strict = hasArgument("--strict");
const resetHistory = hasArgument("--reset-history");

if (!["search", "chat", "all"].includes(mode)) {
  throw new Error("--mode must be search, chat, or all");
}

const dataset = JSON.parse(await fs.readFile(datasetPath, "utf8"));
const validationErrors = validateDataset(dataset);
if (validationErrors.length > 0) {
  console.error(`Dataset validation failed with ${validationErrors.length} error(s):`);
  for (const error of validationErrors) console.error(`- ${error}`);
  process.exitCode = 1;
} else if (validateOnly) {
  const grounded = dataset.cases.filter((testCase) => testCase.kind === "grounded").length;
  const refusals = dataset.cases.filter((testCase) => testCase.kind === "refusal").length;
  console.log(`Dataset is valid: ${dataset.cases.length} cases (${grounded} grounded, ${refusals} refusal).`);
} else {
  const token = argumentValue("--token", process.env.AI_EVAL_TOKEN || process.env.DEV_EMPLOYEE_TOKEN);
  if (!token) throw new Error("Set AI_EVAL_TOKEN or pass --token for an online evaluation");
  const baseURL = argumentValue(
    "--base-url",
    process.env.AI_EVAL_BASE_URL || "http://localhost:8080/api/v1",
  ).replace(/\/+$/, "");
  const enabledChecks = new Set(mode === "all" ? ["search", "chat"] : [mode]);
  if (enabledChecks.has("chat") && !resetHistory) {
    console.warn(
      "Chat history will be preserved. Use --reset-history with a dedicated test actor for isolated cases.",
    );
  }
  let selectedCases = dataset.cases.filter((testCase) =>
    checksFor(testCase).some((check) => enabledChecks.has(check)),
  );
  if (tag) selectedCases = selectedCases.filter((testCase) => testCase.tags?.includes(tag));
  if (caseID) selectedCases = selectedCases.filter((testCase) => testCase.id === caseID);
  if (maximumCases > 0) selectedCases = selectedCases.slice(0, maximumCases);
  if (selectedCases.length === 0) throw new Error("No cases match the selected filters");

  const throttle = createThrottler(delayMilliseconds);
  const results = [];
  let completedChecks = 0;
  const totalChecks = selectedCases.reduce(
    (total, testCase) =>
      total + checksFor(testCase).filter((check) => enabledChecks.has(check)).length,
    0,
  );
  for (const testCase of selectedCases) {
    if (checksFor(testCase).includes("search") && enabledChecks.has("search")) {
      completedChecks += 1;
      console.log(`[${completedChecks}/${totalChecks}] search ${testCase.id}`);
      try {
        await throttle();
        const limit = Number(dataset.defaults?.searchLimit ?? 5);
        const payload = await requestJSON(
          `${baseURL}/ai/materials/search?query=${encodeURIComponent(testCase.question)}&limit=${limit}`,
          { token },
        );
        const items = payload?.data?.items ?? [];
        const rankIndex = items.findIndex((item) =>
          testCase.expectedMaterialIds.includes(item.materialId),
        );
        results.push({
          caseId: testCase.id,
          kind: testCase.kind,
          check: "search",
          passed: rankIndex >= 0,
          rank: rankIndex >= 0 ? rankIndex + 1 : null,
          reason: rankIndex >= 0 ? "" : `expected source is absent from top ${limit}`,
          expectedMaterialIds: testCase.expectedMaterialIds,
          returned: items.map((item) => ({
            materialId: item.materialId,
            title: item.title,
            score: item.score,
          })),
        });
      } catch (error) {
        results.push({
          caseId: testCase.id,
          kind: testCase.kind,
          check: "search",
          passed: false,
          reason: errorMessage(error),
        });
      }
    }

    if (checksFor(testCase).includes("chat") && enabledChecks.has("chat")) {
      completedChecks += 1;
      console.log(`[${completedChecks}/${totalChecks}] chat ${testCase.id}`);
      try {
        if (resetHistory) {
          await requestJSON(`${baseURL}/ai/chat`, { token, method: "DELETE" });
        }
        await throttle();
        const payload = await requestJSON(`${baseURL}/ai/chat`, {
          token,
          method: "POST",
          body: { question: testCase.question },
        });
        const answer = payload?.data ?? {};
        if (testCase.kind === "refusal") {
          const passed = answer.confident === false
            && answer.escalate === true
            && Array.isArray(answer.sources)
            && answer.sources.length === 0;
          results.push({
            caseId: testCase.id,
            kind: testCase.kind,
            check: "chat",
            passed,
            reason: passed ? "" : "assistant did not return a clean honest refusal",
            answer,
          });
        } else {
          const sourceIDs = (answer.sources ?? []).map((source) => source.materialId);
          const sourcePassed = sourceIDs.some((id) => testCase.expectedMaterialIds.includes(id));
          const keywordResult = keywordsMatch(answer.answer, testCase.answerKeywordGroups);
          const passed = answer.confident === true
            && answer.escalate === false
            && sourcePassed
            && keywordResult.passed;
          const reasons = [];
          if (answer.confident !== true || answer.escalate !== false) reasons.push("answer is not confident");
          if (!sourcePassed) reasons.push("expected source is not cited");
          if (!keywordResult.passed) reasons.push("answer misses semantic markers");
          results.push({
            caseId: testCase.id,
            kind: testCase.kind,
            check: "chat",
            passed,
            reason: reasons.join("; "),
            expectedMaterialIds: testCase.expectedMaterialIds,
            keywordGroups: keywordResult.groups,
            answer,
          });
        }
      } catch (error) {
        results.push({
          caseId: testCase.id,
          kind: testCase.kind,
          check: "chat",
          passed: false,
          reason: errorMessage(error),
        });
      }
    }
  }

  const summary = summarize(results, dataset.defaults ?? {}, strict);
  const report = {
    generatedAt: new Date().toISOString(),
    datasetPath,
    datasetVersion: dataset.version,
    mode,
    baseURL,
    delayMilliseconds,
    resetHistory,
    selectedCases: selectedCases.length,
    summary,
    results,
  };
  const markdownPath = outputPath.replace(/\.json$/i, ".md");
  await fs.mkdir(path.dirname(outputPath), { recursive: true });
  await fs.writeFile(outputPath, `${JSON.stringify(report, null, 2)}\n`, "utf8");
  await fs.writeFile(markdownPath, markdownReport(report), "utf8");
  console.log(
    `Search ${summary.metrics.search.passed}/${summary.metrics.search.total}; `
    + `grounded chat ${summary.metrics.groundedChat.passed}/${summary.metrics.groundedChat.total}; `
    + `refusals ${summary.metrics.refusalChat.passed}/${summary.metrics.refusalChat.total}.`,
  );
  console.log(`Saved ${outputPath}`);
  console.log(`Saved ${markdownPath}`);
  if (!summary.passed) process.exitCode = 1;
}
