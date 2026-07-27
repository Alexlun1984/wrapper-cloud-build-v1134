"use client";

import { useEffect, useState } from "react";
import { TeamCatalogClient } from "./TeamCatalogClient";
import { Icon } from "./Icons";

export function HrTeamsPanel({ initialTeams, initialEmployees }) {
  const [open, setOpen] = useState(false);

  useEffect(() => {
    if (!open) return undefined;
    function onKeyDown(event) {
      if (event.key === "Escape") setOpen(false);
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [open]);

  return (
    <>
      <button type="button" className="button button-secondary" onClick={() => setOpen(true)}>
        <Icon name="users" size={17} /> Команды
      </button>
      {open && (
        <div className="teams-modal-overlay" role="presentation" onClick={() => setOpen(false)}>
          <div
            className="teams-modal-dialog panel"
            role="dialog"
            aria-modal="true"
            aria-labelledby="teams-modal-title"
            onClick={(event) => event.stopPropagation()}
          >
            <div className="teams-modal-header">
              <div><span className="eyebrow">Состав команды</span><h2 id="teams-modal-title">Команды</h2></div>
              <button className="icon-button" type="button" aria-label="Закрыть" onClick={() => setOpen(false)}>
                <Icon name="close" />
              </button>
            </div>
            <div className="teams-modal-body">
              <TeamCatalogClient initialTeams={initialTeams} initialEmployees={initialEmployees} />
            </div>
          </div>
        </div>
      )}
    </>
  );
}
