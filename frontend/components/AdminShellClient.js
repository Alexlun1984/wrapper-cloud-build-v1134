"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Icon } from "./Icons";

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
  return (
    <div className={`admin-shell ${learningAdministration ? "admin-shell-learning" : ""}`}>
      {!learningAdministration && (
        <aside className="admin-sidebar">
          <nav aria-label="Разделы администрирования">
            {adminSections.map((item) => (
              <Link key={item.href} href={item.href} className={`admin-nav-link ${isActive(pathname, item) ? "admin-nav-link-active" : ""}`}>
                <Icon name={item.icon} size={17} />
                <span>{item.label}</span>
              </Link>
            ))}
          </nav>
        </aside>
      )}
      <div className="admin-content">{children}</div>
    </div>
  );
}
