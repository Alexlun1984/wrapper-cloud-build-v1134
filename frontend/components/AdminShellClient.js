"use client";

import { usePathname } from "next/navigation";
import { WorkspaceTabs } from "./WorkspaceTabs";

const adminSections = [
  { href: "/admin", label: "Обзор", icon: "shield", exact: true },
  { href: "/admin/analytics", label: "Аналитика", icon: "chart" },
  { href: "/admin/users", label: "Пользователи", icon: "users" },
  { href: "/admin/news", label: "Новости", icon: "spark" },
  { href: "/admin/payroll", label: "Зарплата", icon: "card" },
  { href: "/admin/catalog", label: "Материалы", icon: "book" },
  { href: "/admin/ai-mentor", label: "AI-наставник", icon: "spark" },
  { href: "/admin/settings", label: "Настройки", icon: "profile" },
  { href: "/admin/audit", label: "Аудит", icon: "history" },
];

function isActive(pathname, item) {
  if (item.exact) return pathname === item.href;
  return pathname === item.href || pathname.startsWith(`${item.href}/`);
}

export function AdminShellClient({ children }) {
  const pathname = usePathname();
  const learningAdministration = pathname === "/admin/tests";
  const activeSection = adminSections.find((item) => isActive(pathname, item)) ?? adminSections[0];
  return (
    <div className={`admin-shell ${learningAdministration ? "admin-shell-learning" : ""}`}>
      {!learningAdministration ? (
        <aside className="admin-sidebar">
          <WorkspaceTabs items={adminSections} activeHref={activeSection.href} ariaLabel="Разделы администрирования" selectLabel="Раздел администрирования" className="workspace-tabs-admin" />
        </aside>
      ) : null}
      <div className="admin-content">{children}</div>
    </div>
  );
}
