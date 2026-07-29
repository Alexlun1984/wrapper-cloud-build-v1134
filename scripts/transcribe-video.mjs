import { spawn } from "node:child_process";
import { promises as fs } from "node:fs";
import os from "node:os";
import path from "node:path";
import process from "node:process";
import { pipeline, env } from "@xenova/transformers";
import ffmpegPath from "ffmpeg-static";
import iconv from "iconv-lite";

const [inputPath, outputPath] = process.argv.slice(2);
if (!inputPath || !outputPath) {
  console.error("Usage: node scripts/transcribe-video.mjs <video> <output.json>");
  process.exit(2);
}

env.allowLocalModels = true;
env.useBrowserCache = false;

const temporaryDirectory = await fs.mkdtemp(path.join(os.tmpdir(), "wrapper-whisper-"));
const audioPath = path.join(temporaryDirectory, "audio.f32le");

function run(command, args) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, { stdio: ["ignore", "inherit", "inherit"] });
    child.once("error", reject);
    child.once("exit", (code) => code === 0 ? resolve() : reject(new Error(`${command} exited with ${code}`)));
  });
}

function repairWindowsMojibake(text) {
  if (!text.includes("РџСЂ") && !text.includes("Р’") && !text.includes("СЃ")) return text;
  return iconv.decode(iconv.encode(text, "windows-1251"), "utf8");
}

try {
  await run(ffmpegPath, [
    "-hide_banner", "-loglevel", "error", "-y", "-i", inputPath,
    "-vn", "-ac", "1", "-ar", "16000", "-f", "f32le", audioPath,
  ]);
  const audioBuffer = await fs.readFile(audioPath);
  const audio = new Float32Array(
    audioBuffer.buffer,
    audioBuffer.byteOffset,
    Math.floor(audioBuffer.byteLength / Float32Array.BYTES_PER_ELEMENT),
  );

  console.log("Loading Xenova/whisper-small...");
  const transcriber = await pipeline(
    "automatic-speech-recognition",
    "Xenova/whisper-small",
    { quantized: true },
  );
  console.log(`Transcribing ${Math.round(audio.length / 16000)} seconds...`);
  const result = await transcriber(audio, {
    language: "russian",
    task: "transcribe",
    chunk_length_s: 30,
    stride_length_s: 5,
    return_timestamps: true,
  });
  const payload = {
    model: "Xenova/whisper-small",
    sourceFile: path.basename(inputPath),
    generatedAt: new Date().toISOString(),
    text: repairWindowsMojibake(result.text).trim(),
    chunks: (result.chunks ?? []).map((chunk) => ({
      ...chunk,
      text: repairWindowsMojibake(chunk.text),
    })),
  };
  await fs.mkdir(path.dirname(path.resolve(outputPath)), { recursive: true });
  await fs.writeFile(outputPath, `${JSON.stringify(payload, null, 2)}\n`, "utf8");
  console.log(`Saved ${outputPath}`);
} finally {
  await fs.rm(temporaryDirectory, { recursive: true, force: true });
}
