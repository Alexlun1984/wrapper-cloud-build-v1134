import { spawn } from "node:child_process";
import { promises as fs } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const statusPath = path.join(root, ".cache", "finalize-unicraft-status.json");
const queueStatusPath = path.join(root, ".cache", "transcribe-unicraft-status.json");
const waitPidIndex = process.argv.indexOf("--wait-pid");
const waitPid = waitPidIndex >= 0 ? Number(process.argv[waitPidIndex + 1]) : 0;
const goCommand = process.env.GO_EXE || "go";
const activeProjectRoot = process.env.ACTIVE_PROJECT_ROOT;

if (activeProjectRoot && !process.env.VOYAGE_API_KEY) {
  try {
    process.loadEnvFile(path.join(activeProjectRoot, ".env"));
  } catch (error) {
    if (error?.code !== "ENOENT") throw error;
  }
}

function processIsRunning(pid) {
  if (!Number.isInteger(pid) || pid <= 0) return false;
  try {
    process.kill(pid, 0);
    return true;
  } catch {
    return false;
  }
}

function delay(milliseconds) {
  return new Promise((resolve) => setTimeout(resolve, milliseconds));
}

async function saveStatus(step, extra = {}) {
  await fs.mkdir(path.dirname(statusPath), { recursive: true });
  await fs.writeFile(statusPath, `${JSON.stringify({
    step,
    updatedAt: new Date().toISOString(),
    ...extra,
  }, null, 2)}\n`, "utf8");
}

function run(command, args, cwd) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, { cwd, stdio: "inherit", windowsHide: true });
    child.once("error", reject);
    child.once("exit", (code) => {
      if (code === 0) resolve();
      else reject(new Error(`${command} ${args.join(" ")} exited with ${code}`));
    });
  });
}

function runNpm(args, cwd) {
  if (process.platform !== "win32") return run("npm", args, cwd);
  return run(process.env.ComSpec || "cmd.exe", ["/d", "/s", "/c", "npm.cmd", ...args], cwd);
}

async function copyGeneratedFile(sourcePath, targetPath) {
  await fs.mkdir(path.dirname(targetPath), { recursive: true });
  await fs.copyFile(sourcePath, targetPath);
}

async function queueComplete() {
  try {
    const status = JSON.parse(await fs.readFile(queueStatusPath, "utf8"));
    return status.completed?.length === status.total && status.failed?.length === 0;
  } catch {
    return false;
  }
}

try {
  if (waitPid > 0) {
    await saveStatus("waiting_for_transcription", { waitPid });
    while (processIsRunning(waitPid)) {
      await delay(30_000);
      await saveStatus("waiting_for_transcription", { waitPid });
    }
  }

  for (let pass = 1; pass <= 2 && !await queueComplete(); pass += 1) {
    await saveStatus("retrying_transcription", { pass });
    try {
      await run(process.execPath, [path.join(root, "scripts", "transcribe-unicraft-videos.mjs")], root);
    } catch (error) {
      if (pass === 2) throw error;
      await saveStatus("transcription_retry_needed", {
        pass,
        error: error?.message ?? String(error),
      });
    }
  }
  if (!await queueComplete()) throw new Error("transcription queue still contains failed or missing videos");

  await saveStatus("normalizing_transcripts");
  await run(process.execPath, [path.join(root, "scripts", "normalize-unicraft-transcripts.mjs")], root);

  await saveStatus("auditing_transcripts");
  await run(process.execPath, [path.join(root, "scripts", "audit-unicraft-transcripts.mjs")], root);

  await saveStatus("building_material_content");
  await run(process.execPath, [path.join(root, "scripts", "build-unicraft-text-content.mjs")], root);

  await saveStatus("testing_frontend");
  await runNpm(["test"], path.join(root, "frontend"));
  await runNpm(["run", "build"], path.join(root, "frontend"));

  await saveStatus("testing_backend");
  await run(goCommand, ["test", "./..."], path.join(root, "backend"));
  await run(goCommand, ["run", "./cmd/audit-materials"], path.join(root, "backend"));

  if (process.env.VOYAGE_API_KEY) {
    await saveStatus("rebuilding_voyage_index");
    await run(goCommand, ["run", "./cmd/embed-materials"], path.join(root, "backend"));
    if (activeProjectRoot) {
      await saveStatus("syncing_active_project");
      await copyGeneratedFile(
        path.join(root, "frontend", "lib", "unicraftTranscriptContent.js"),
        path.join(activeProjectRoot, "frontend", "lib", "unicraftTranscriptContent.js"),
      );
      await copyGeneratedFile(
        path.join(root, "backend", "internal", "fixture", "unicraft_text_content_seed.go"),
        path.join(activeProjectRoot, "backend", "internal", "fixture", "unicraft_text_content_seed.go"),
      );
      await copyGeneratedFile(
        path.join(root, "data", "embeddings", "materials.json"),
        path.join(activeProjectRoot, "data", "embeddings", "materials.json"),
      );
    }
    await saveStatus("complete", {
      embeddings: "voyage",
      activeProjectSynced: Boolean(activeProjectRoot),
      backendRestartRequired: Boolean(activeProjectRoot),
    });
  } else {
    await saveStatus("awaiting_voyage_api_key", {
      embeddings: "not_rebuilt",
      message: "Run this script again with VOYAGE_API_KEY to rebuild the Voyage index.",
    });
  }
} catch (error) {
  await saveStatus("failed", { error: error?.message ?? String(error) });
  console.error(error);
  process.exitCode = 1;
}
