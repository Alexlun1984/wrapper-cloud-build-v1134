import { unicraftMediaByMaterialId } from "./unicraftMediaCatalog.js";
import { getCachedFeatureFlags } from "./featureFlags.js";

const apiBase = () => (process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1").replace(/\/$/, "");

/** Extract Unicraft UUID from API material id / source key for static media fallback. */
export function unicraftUuidFromMaterial(material) {
  if (!material) return "";
  const fromKey = String(material.sourceMaterialKey || "").split(":").pop() || "";
  if (/^[0-9a-f-]{36}$/i.test(fromKey)) return fromKey.toLowerCase();
  const id = String(material.id || "");
  const match = id.match(/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})$/i);
  return match ? match[1].toLowerCase() : "";
}

export function resolveMaterialMedia(material) {
  if (!material) return null;
  if (material.mediaRelativePath) {
    return {
      href: `${apiBase()}/learning-materials/${encodeURIComponent(material.id)}/media`,
      fileName: material.mediaFileName || "video",
      sizeBytes: material.mediaSizeBytes || 0,
      durationSeconds: material.mediaDurationSeconds ?? null,
      source: "upload",
    };
  }
  if (getCachedFeatureFlags().unicraftCatalog === false) return null;
  const uuid = unicraftUuidFromMaterial(material);
  const media = uuid ? unicraftMediaByMaterialId.get(uuid) : null;
  if (!media) return null;
  return {
    href: `/api/learning/media/${encodeURIComponent(uuid)}`,
    fileName: media.fileName,
    sizeBytes: media.sizeBytes,
    durationSeconds: media.durationSeconds,
    source: "unicraft",
  };
}

export function withResolvedMedia(material) {
  if (!material) return material;
  const media = resolveMaterialMedia(material);
  return media ? { ...material, media } : { ...material, media: null };
}
