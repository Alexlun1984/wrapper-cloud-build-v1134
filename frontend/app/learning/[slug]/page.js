import Link from "next/link";
import { notFound } from "next/navigation";
import { Icon } from "@/components/Icons";
import { LearningCompletionPanel } from "@/components/LearningCompletionPanel";
import {
  getLearningCourse,
  formatLearningCoefficient,
  learningCourses,
  learningSource,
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
        <div className="learning-source-card">
          <span>Источник</span>
          <strong>{learningSource.system}</strong>
          <small>ID: {course.sourceId}</small>
          <small>Извлечено: {learningSource.extractedAt}</small>
        </div>
      </header>
      <LearningCompletionPanel courseSlug={course.slug} />

      <div className="learning-detail-layout">
        <article className="learning-content">
          {course.sections.map((section, index) => (
            <section className="learning-section panel" key={section.title}>
              <div className="learning-section-heading">
                <span>{String(index + 1).padStart(2, "0")}</span>
                <h2>{section.title}</h2>
              </div>
              <ul className="learning-list">
                {section.items.map((item) => <li key={item}>{item}</li>)}
              </ul>
            </section>
          ))}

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

        <aside className="learning-aside">
          <section className="panel compact-panel">
            <span className="eyebrow">Для продукта</span>
            <h2>Правила внедрения</h2>
            <ul className="learning-rule-list">
              {course.productRules.map((rule) => <li key={rule}>{rule}</li>)}
            </ul>
          </section>
          <section className="learning-human-note">
            <Icon name="users" />
            <div>
              <strong>Решение остаётся у человека</strong>
              <span>Обучение даёт критерии и доказательства, но не меняет коэффициент и не назначает санкции автоматически.</span>
            </div>
          </section>
        </aside>
      </div>
    </main>
  );
}
