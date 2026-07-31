import { CoefficientCatalogClient } from "@/components/CoefficientCatalogClient";
import { developmentRepository } from "@/lib/api/repository";
import { coefficientRoadmap, coefficientRoadmapNote } from "@/lib/coefficientRoadmap";
import { coefficientCriteria, coefficientCriteriaDowngradeRule } from "@/lib/coefficientCriteria";
import { formatCatalogCoefficient } from "@/lib/coefficientCatalog";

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

      <section className="panel coefficient-criteria-section">
        <div className="section-heading">
          <div>
            <span className="eyebrow">Что нужно уметь</span>
            <h2>Критерии присвоения коэффициентов</h2>
            <p>Отдельно для полиуретановых (ПУ) и ПВХ плёнок — навыки и порядок сдачи на каждый уровень.</p>
          </div>
        </div>
        <div className="coefficient-criteria-list">
          {coefficientCriteria.map((level) => (
            <article className="coefficient-criteria-card" key={level.coefficient}>
              <header>
                <strong>{formatCatalogCoefficient(level.coefficient)}</strong>
                <span>{level.label}</span>
              </header>
              <div className="coefficient-criteria-tracks">
                <div>
                  <span className="eyebrow">Полиуретановая плёнка (ПУ)</span>
                  <p>{level.polyurethane.skills}</p>
                  <p className="coefficient-criteria-assignment">{level.polyurethane.assignment}</p>
                </div>
                <div>
                  <span className="eyebrow">ПВХ плёнка</span>
                  <p>{level.pvc.skills}</p>
                  <p className="coefficient-criteria-assignment">{level.pvc.assignment}</p>
                </div>
              </div>
            </article>
          ))}
        </div>
        <p className="material-aside-copy">{coefficientCriteriaDowngradeRule}</p>
      </section>

      <section className="panel audit-table-wrap coefficient-roadmap-section">
        <div className="section-heading">
          <div>
            <span className="eyebrow">Только для HR и администратора</span>
            <h2>Оплата труда по уровням (Приложение 1)</h2>
            <p>Сотрудникам эта таблица не показывается — уровни ЗП видны только здесь.</p>
          </div>
        </div>
        <table className="audit-table coefficient-roadmap-table">
          <thead>
            <tr>
              <th>Коэффициент, уровень</th>
              <th>Комплект, элементы, условие</th>
              <th>Уровень ЗП (без доплат)</th>
              <th>Уровень ЗП (с доплатами*)</th>
              <th>Нормальный срок этапа</th>
            </tr>
          </thead>
          <tbody>
            {coefficientRoadmap.map((level) => (
              <tr key={level.coefficient}>
                <td><strong>{formatCatalogCoefficient(level.coefficient)} – {level.label}</strong></td>
                <td>
                  {level.salaryGroups.map((group, index) => (
                    <div className="coefficient-roadmap-group" key={index}>
                      {group.items.map((item) => (
                        <div key={item.name}><strong>{item.name}</strong><span> · {item.deadline}</span></div>
                      ))}
                    </div>
                  ))}
                </td>
                <td>
                  {level.salaryGroups.map((group, index) => (
                    <div className="coefficient-roadmap-group" key={index}>{group.salaryWithoutBonus}</div>
                  ))}
                </td>
                <td>{level.salaryWithBonus}</td>
                <td>{level.normalDuration}</td>
              </tr>
            ))}
          </tbody>
        </table>
        <p className="material-aside-copy">* {coefficientRoadmapNote}</p>
      </section>
    </main>
  );
}
