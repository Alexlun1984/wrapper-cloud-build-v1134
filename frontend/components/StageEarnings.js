"use client";

import { DemoRole } from "@/lib/auth/demoAuth";
import { formatCurrency, formatSalary } from "@/lib/formatters";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

const ROLE_SUPPLEMENT = 720;

export function StageEarnings({ amount }) {
  const { user } = useAuth();
  const isCurator = user?.role === DemoRole.CURATOR || Boolean(user?.isCurator);
  const isMentor = user?.role === DemoRole.MASTER || Boolean(user?.isMentor);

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
          <strong>{formatCurrency(ROLE_SUPPLEMENT)}</strong>
        </div>
      )}
      {isCurator && (
        <div className="stage-visual-earning-row stage-visual-curator-supplement">
          <span>Доплата за кураторство:</span>
          <strong>{formatCurrency(ROLE_SUPPLEMENT)}</strong>
        </div>
      )}
    </div>
  );
}
