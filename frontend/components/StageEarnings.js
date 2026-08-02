import { formatCurrency, formatSalary } from "@/lib/formatters";
import { Icon } from "./Icons";

export function StageEarnings({ amount, isMentor = false, mentorSupplementByn = 0, isCurator = false, curatorSupplementByn = 0 }) {
  const supplementTotal = Number(mentorSupplementByn || 0) + Number(curatorSupplementByn || 0);

  return (
    <div className="stage-visual-earnings">
      <div className="stage-visual-earning-row">
        <Icon name="card" size={14} />
        <span>Заработная плата:</span>
        <strong>{formatSalary(amount)}</strong>
      </div>
      {isMentor && (
        <div className="stage-visual-earning-row stage-visual-curator-supplement">
          <span>Доплата за наставничество:</span>
          <strong>{formatCurrency(mentorSupplementByn)}</strong>
        </div>
      )}
      {isCurator && (
        <div className="stage-visual-earning-row stage-visual-curator-supplement">
          <span>Доплата за кураторство:</span>
          <strong>{formatCurrency(curatorSupplementByn)}</strong>
        </div>
      )}
      {supplementTotal > 0 && (
        <div className="stage-visual-earning-row">
          <span>Итого с доплатами:</span>
          <strong>{formatSalary(Number(amount || 0) + supplementTotal)}</strong>
        </div>
      )}
    </div>
  );
}
