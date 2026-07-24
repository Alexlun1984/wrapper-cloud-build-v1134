import { SkillCatalogClient } from "@/components/SkillCatalogClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function SkillCatalogPage() {
  const [skills, kits] = await Promise.all([
    developmentRepository.getSkills(),
    developmentRepository.getSkillKits(),
  ]);
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Модель квалификации</span>
          <h1>Навыки и комплекты</h1>
          <p>Настройка навыков и квалификационных комплектов. История изменений сохраняется в журнале действий.</p>
        </div>
      </header>
      <SkillCatalogClient initialSkills={skills.data.items} initialKits={kits.data.items} />
    </main>
  );
}
