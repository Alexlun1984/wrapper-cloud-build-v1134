"use client";

import { useState } from "react";

const tabs = [
  { id: "overview", label: "Обзор" },
  { id: "profile", label: "Данные и заметки" },
  { id: "development", label: "Развитие" },
  { id: "access", label: "Роли и связь" },
  { id: "history", label: "История" },
];

export function EmployeeCardTabs({ overview, profile, development, access, history, historyCount = 0 }) {
  const [activeTab, setActiveTab] = useState("overview");
  const content = { overview, profile, development, access, history };

  function focusTab(index) {
    const target = tabs[(index + tabs.length) % tabs.length];
    setActiveTab(target.id);
    document.getElementById(`employee-tab-${target.id}`)?.focus();
  }

  function handleKeyDown(event, index) {
    if (event.key === "ArrowRight") {
      event.preventDefault();
      focusTab(index + 1);
    }
    if (event.key === "ArrowLeft") {
      event.preventDefault();
      focusTab(index - 1);
    }
    if (event.key === "Home") {
      event.preventDefault();
      focusTab(0);
    }
    if (event.key === "End") {
      event.preventDefault();
      focusTab(tabs.length - 1);
    }
  }

  return (
    <section className="employee-card-workspace">
      <div className="employee-card-tabs" role="tablist" aria-label="Разделы карточки сотрудника">
        {tabs.map((tab, index) => (
          <button
            id={`employee-tab-${tab.id}`}
            key={tab.id}
            type="button"
            role="tab"
            aria-selected={activeTab === tab.id}
            aria-controls={`employee-panel-${tab.id}`}
            tabIndex={activeTab === tab.id ? 0 : -1}
            onClick={() => setActiveTab(tab.id)}
            onKeyDown={(event) => handleKeyDown(event, index)}
          >
            {tab.label}
            {tab.id === "history" && historyCount > 0 ? <span>{historyCount}</span> : null}
          </button>
        ))}
      </div>

      <div className="employee-card-tab-content">
        {tabs.map((tab) => (
          <section
            id={`employee-panel-${tab.id}`}
            key={tab.id}
            className="employee-card-tab-panel"
            role="tabpanel"
            aria-labelledby={`employee-tab-${tab.id}`}
            hidden={activeTab !== tab.id}
          >
            {content[tab.id]}
          </section>
        ))}
      </div>
    </section>
  );
}
