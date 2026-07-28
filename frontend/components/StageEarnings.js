"use client";

import { DemoRole } from "@/lib/auth/demoAuth";
import { formatCurrency } from "@/lib/formatters";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

const CURATOR_SUPPLEMENT = 720;

export function StageEarnings({ amount }) {
  const { user } = useAuth();
  const isCurator = user?.role === DemoRole.CURATOR || Boolean(user?.isCurator);

  return (
    <div className="stage-visual-earnings">
      <div className="stage-visual-earning-row">
        <Icon name="card" size={14} />
        <span>Заработано:</span>
        <strong>{formatCurrency(amount)}</strong>
      </div>
      {isCurator && (
        <div className="stage-visual-earning-row stage-visual-curator-supplement">
          <span>Доплата за кураторство:</span>
          <strong>{formatCurrency(CURATOR_SUPPLEMENT)}</strong>
        </div>
      )}
    </div>
  );
}
