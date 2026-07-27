import Link from "next/link";
import { notFound } from "next/navigation";
import { Icon } from "@/components/Icons";
import { learningSource } from "@/lib/learningContent";
import { getLearningMaterial, learningMaterials } from "@/lib/learningMaterials";

const materialTypeLabels = {
  video_summary: "Видео",
  ocr_document: "Документ (OCR)",
  checklist: "Практика",
  text: "Текст",
};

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
        <span>{material.title}</span>
      </div>

      <header className="learning-detail-header material-detail-header">
        <div>
          <span className="eyebrow">{material.category} · {material.courseTitle}</span>
          <h1>{material.title}</h1>
          <p>{material.summary}</p>
          <div className="material-detail-badges">
            <span>{materialTypeLabels[material.materialType] ?? "Материал"}</span>
            <span>{material.estimatedMinutes} мин</span>
            {material.required && <span>Обязательный</span>}
            <span>{material.reviewStatus === "reviewed" ? "Проверено" : "Черновик"}</span>
          </div>
        </div>
        <div className="learning-source-card">
          <span>Источник</span>
          <strong>{learningSource.system}</strong>
        </div>
      </header>

      <div className="learning-detail-layout">
        <article className="learning-content">
          <section className="learning-section panel">
            <div className="learning-section-heading">
              <span>01</span>
              <h2>Содержание</h2>
            </div>
            <ul className="learning-list">
              {material.content.map((item) => <li key={item}>{item}</li>)}
            </ul>
            {material.sourceUrl && (
              <a className="material-source-link" href={material.sourceUrl} target="_blank" rel="noreferrer">
                Открыть в личном кабинете Unicraft <Icon name="arrow" size={15} />
              </a>
            )}
          </section>
        </article>

        <aside className="learning-aside">
          <section className="panel compact-panel">
            <span className="eyebrow">Связанный раздел</span>
            <h2>{material.courseTitle}</h2>
            <p className="material-aside-copy">Откройте весь раздел, чтобы увидеть контекст и правила применения.</p>
            <Link className="employee-learning-link" href={`/learning/${material.courseSlug}`}>
              Открыть раздел <Icon name="arrow" size={15} />
            </Link>
          </section>
          <section className="learning-human-note">
            <Icon name="users" />
            <div>
              <strong>Ознакомление не равно допуску</strong>
              <span>Просмотр материала не меняет коэффициент и не заменяет решение мастера или HR.</span>
            </div>
          </section>
        </aside>
      </div>
    </main>
  );
}
