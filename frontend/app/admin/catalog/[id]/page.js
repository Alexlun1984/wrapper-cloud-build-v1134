import { LearningMaterialEditorClient } from "@/components/LearningMaterialEditorClient";
import { developmentRepository } from "@/lib/api/repository";
import { withResolvedMedia } from "@/lib/learningMaterialMedia";
import { notFound } from "next/navigation";

export const dynamic = "force-dynamic";

export default async function AdminMaterialEditorPage({ params }) {
  const { id } = await params;
  let material;
  try {
    const response = await developmentRepository.getLearningMaterial(decodeURIComponent(id));
    material = withResolvedMedia(response.data);
  } catch {
    notFound();
  }
  if (!material) notFound();
  return <LearningMaterialEditorClient initialMaterial={material} />;
}
