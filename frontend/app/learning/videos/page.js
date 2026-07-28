import Link from "next/link";
import { Icon } from "@/components/Icons";
import { LearningVideoLibraryClient } from "@/components/LearningVideoLibraryClient";
import { learningMaterials } from "@/lib/learningMaterials";

export const metadata = {
  title: "Видеоуроки — развитие оклейщика",
};

export default function LearningVideosPage() {
  const videoMaterials = learningMaterials.filter(
    (material) => material.materialType === "video_summary" && material.media,
  );

  return (
    <main className="page learning-page">
      <div className="breadcrumb">
        <Link href="/learning">Обучение</Link>
        <Icon name="chevron" size={14} />
        <span>Видеоуроки</span>
      </div>

      <header className="page-header">
        <div>
          <span className="eyebrow">База знаний</span>
          <h1>Видеоуроки</h1>
          <p>Локальная медиатека Unicraft — уроки со стримингом с диска, без хранения в Git.</p>
        </div>
        <span className="learning-source-badge">{videoMaterials.length} видео</span>
      </header>

      <LearningVideoLibraryClient materials={videoMaterials} />
    </main>
  );
}
