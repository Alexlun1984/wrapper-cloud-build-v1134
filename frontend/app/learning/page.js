import Link from "next/link";
import { Icon } from "@/components/Icons";
import { LearningCatalogClient } from "@/components/LearningCatalogClient";
import { LearningHubTabs } from "@/components/LearningHubTabs";
import { learningCourses, learningSource, getLearningStats } from "@/lib/learningContent";

export const metadata = { title: "Обучение — развитие оклейщика" };

export default function LearningPage() {
  const stats = getLearningStats();
  return (
    <main className="page learning-page learning-compact-page">
      <LearningHubTabs />
      <header className="page-header">
        <div><span className="eyebrow">База знаний</span><h1>Обучение</h1><p>{learningSource.program}. Выберите тему и переходите к материалу.</p></div>
        <div className="page-header-actions">
          <Link className="button button-secondary" href="/learning/materials"><Icon name="book" size={16} /> Все материалы</Link>
          <Link className="button button-secondary" href="/learning/videos"><Icon name="video" size={16} /> Видеоуроки</Link>
        </div>
      </header>
      <section className="panel learning-overview-strip" aria-label="Состав базы знаний">
        <div><span>Разделы</span><strong>{stats.courses}</strong><small>учебных тем</small></div>
        <div><span>Квалификация</span><strong>{stats.qualificationLevels}</strong><small>уровней</small></div>
        <div><span>Качество</span><strong>{stats.qualityCriteria}</strong><small>типов дефектов</small></div>
        <div><span>Безопасность</span><strong>{stats.safetySteps}</strong><small>шагов первой помощи</small></div>
        <div className="learning-overview-note"><Icon name="shield" size={17} /><span><strong>Проверено командой обучения</strong><small>Материалы готовы к работе</small></span></div>
      </section>
      <LearningCatalogClient courses={learningCourses} />
    </main>
  );
}
