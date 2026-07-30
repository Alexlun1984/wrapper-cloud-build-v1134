import Link from "next/link";
import { notFound } from "next/navigation";
import { Icon } from "@/components/Icons";
import { LearningMaterialDetailView } from "@/components/LearningMaterialDetailView";
import { developmentRepository } from "@/lib/api/repository";
import { withResolvedMedia } from "@/lib/learningMaterialMedia";
import { getLearningMaterial as getStaticMaterial } from "@/lib/learningMaterials";

export const dynamic = "force-dynamic";

async function loadMaterial(rawId) {
  const id = decodeURIComponent(rawId);
  try {
    const response = await developmentRepository.getLearningMaterial(id);
    return withResolvedMedia(response.data);
  } catch {
    // fall through
  }
  const staticItem = getStaticMaterial(id);
  if (staticItem) return withResolvedMedia(staticItem);
  if (!id.startsWith("UNICRAFT-")) {
    try {
      const response = await developmentRepository.getLearningMaterial(`UNICRAFT-${id.toUpperCase()}`);
      return withResolvedMedia(response.data);
    } catch {
      return null;
    }
  }
  return null;
}

export async function generateMetadata({ params }) {
  const { id } = await params;
  const material = await loadMaterial(id);
  return { title: material ? `${material.title} — учебный материал` : "Материал не найден" };
}

export default async function LearningMaterialPage({ params }) {
  const { id } = await params;
  const material = await loadMaterial(id);
  if (!material) notFound();

  return (
    <main className="page learning-page">
      <div className="breadcrumb">
        <Link href="/learning">Обучение</Link>
        <Icon name="chevron" size={14} />
        <Link href="/learning/materials">Материалы</Link>
        <Icon name="chevron" size={14} />
        <span className="breadcrumb-current" title={material.title}>{material.title}</span>
      </div>

      <LearningMaterialDetailView material={material} />

      {material.courseSlug ? (
        <div style={{ marginTop: 12 }}>
          <section className="panel compact-panel">
            <span className="eyebrow">Связанный раздел</span>
            <h2>{material.courseTitle}</h2>
            <p className="material-aside-copy">Откройте весь раздел, чтобы увидеть контекст и правила применения.</p>
            <Link className="employee-learning-link" href={`/learning/${material.courseSlug}`}>
              Открыть раздел <Icon name="arrow" size={15} />
            </Link>
          </section>
        </div>
      ) : null}
    </main>
  );
}
