import Link from "next/link";
import { notFound } from "next/navigation";
import { Icon } from "@/components/Icons";
import { getLearningMaterial, learningMaterials } from "@/lib/learningMaterials";

export function generateStaticParams() {
  return learningMaterials.map((material) => ({ id: material.id }));
}

export async function generateMetadata({ params }) {
  const { id } = await params;
  const material = getLearningMaterial(decodeURIComponent(id));
  return { title: material ? `${material.title} — учебный материал` : "Материал не найден" };
}

export default async function LearningMaterialPage({ params }) {
  const { id } = await params;
  const material = getLearningMaterial(decodeURIComponent(id));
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

      <header className="learning-detail-header material-detail-header">
        <div>
          <span className="eyebrow">
            {material.category === material.courseTitle
              ? material.category
              : `${material.category} · ${material.courseTitle}`}
          </span>
          <h1>{material.title}</h1>
          <p>{material.summary}</p>
        </div>
      </header>

      <div className="learning-detail-layout learning-detail-layout-wide">
        <article className="learning-content">
          {material.materialType === "video_summary" && material.media && (
            <section className="learning-section panel">
              <div className="learning-section-heading">
                <span>▶</span>
                <h2>Видеоурок</h2>
              </div>
              <video
                className="learning-video"
                controls
                preload="metadata"
                src={material.media.href}
              >
                Ваш браузер не поддерживает воспроизведение видео.
              </video>
            </section>
          )}
          <section className="learning-section panel">
            <div className="learning-section-heading">
              <span>01</span>
              <h2>Содержание</h2>
            </div>
            {material.documentSections ? (
              <div className="learning-document">
                {material.documentSections.map((section) => (
                  <section key={section.heading}>
                    <h3>{section.heading}</h3>
                    {section.paragraphs.map((paragraph) => <p key={paragraph}>{paragraph}</p>)}
                  </section>
                ))}
              </div>
            ) : material.materialType === "ocr_document" ? (
              <div className="learning-document">
                {material.content.map((item) => <p key={item}>{item}</p>)}
              </div>
            ) : (
              <ul className="learning-list">
                {material.content.map((item) => <li key={item}>{item}</li>)}
              </ul>
            )}
          </section>
        </article>
      </div>
    </main>
  );
}
