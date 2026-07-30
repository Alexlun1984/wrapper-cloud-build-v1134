import { promises as fs } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const transcriptsRoot = path.join(
  root,
  "docs",
  "learning-source",
  "unicraft",
  "2026-07-29",
  "transcripts",
);
const outputArgumentIndex = process.argv.indexOf("--out");
const outputPath = outputArgumentIndex >= 0
  ? path.resolve(process.argv[outputArgumentIndex + 1])
  : path.join(root, ".cache", "unicraft-transcript-audit.json");

function words(text) {
  return String(text ?? "").match(/[\p{L}\p{N}]+/gu) ?? [];
}

function repeatedPhraseWarnings(text) {
  const tokens = words(text).map((word) => word.toLocaleLowerCase("ru"));
  const occurrences = new Map();
  for (let index = 0; index <= tokens.length - 7; index += 1) {
    const phrase = tokens.slice(index, index + 7).join(" ");
    occurrences.set(phrase, (occurrences.get(phrase) ?? 0) + 1);
  }
  return [...occurrences.entries()]
    .filter(([, count]) => count >= 3)
    .sort((left, right) => right[1] - left[1])
    .slice(0, 3)
    .map(([phrase, count]) => ({ phrase, count }));
}

const files = (await fs.readdir(transcriptsRoot)).filter((name) => name.endsWith(".json")).sort();
const items = [];
for (const file of files) {
  const payload = JSON.parse(await fs.readFile(path.join(transcriptsRoot, file), "utf8"));
  const text = String(payload.text ?? "").trim();
  const wordCount = words(text).length;
  const minutes = Math.max(Number(payload.durationSeconds ?? 0) / 60, 0.01);
  const letters = text.match(/\p{L}/gu) ?? [];
  const cyrillic = text.match(/[А-ЯЁа-яё]/gu) ?? [];
  const wordsPerMinute = wordCount / minutes;
  const repeatedPhrases = repeatedPhraseWarnings(text);
  const warnings = [];
  if (wordCount === 0) warnings.push("empty_text");
  if (!Array.isArray(payload.chunks) || payload.chunks.length === 0) warnings.push("empty_chunks");
  if (wordsPerMinute < 40) warnings.push("low_words_per_minute");
  if (wordsPerMinute > 220) warnings.push("high_words_per_minute");
  if (letters.length > 0 && cyrillic.length / letters.length < 0.65) warnings.push("low_cyrillic_ratio");
  if (text.includes("\uFFFD")) warnings.push("replacement_character");
  if (/[РС][ЂЃ‚ѓ„…†‡€‰Љ‹ЊЌЋЏђ“”•–—™љ›њќћџ]/u.test(text)) warnings.push("possible_mojibake");
  if (repeatedPhrases.length > 0) warnings.push("repeated_phrase");
  items.push({
    materialId: payload.materialId,
    sourceFile: payload.sourceFile,
    durationSeconds: payload.durationSeconds,
    words: wordCount,
    wordsPerMinute: Number(wordsPerMinute.toFixed(1)),
    chunks: Array.isArray(payload.chunks) ? payload.chunks.length : 0,
    cyrillicRatio: letters.length ? Number((cyrillic.length / letters.length).toFixed(3)) : 0,
    repeatedPhrases,
    warnings,
  });
}

const critical = items.filter((item) => item.warnings.includes("empty_text") || item.warnings.includes("empty_chunks"));
const warned = items.filter((item) => item.warnings.length > 0);
const averageWordsPerMinute = items.length
  ? items.reduce((sum, item) => sum + item.wordsPerMinute, 0) / items.length
  : 0;
const report = {
  generatedAt: new Date().toISOString(),
  transcripts: items.length,
  critical: critical.length,
  warned: warned.length,
  averageWordsPerMinute: Number(averageWordsPerMinute.toFixed(1)),
  items,
};

await fs.mkdir(path.dirname(outputPath), { recursive: true });
await fs.writeFile(outputPath, `${JSON.stringify(report, null, 2)}\n`, "utf8");
console.log(
  `Audited ${report.transcripts} transcripts: ${report.critical} critical, `
  + `${report.warned} with warnings, average ${report.averageWordsPerMinute} words/min.`,
);
console.log(`Saved ${outputPath}`);
if (critical.length > 0) process.exitCode = 1;
