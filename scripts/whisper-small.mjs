import { spawn } from "node:child_process";
import { promises as fs } from "node:fs";
import os from "node:os";
import path from "node:path";
import { pipeline, env } from "@xenova/transformers";
import ffmpegPath from "ffmpeg-static";
import iconv from "iconv-lite";

env.allowLocalModels = true;
env.useBrowserCache = false;

let transcriberPromise;

function run(command, args) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, { stdio: ["ignore", "inherit", "inherit"] });
    child.once("error", reject);
    child.once("exit", (code) => code === 0 ? resolve() : reject(new Error(`${command} exited with ${code}`)));
  });
}

function repairWindowsMojibake(text) {
  if (!text.includes("Р СџРЎР‚") && !text.includes("Р вЂ™") && !text.includes("РЎРѓ")) return text;
  return iconv.decode(iconv.encode(text, "windows-1251"), "utf8");
}

export function normalizeTranscriptText(value) {
  const text = repairWindowsMojibake(String(value ?? ""))
    .normalize("NFC")
    .replace(/[\u200B-\u200D\uFEFF]/gu, "")
    .replace(/\s+/gu, " ")
    .replace(/\s+([,.;:!?])/gu, "$1")
    .replace(/([.!?])(?=[А-ЯЁA-Z])/gu, "$1 ")
    .trim();
  if (!text) return "";

  const normalizedSentences = [];
  for (const sentence of text.split(/(?<=[.!?])\s+/u)) {
    const signature = sentence
      .toLocaleLowerCase("ru")
      .replace(/[^\p{L}\p{N}]+/gu, " ")
      .trim();
    const previous = normalizedSentences.at(-1);
    if (signature.length >= 24 && previous?.signature === signature) continue;
    normalizedSentences.push({ sentence, signature });
  }
  return normalizedSentences.map((item) => item.sentence).join(" ").trim();
}

async function getTranscriber() {
  if (!transcriberPromise) {
    console.log("Loading Xenova/whisper-small...");
    transcriberPromise = pipeline(
      "automatic-speech-recognition",
      "Xenova/whisper-small",
      { quantized: true },
    );
  }
  return transcriberPromise;
}

export async function transcribeVideo({
  inputPath,
  outputPath,
  materialId = "",
  sourceRelativePath = "",
}) {
  const temporaryDirectory = await fs.mkdtemp(path.join(os.tmpdir(), "wrapper-whisper-"));
  const audioPattern = path.join(temporaryDirectory, "audio-%04d.wav");
  try {
    await run(ffmpegPath, [
      "-hide_banner", "-loglevel", "error", "-y", "-i", inputPath,
      "-vn", "-ac", "1", "-ar", "16000", "-c:a", "pcm_s16le",
      "-f", "segment", "-segment_time", "900", "-reset_timestamps", "1",
      audioPattern,
    ]);
    const transcriber = await getTranscriber();
    const audioFiles = (await fs.readdir(temporaryDirectory))
      .filter((file) => file.endsWith(".wav"))
      .sort();
    const texts = [];
    const chunks = [];
    let offsetSeconds = 0;
    for (const [index, file] of audioFiles.entries()) {
      const rawAudioPath = path.join(temporaryDirectory, `segment-${index}.f32le`);
      await run(ffmpegPath, [
        "-hide_banner", "-loglevel", "error", "-y",
        "-i", path.join(temporaryDirectory, file),
        "-f", "f32le", rawAudioPath,
      ]);
      const audioBuffer = await fs.readFile(rawAudioPath);
      const audio = new Float32Array(
        audioBuffer.buffer,
        audioBuffer.byteOffset,
        Math.floor(audioBuffer.byteLength / Float32Array.BYTES_PER_ELEMENT),
      );
      const segmentSeconds = audio.length / 16000;
      console.log(`Transcribing segment ${index + 1}/${audioFiles.length} (${Math.round(segmentSeconds)} seconds)...`);
      let result;
      try {
        result = await transcriber(audio, {
          language: "russian",
          task: "transcribe",
          chunk_length_s: 30,
          stride_length_s: 5,
          return_timestamps: true,
        });
      } catch (error) {
        if (/token_ids must be a non-empty array/i.test(error?.message ?? "")) {
          console.log(`Skipping segment ${index + 1}: no recognizable speech.`);
          offsetSeconds += segmentSeconds;
          await fs.rm(rawAudioPath, { force: true });
          continue;
        }
        throw error;
      }
      const repairedText = normalizeTranscriptText(result.text);
      if (repairedText) texts.push(repairedText);
      for (const chunk of result.chunks ?? []) {
        const timestamp = Array.isArray(chunk.timestamp)
          ? chunk.timestamp.map((value) => typeof value === "number" ? value + offsetSeconds : value)
          : chunk.timestamp;
        chunks.push({ ...chunk, timestamp, text: normalizeTranscriptText(chunk.text) });
      }
      offsetSeconds += segmentSeconds;
      await fs.rm(rawAudioPath, { force: true });
    }
    const payload = {
      model: "Xenova/whisper-small",
      materialId: materialId || undefined,
      sourceFile: path.basename(inputPath),
      sourceRelativePath: sourceRelativePath || undefined,
      durationSeconds: Math.round(offsetSeconds),
      generatedAt: new Date().toISOString(),
      text: normalizeTranscriptText(texts.join(" ")),
      chunks,
      normalizationVersion: 1,
    };
    await fs.mkdir(path.dirname(path.resolve(outputPath)), { recursive: true });
    await fs.writeFile(outputPath, `${JSON.stringify(payload, null, 2)}\n`, "utf8");
    console.log(`Saved ${outputPath}`);
    return payload;
  } finally {
    await fs.rm(temporaryDirectory, { recursive: true, force: true });
  }
}
