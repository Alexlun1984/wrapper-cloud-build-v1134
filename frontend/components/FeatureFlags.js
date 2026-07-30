"use client";

import { useEffect, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import {
  getCachedFeatureFlags,
  getDefaultFeatureFlags,
  loadFeatureFlags,
} from "@/lib/featureFlags";

export function useFeatureFlags() {
  const [flags, setFlags] = useState(() => getCachedFeatureFlags());
  useEffect(() => {
    let cancelled = false;
    loadFeatureFlags(developmentRepository).then((next) => {
      if (!cancelled) setFlags({ ...next });
    });
    function onUpdate() {
      loadFeatureFlags(developmentRepository, { force: true }).then((next) => {
        if (!cancelled) setFlags({ ...next });
      });
    }
    window.addEventListener("wrapper:feature-flags-updated", onUpdate);
    return () => {
      cancelled = true;
      window.removeEventListener("wrapper:feature-flags-updated", onUpdate);
    };
  }, []);
  return flags;
}

export function FeatureDisabledNotice({ title, children }) {
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Функция отключена</span>
          <h1>{title}</h1>
          <p>{children || "Администратор выключил этот раздел в настройках сайта."}</p>
        </div>
      </header>
    </main>
  );
}

export { getDefaultFeatureFlags, getCachedFeatureFlags };
