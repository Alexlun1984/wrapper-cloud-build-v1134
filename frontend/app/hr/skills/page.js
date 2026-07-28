import { SkillCatalogClient } from "@/components/SkillCatalogClient";
import { LearningHubTabs } from "@/components/LearningHubTabs";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function SkillCatalogPage() {
  const [skills, kits] = await Promise.all([
    developmentRepository.getSkills(),
    developmentRepository.getSkillKits(),
  ]);
  return (
    <main className="page">
      <LearningHubTabs />
      <header className="page-header">
        <div>
          <span className="eyebrow">Развитие команды</span>
          <h1>Навыки и комплекты</h1>
          <p>Опишите навыки, критерии оценки и способы подтверждения.</p>
        </div>
      </header>
      <SkillCatalogClient initialSkills={skills.data.items} initialKits={kits.data.items} />
    </main>
  );
}
