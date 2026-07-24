import { CoefficientCatalogClient } from "@/components/CoefficientCatalogClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function CoefficientCatalogPage() {
  const response = await developmentRepository.getCoefficients();
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Система мотивации</span>
          <h1>Справочник коэффициентов</h1>
          <p>Шкала от 0 до 1.2 зафиксирована квалификационной моделью. HR может уточнять названия уровней; каждое изменение требует причины и сохраняется в аудите.</p>
        </div>
      </header>
      <CoefficientCatalogClient initialCoefficients={response.data.items} />
    </main>
  );
}
