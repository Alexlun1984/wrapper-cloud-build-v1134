import { promises as fs } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import process from "node:process";
import { unicraftMediaFiles } from "../frontend/lib/unicraftMediaCatalog.js";
import { transcribeVideo } from "./whisper-small.mjs";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const videosRoot = process.env.UNICRAFT_VIDEO_ROOT || "D:\\Видео\\Unicraft VinylStudio";
const transcriptsRoot = path.join(root, "docs", "learning-source", "unicraft", "2026-07-29", "transcripts");
const statusPath = path.join(root, ".cache", "transcribe-unicraft-status.json");
const maxAttempts = 2;

async function readStatus() {
  try {
    return JSON.parse(await fs.readFile(statusPath, "utf8"));
  } catch {
    return { startedAt: new Date().toISOString(), completed: [], failed: [] };
  }
}

async function saveStatus(status, current = null) {
  await fs.mkdir(path.dirname(statusPath), { recursive: true });
  await fs.writeFile(statusPath, `${JSON.stringify({
    ...status,
    current,
    updatedAt: new Date().toISOString(),
    total: unicraftMediaFiles.length,
  }, null, 2)}\n`, "utf8");
}

async function validTranscript(outputPath, materialId) {
  try {
    const payload = JSON.parse(await fs.readFile(outputPath, "utf8"));
    return payload.materialId === materialId
      && payload.model === "Xenova/whisper-small"
      && typeof payload.text === "string"
      && Array.isArray(payload.chunks);
  } catch {
    return false;
  }
}

await fs.mkdir(transcriptsRoot, { recursive: true });
const status = await readStatus();
const completed = new Set(status.completed);
status.failed = Array.isArray(status.failed) ? status.failed : [];

for (const [index, media] of unicraftMediaFiles.entries()) {
  const inputPath = path.join(videosRoot, media.relativePath);
  const outputPath = path.join(transcriptsRoot, `${media.materialId}.json`);
  if (await validTranscript(outputPath, media.materialId)) {
    completed.add(media.materialId);
    continue;
  }
  await fs.access(inputPath);
  let lastError;
  for (let attempt = 1; attempt <= maxAttempts; attempt += 1) {
    const current = {
      index: index + 1,
      materialId: media.materialId,
      title: media.lessonTitle,
      durationSeconds: media.durationSeconds,
      attempt,
    };
    console.log(`\n[${index + 1}/${unicraftMediaFiles.length}] ${media.lessonTitle} (${media.materialId}), attempt ${attempt}`);
    await saveStatus({ ...status, completed: [...completed] }, current);
    try {
      await transcribeVideo({
        inputPath,
        outputPath,
        materialId: media.materialId,
        sourceRelativePath: media.relativePath,
      });
      if (!await validTranscript(outputPath, media.materialId)) throw new Error("worker produced an invalid transcript");
      completed.add(media.materialId);
      status.failed = status.failed.filter((item) => item.materialId !== media.materialId);
      lastError = null;
      break;
    } catch (error) {
      lastError = error;
      console.error(`Failed: ${error.message}`);
    }
  }
  if (lastError) {
    status.failed = status.failed.filter((item) => item.materialId !== media.materialId);
    status.failed.push({ materialId: media.materialId, error: lastError.message });
  }
  await saveStatus({ ...status, completed: [...completed] });
}

await saveStatus({ ...status, completed: [...completed], finishedAt: new Date().toISOString() });
if (status.failed.length === 0 && completed.size === unicraftMediaFiles.length) {
  await import(`./build-unicraft-text-content.mjs?completed=${Date.now()}`);
  console.log("Generated backend and frontend material content from all transcripts.");
}
console.log(`Finished: ${completed.size}/${unicraftMediaFiles.length}; failed: ${status.failed.length}`);
if (status.failed.length > 0 || completed.size !== unicraftMediaFiles.length) {
  process.exitCode = 1;
}
