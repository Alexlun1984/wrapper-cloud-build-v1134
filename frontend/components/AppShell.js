"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState } from "react";
import { repositoryDataSource } from "@/lib/api/repository";
import { Icon } from "./Icons";

const navigation = [
  { href: "/my-stage", label: "Мой этап", icon: "stage", match: (path) => path.startsWith("/my-stage") },
  { href: "/hr", label: "Список HR", icon: "users", match: (path) => path === "/hr" },
  { href: "/hr/EMP-TEST-004", label: "Карточка", icon: "card", match: (path) => path.startsWith("/hr/") },
  { href: "/practice/PT-2026-019", label: "Практика", icon: "check", match: (path) => path.startsWith("/practice/") },
  { href: "/learning", label: "Обучение", icon: "book", match: (path) => path.startsWith("/learning") },
];

export function AppShell({ children }) {
  const pathname = usePathname();
  const [open, setOpen] = useState(false);
  const usesApi = repositoryDataSource === "api";

  return (
    <div className="app-shell">
      <aside className={`sidebar ${open ? "sidebar-open" : ""}`}>
        <div className="brand">
          <span className="brand-mark">W</span>
          <div><strong>WRAP</strong><span>development</span></div>
        </div>
        <button className="icon-button sidebar-close" type="button" aria-label="Закрыть меню" onClick={() => setOpen(false)}><Icon name="close" /></button>
        <nav className="sidebar-nav" aria-label="Основная навигация">
          <span className="nav-label">Прототип</span>
          {navigation.map((item) => {
            const active = item.match(pathname);
            return (
              <Link key={item.href} href={item.href} className={`nav-link ${active ? "nav-link-active" : ""}`} onClick={() => setOpen(false)}>
                <Icon name={item.icon} size={19} />
                <span>{item.label}</span>
              </Link>
            );
          })}
        </nav>
        <div className="sidebar-note">
          <span className="demo-dot" />
          <div>
            <strong>{usesApi ? "API MODE" : "STUB MODE"}</strong>
            <span>{usesApi ? "Go API v0.8 · HTTP" : "Mock repository · без HTTP"}</span>
          </div>
        </div>
      </aside>
      {open && <button className="sidebar-overlay" type="button" aria-label="Закрыть меню" onClick={() => setOpen(false)} />}
      <div className="app-main">
        <header className="topbar">
          <button className="icon-button mobile-menu" type="button" aria-label="Открыть меню" onClick={() => setOpen(true)}><Icon name="menu" /></button>
          <div className="topbar-context"><span>Цифровая платформа развития</span><strong>Студия MSQ-01</strong></div>
          <div className="topbar-actions">
            <span className="stub-badge">Синтетические данные</span>
            <button className="icon-button" type="button" aria-label="Уведомления"><Icon name="bell" /></button>
            <div className="avatar" aria-label="Профиль HR">HR</div>
          </div>
        </header>
        {children}
      </div>
    </div>
  );
}
