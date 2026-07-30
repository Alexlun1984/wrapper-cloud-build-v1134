import { promises as fs } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { normalizeTranscriptText } from "./whisper-small.mjs";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const transcriptsRoot = path.join(
  root,
  "docs",
  "learning-source",
  "unicraft",
  "2026-07-29",
  "transcripts",
);

let scanned = 0;
let changed = 0;
for (const file of (await fs.readdir(transcriptsRoot)).filter((name) => name.endsWith(".json")).sort()) {
  const filePath = path.join(transcriptsRoot, file);
  const payload = JSON.parse(await fs.readFile(filePath, "utf8"));
  scanned += 1;
  const normalizedText = normalizeTranscriptText(payload.text);
  const normalizedChunks = Array.isArray(payload.chunks)
    ? payload.chunks.map((chunk) => ({ ...chunk, text: normalizeTranscriptText(chunk.text) }))
    : [];
  const chunksChanged = JSON.stringify(normalizedChunks) !== JSON.stringify(payload.chunks ?? []);
  if (normalizedText === payload.text && !chunksChanged && payload.normalizationVersion === 1) continue;
  await fs.writeFile(filePath, `${JSON.stringify({
    ...payload,
    text: normalizedText,
    chunks: normalizedChunks,
    normalizationVersion: 1,
    normalizedAt: new Date().toISOString(),
  }, null, 2)}\n`, "utf8");
  changed += 1;
}

console.log(`Normalized ${changed}/${scanned} transcript files.`);
