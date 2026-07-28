import { createReadStream } from "node:fs";
import { stat } from "node:fs/promises";
import path from "node:path";
import { Readable } from "node:stream";
import { unicraftMediaByMaterialId } from "@/lib/unicraftMediaCatalog";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

const defaultMediaRoot = process.platform === "win32"
  ? "D:\\Видео\\Unicraft VinylStudio"
  : path.resolve(process.cwd(), "../media/unicraft");

const contentTypes = {
  ".mkv": "video/x-matroska",
  ".mp4": "video/mp4",
  ".webm": "video/webm",
};

function resolveMediaPath(relativePath) {
  const parts = relativePath.split("/");
  if (!parts.length || parts.some((part) => !part || part === "." || part === "..")) return null;
  const root = process.env.UNICRAFT_MEDIA_ROOT || defaultMediaRoot;
  return path.join(/* turbopackIgnore: true */ root, ...parts);
}

function parseRange(rangeHeader, size) {
  const match = /^bytes=(\d*)-(\d*)$/.exec(rangeHeader || "");
  if (!match) return null;

  const start = match[1] ? Number(match[1]) : 0;
  const end = match[2] ? Number(match[2]) : size - 1;
  if (!Number.isSafeInteger(start) || !Number.isSafeInteger(end) || start < 0 || end < start || start >= size) {
    return null;
  }
  return { start, end: Math.min(end, size - 1) };
}

export async function GET(request, { params }) {
  const { id } = await params;
  const media = unicraftMediaByMaterialId.get(decodeURIComponent(id));
  if (!media) return new Response("Видео не найдено.", { status: 404 });

  const mediaPath = resolveMediaPath(media.relativePath);
  if (!mediaPath) return new Response("Недопустимый путь к видео.", { status: 400 });

  let fileStat;
  try {
    fileStat = await stat(mediaPath);
  } catch {
    return new Response("Локальный видеофайл недоступен.", { status: 404 });
  }

  const contentType = contentTypes[path.extname(mediaPath).toLowerCase()] || "application/octet-stream";
  const rangeHeader = request.headers.get("range");
  const range = rangeHeader ? parseRange(rangeHeader, fileStat.size) : null;

  if (rangeHeader && !range) {
    return new Response(null, {
      status: 416,
      headers: { "Content-Range": `bytes */${fileStat.size}` },
    });
  }

  const start = range?.start ?? 0;
  const end = range?.end ?? fileStat.size - 1;
  const stream = Readable.toWeb(createReadStream(mediaPath, { start, end }));
  const headers = {
    "Accept-Ranges": "bytes",
    "Cache-Control": "private, no-store",
    "Content-Length": String(end - start + 1),
    "Content-Type": contentType,
    "Content-Disposition": `inline; filename*=UTF-8''${encodeURIComponent(media.fileName)}`,
  };
  if (range) headers["Content-Range"] = `bytes ${start}-${end}/${fileStat.size}`;

  return new Response(stream, { status: range ? 206 : 200, headers });
}
