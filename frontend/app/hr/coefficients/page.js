import { CoefficientCatalogClient } from "@/components/CoefficientCatalogClient";
import { PageContentTabs } from "@/components/PageContentTabs";
import { developmentRepository } from "@/lib/api/repository";
import { coefficientRoadmap, coefficientRoadmapNote } from "@/lib/coefficientRoadmap";
import { coefficientCriteria, coefficientCriteriaDowngradeRule } from "@/lib/coefficientCriteria";
import { formatCatalogCoefficient } from "@/lib/coefficientCatalog";

export const dynamic = "force-dynamic";

export default async function CoefficientCatalogPage() {
  const response = await developmentRepository.getCoefficients();
  const coefficients = response.data.items;
  const values = coefficients.map((item) => Number(item.value));

  const scale = <CoefficientCatalogClient initialCoefficients={coefficients} />;
  const criteria = (
    <section className="panel coefficient-reference-panel">
      <div className="coefficient-reference-heading"><div><span className="eyebrow">Что нужно уметь</span><h2>Критерии присвоения</h2><p>Раздельные требования для полиуретановых и ПВХ-плёнок.</p></div></div>
      <div className="coefficient-criteria-accordion">
        {coefficientCriteria.map((level) => (
          <details key={level.coefficient}>
            <summary><span className="coefficient-criteria-value">{formatCatalogCoefficient(level.coefficient)}</span><strong>{level.label}</strong><span>ПУ · ПВХ</span></summary>
            <div className="coefficient-criteria-body">
              <section><span className="eyebrow">Полиуретановая плёнка</span><p>{level.polyurethane.skills}</p><small>{level.polyurethane.assignment}</small></section>
              <section><span className="eyebrow">ПВХ-плёнка</span><p>{level.pvc.skills}</p><small>{level.pvc.assignment}</small></section>
            </div>
          </details>
        ))}
      </div>
      <p className="coefficient-reference-note">{coefficientCriteriaDowngradeRule}</p>
    </section>
  );
  const roadmap = (
    <section className="panel coefficient-roadmap-compact">
      <div className="coefficient-reference-heading"><div><span className="eyebrow">Для HR и администратора</span><h2>Оплата труда по уровням</h2><p>Приложение 1: комплекты, сроки и уровни зарплаты.</p></div></div>
      <div className="audit-table-wrap coefficient-roadmap-table-wrap">
        <table className="audit-table coefficient-roadmap-table">
          <thead><tr><th>Уровень</th><th>Комплект и срок</th><th>Без доплат</th><th>С доплатами</th><th>Срок этапа</th></tr></thead>
          <tbody>
            {coefficientRoadmap.map((level) => (
              <tr key={level.coefficient}>
                <td><strong>{formatCatalogCoefficient(level.coefficient)} · {level.label}</strong></td>
                <td>{level.salaryGroups.map((group, index) => <div className="coefficient-roadmap-group" key={index}>{group.items.map((item) => <div key={item.name}><strong>{item.name}</strong><span> · {item.deadline}</span></div>)}</div>)}</td>
                <td>{level.salaryGroups.map((group, index) => <div className="coefficient-roadmap-group" key={index}>{group.salaryWithoutBonus}</div>)}</td>
                <td>{level.salaryWithBonus}</td><td>{level.normalDuration}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="coefficient-reference-note">* {coefficientRoadmapNote}</p>
    </section>
  );

  return (
    <main className="page coefficients-compact-page">
      <header className="page-header"><div><span className="eyebrow">Развитие и оплата</span><h1>Коэффициенты</h1><p>Шкала, критерии и оплата разделены по задачам и не конкурируют на одном экране.</p></div></header>
      <section className="panel coefficient-overview-strip" aria-label="Сводка коэффициентов">
        <div><span>Уровни</span><strong>{coefficients.length}</strong><small>в рабочей шкале</small></div>
        <div><span>Диапазон</span><strong>{formatCatalogCoefficient(Math.min(...values))}–{formatCatalogCoefficient(Math.max(...values))}</strong><small>фиксированные значения</small></div>
        <div><span>Критерии</span><strong>{coefficientCriteria.length}</strong><small>уровней требований</small></div>
        <div><span>Оплата</span><strong>{coefficientRoadmap.length}</strong><small>уровней в приложении</small></div>
      </section>
      <PageContentTabs ariaLabel="Разделы коэффициентов" tabs={[
        { id: "scale", label: "Шкала", count: coefficients.length, content: scale },
        { id: "criteria", label: "Критерии", count: coefficientCriteria.length, content: criteria },
        { id: "roadmap", label: "Оплата", count: coefficientRoadmap.length, content: roadmap },
      ]} />
    </main>
  );
}
