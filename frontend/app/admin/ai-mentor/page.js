import { AIMentorAdminStatusClient } from "@/components/AIMentorAdminStatusClient";
import { developmentRepository } from "@/lib/api/repository";
import { readFile } from "node:fs/promises";
import path from "node:path";

export const dynamic = "force-dynamic";

export const metadata = {
  title: "Состояние AI-наставника",
};

async function readJSON(filePath) {
  try {
    return JSON.parse(await readFile(filePath, "utf8"));
  } catch {
    return null;
  }
}

function transcriptionStatus(payload) {
  if (!payload) return null;
  const completed = Array.isArray(payload.completed) ? payload.completed.length : 0;
  const failures = Array.isArray(payload.failed) ? payload.failed : [];
  const total = Number(payload.total ?? 0);
  let state = "pending";
  if (total > 0 && completed === total && failures.length === 0) state = "complete";
  else if (payload.current) state = "running";
  else if (failures.length > 0) state = "attention";
  return {
    available: true,
    state,
    completed,
    failed: failures.length,
    total,
    progressPercent: total ? completed / total * 100 : 0,
    current: payload.current ?? null,
    failures,
    updatedAt: payload.updatedAt ?? "",
    finishedAt: payload.finishedAt ?? "",
  };
}

function evaluationStatus(payload) {
  if (!payload?.summary?.metrics) return null;
  return {
    available: true,
    passed: Boolean(payload.summary.passed),
    generatedAt: payload.generatedAt ?? "",
    datasetVersion: payload.datasetVersion ?? "",
    mode: payload.mode ?? "",
    search: payload.summary.metrics.search ?? { passed: 0, total: 0 },
    groundedChat: payload.summary.metrics.groundedChat ?? { passed: 0, total: 0 },
    refusalChat: payload.summary.metrics.refusalChat ?? { passed: 0, total: 0 },
  };
}

async function enrichWithOperationalFiles(status) {
  const projectRoot = path.resolve(process.cwd(), "..");
  const transcriptionPath = process.env.TRANSCRIPTION_STATUS_PATH
    || path.join(projectRoot, ".cache", "transcribe-unicraft-status.json");
  const evaluationPath = process.env.AI_EVALUATION_REPORT_PATH
    || path.join(projectRoot, ".cache", "ai-mentor-regression-report.json");
  const [transcriptionPayload, evaluationPayload] = await Promise.all([
    readJSON(transcriptionPath),
    readJSON(evaluationPath),
  ]);
  const transcription = transcriptionStatus(transcriptionPayload) ?? status.transcription;
  const evaluation = evaluationStatus(evaluationPayload) ?? status.evaluation;
  return {
    ...status,
    releaseReady: Boolean(
      status.runtime?.ready
      && transcription?.state === "complete"
      && evaluation?.available
      && evaluation?.passed
    ),
    transcription,
    evaluation,
  };
}

export default async function AIMentorAdminStatusPage() {
  try {
    const response = await developmentRepository.getAIMentorAdminStatus();
    const status = await enrichWithOperationalFiles(response.data);
    return <AIMentorAdminStatusClient initialStatus={status} />;
  } catch (error) {
    return (
      <AIMentorAdminStatusClient
        initialStatus={null}
        initialError={error?.message ?? "Не удалось получить состояние AI-наставника."}
      />
    );
  }
}
