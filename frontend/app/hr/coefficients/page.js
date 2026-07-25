import { CoefficientCatalogClient } from "@/components/CoefficientCatalogClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function CoefficientCatalogPage() {
  const response = await developmentRepository.getCoefficients();
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Развитие и оплата</span>
          <h1>Коэффициенты</h1>
          <p>Посмотрите уровни и при необходимости уточните их названия.</p>
        </div>
      </header>
      <CoefficientCatalogClient initialCoefficients={response.data.items} />
    </main>
  );
}
