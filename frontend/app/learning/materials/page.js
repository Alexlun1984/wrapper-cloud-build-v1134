import Link from "next/link";
import { Icon } from "@/components/Icons";
import { LearningMaterialListClient } from "@/components/LearningMaterialListClient";
import { learningMaterials } from "@/lib/learningMaterials";

export const metadata = {
  title: "Учебные материалы — развитие оклейщика",
};

export default function LearningMaterialsPage() {
  return (
    <main className="page learning-page">
      <div className="breadcrumb">
        <Link href="/learning">Обучение</Link>
        <Icon name="chevron" size={14} />
        <span>Материалы</span>
      </div>

      <header className="page-header">
        <div>
          <span className="eyebrow">База знаний</span>
          <h1>Учебные материалы</h1>
          <p>Отдельные уроки из программы обучения с источником и версией контента.</p>
        </div>
        <span className="learning-source-badge">{learningMaterials.length} материалов</span>
      </header>

      <LearningMaterialListClient materials={learningMaterials} />
    </main>
  );
}
