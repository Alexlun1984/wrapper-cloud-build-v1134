import Link from "next/link";
import { Icon } from "@/components/Icons";
import { LearningMaterialListClient } from "@/components/LearningMaterialListClient";
import { developmentRepository } from "@/lib/api/repository";
import { withResolvedMedia } from "@/lib/learningMaterialMedia";
import { learningMaterials as staticMaterials } from "@/lib/learningMaterials";

export const dynamic = "force-dynamic";

export const metadata = {
  title: "Учебные материалы — развитие оклейщика",
};

export default async function LearningMaterialsPage() {
  let materials = [];
  try {
    const response = await developmentRepository.getLearningMaterials({ includeArchived: false });
    materials = (response.data.items || [])
      .filter((item) => item.status !== "archived" && item.reviewStatus === "reviewed")
      .map(withResolvedMedia);
  } catch {
    materials = staticMaterials.map(withResolvedMedia);
  }
  if (!materials.length) {
    materials = staticMaterials.map(withResolvedMedia);
  }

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
          <p>Короткие уроки и памятки для подготовки к практике.</p>
        </div>
        <span className="learning-source-badge">{materials.length} материалов</span>
      </header>

      <LearningMaterialListClient materials={materials} />
    </main>
  );
}
