"use client";

import { useState } from "react";

export function PageContentTabs({ tabs, ariaLabel }) {
  const [activeId, setActiveId] = useState(tabs[0]?.id ?? "");

  function selectByIndex(index) {
    const target = tabs[(index + tabs.length) % tabs.length];
    setActiveId(target.id);
    document.getElementById(`content-tab-${target.id}`)?.focus();
  }

  function handleKeyDown(event, index) {
    if (event.key === "ArrowRight") { event.preventDefault(); selectByIndex(index + 1); }
    if (event.key === "ArrowLeft") { event.preventDefault(); selectByIndex(index - 1); }
    if (event.key === "Home") { event.preventDefault(); selectByIndex(0); }
    if (event.key === "End") { event.preventDefault(); selectByIndex(tabs.length - 1); }
  }

  return (
    <section className="page-content-workspace">
      <div className="page-content-tabs" role="tablist" aria-label={ariaLabel}>
        {tabs.map((tab, index) => (
          <button
            id={`content-tab-${tab.id}`}
            key={tab.id}
            type="button"
            role="tab"
            aria-selected={activeId === tab.id}
            aria-controls={`content-panel-${tab.id}`}
            tabIndex={activeId === tab.id ? 0 : -1}
            onClick={() => setActiveId(tab.id)}
            onKeyDown={(event) => handleKeyDown(event, index)}
          >
            {tab.label}
            {tab.count != null ? <span>{tab.count}</span> : null}
          </button>
        ))}
      </div>
      <div className="page-content-panels">
        {tabs.map((tab) => (
          <section id={`content-panel-${tab.id}`} key={tab.id} role="tabpanel" aria-labelledby={`content-tab-${tab.id}`} hidden={activeId !== tab.id}>
            {tab.content}
          </section>
        ))}
      </div>
    </section>
  );
}
