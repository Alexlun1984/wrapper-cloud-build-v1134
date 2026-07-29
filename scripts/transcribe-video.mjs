import process from "node:process";
import { transcribeVideo } from "./whisper-small.mjs";

const [inputPath, outputPath, materialId = "", sourceRelativePath = ""] = process.argv.slice(2);
if (!inputPath || !outputPath) {
  console.error("Usage: node scripts/transcribe-video.mjs <video> <output.json> [material-id] [relative-path]");
  process.exit(2);
}

await transcribeVideo({ inputPath, outputPath, materialId, sourceRelativePath });
