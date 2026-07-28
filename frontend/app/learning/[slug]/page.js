import Link from "next/link";
import { notFound } from "next/navigation";
import { Icon } from "@/components/Icons";
import { LearningCompletionPanel } from "@/components/LearningCompletionPanel";
import { LearningTestAttemptPanel } from "@/components/LearningTestAttemptPanel";
import { learningMaterials, learningMaterialHref } from "@/lib/learningMaterials";
import {
  getLearningCourse,
  formatLearningCoefficient,
  learningCourses,
  qualificationLevels,
  qualityMarks,
} from "@/lib/learningContent";

export function generateStaticParams() {
  return learningCourses.map((course) => ({ slug: course.slug }));
}

export async function generateMetadata({ params }) {
  const { slug } = await params;
  const course = getLearningCourse(slug);
  return { title: course ? `${course.title} — обучение` : "Материал не найден" };
}

export default async function LearningCoursePage({ params }) {
  const { slug } = await params;
  const course = getLearningCourse(slug);
  if (!course) notFound();

  const showQualifications = course.slug === "qualification-and-mentoring";
  const showQualityScale = course.slug === "quality-standards";
  const courseMaterials = learningMaterials.filter((material) => material.courseId === course.id && material.status === "active").sort((a, b) => a.position - b.position);

  return (
    <main className="page learning-page">
      <div className="breadcrumb">
        <Link href="/learning">Обучение</Link><Icon name="chevron" size={14} /><span>{course.title}</span>
      </div>

      <header className="learning-detail-header">
        <div>
          <span className="eyebrow">{course.category}</span>
          <h1>{course.title}</h1>
          <p>{course.summary}</p>
        </div>
      </header>
      <LearningCompletionPanel courseSlug={course.slug} />
      <div id="course-test">
        <LearningTestAttemptPanel courseId={course.id} />
      </div>

      <div className="learning-detail-layout learning-detail-layout-wide">
        <article className="learning-content">
          <section className="learning-section panel course-materials-section">
            <div className="learning-section-heading">
              <span>▶</span>
              <div><h2>Материалы курса</h2><p>Откройте материал, чтобы изучить полное содержание.</p></div>
            </div>
            {courseMaterials.length > 0 ? (
              <div className="course-materials-list">
                {courseMaterials.map((material) => (
                  <article className="course-material-row" key={material.id}>
                    <div className="course-material-index">{String(material.position).padStart(2, "0")}</div>
                    <div className="course-material-main">
                      <h3>{material.title}</h3>
                      <p>{material.summary}</p>
                    </div>
                    <div className="course-material-meta">
                      <span>{material.materialType === "video_summary" ? "Видео" : material.materialType === "ocr_document" ? "Документ" : "Материал"} · {material.estimatedMinutes} мин</span>
                      <Link className="button button-secondary" href={learningMaterialHref(material)}>Открыть <Icon name="arrow" size={14} /></Link>
                    </div>
                  </article>
                ))}
              </div>
            ) : <div className="empty-inline"><strong>Материалы готовятся</strong><span>Содержание курса скоро появится.</span></div>}
          </section>


          {showQualifications && (
            <section className="learning-section panel">
              <div className="learning-section-heading"><span>↗</span><h2>Матрица квалификаций</h2></div>
              <div className="coefficient-grid">
                {qualificationLevels.map((level) => (
                  <div className="coefficient-level" key={level.coefficient}>
                    <strong>{formatLearningCoefficient(level.coefficient)}</strong>
                    <div>
                      <h3>{level.title}</h3>
                      <p><b>Антигравий:</b> {level.antiGravel}</p>
                      <p><b>Винил:</b> {level.vinyl}</p>
                      <p><b>Подтверждение:</b> {level.evidence}</p>
                      <small>{level.development}</small>
                    </div>
                  </div>
                ))}
              </div>
            </section>
          )}

          {showQualityScale && (
            <section className="learning-section panel">
              <div className="learning-section-heading"><span>1–5</span><h2>Шкала экспертной оценки</h2></div>
              <div className="quality-scale">
                {qualityMarks.map((item) => (
                  <div className={`quality-scale-row quality-mark-${item.mark}`} key={item.mark}>
                    <strong>{item.mark}</strong>
                    <div><h3>{item.title}</h3><p>{item.description}</p></div>
                  </div>
                ))}
              </div>
              <p className="scale-separation">
                Оценка качества 1–5 описывает результат осмотра. Балл практической попытки
                в платформе остаётся отдельным значением 0–10.
              </p>
            </section>
          )}
        </article>

      </div>
    </main>
  );
}
