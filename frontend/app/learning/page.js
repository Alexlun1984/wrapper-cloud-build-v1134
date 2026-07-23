import Link from "next/link";
import { Icon } from "@/components/Icons";
import {
  learningContentVersion,
  learningCourses,
  learningSource,
  getLearningStats,
} from "@/lib/learningContent";

export const metadata = {
  title: "Обучение — развитие оклейщика",
};

export default function LearningPage() {
  const stats = getLearningStats();

  return (
    <main className="page learning-page">
      <header className="page-header">
        <div>
          <span className="eyebrow">База знаний · {learningContentVersion}</span>
          <h1>Обучение</h1>
          <p>Структурированные материалы, стандарты и правила развития специалиста.</p>
        </div>
        <span className="learning-source-badge">OCR + материалы LMS</span>
      </header>

      <section className="learning-hero panel">
        <div>
          <span className="eyebrow">Учебная программа</span>
          <h2>{learningSource.program}</h2>
          <p>
            Конспекты подготовлены по материалам {learningSource.system}. Источник, версия и
            дата извлечения сохранены, чтобы последующие изменения можно было проверять.
          </p>
        </div>
        <div className="learning-hero-mark" aria-hidden="true">
          <Icon name="book" size={44} />
        </div>
      </section>

      <section className="learning-stats" aria-label="Состав базы знаний">
        <div><strong>{stats.courses}</strong><span>разделов</span></div>
        <div><strong>{stats.qualificationLevels}</strong><span>уровней квалификации</span></div>
        <div><strong>{stats.qualityCriteria}</strong><span>типов дефектов</span></div>
        <div><strong>{stats.safetySteps}</strong><span>шагов первой помощи</span></div>
      </section>

      <section className="learning-grid" aria-label="Учебные разделы">
        {learningCourses.map((course, index) => (
          <Link className="learning-card panel" href={`/learning/${course.slug}`} key={course.id}>
            <div className="learning-card-top">
              <span className="learning-card-number">{String(index + 1).padStart(2, "0")}</span>
              <span className="learning-ready">Материал готов</span>
            </div>
            <span className="eyebrow">{course.category}</span>
            <h2>{course.title}</h2>
            <p>{course.summary}</p>
            <div className="learning-tags">
              {course.tags.map((tag) => <span key={tag}>{tag}</span>)}
            </div>
            <span className="learning-card-link">Открыть раздел <Icon name="arrow" size={16} /></span>
          </Link>
        ))}
      </section>

      <section className="learning-notice">
        <Icon name="alert" />
        <div>
          <strong>Контент не принимает решения за мастера, HR или специалиста по охране труда</strong>
          <span>{learningSource.notice}</span>
        </div>
      </section>
    </main>
  );
}

