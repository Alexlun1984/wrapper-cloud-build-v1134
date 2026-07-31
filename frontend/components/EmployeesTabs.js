"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { canAccessRoute, canApproveRegistrations } from "@/lib/auth/demoAuth";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

const tabs = [
  { href: "/hr", label: "Сотрудники", icon: "users", exact: true },
  { href: "/approvals", label: "Одобрение доступа", icon: "check", requiresApprover: true },
  { href: "/hr/student-decisions", label: "Решения", icon: "shield" },
  { href: "/practice-requests", label: "Запросы на практику", icon: "clock" },
];

function isActive(pathname, tab) {
  if (tab.exact) return pathname === tab.href;
  return pathname === tab.href || pathname.startsWith(`${tab.href}/`);
}

export function EmployeesTabs() {
  const { user } = useAuth();
  const pathname = usePathname();
  const router = useRouter();
  const visible = user
    ? tabs.filter((tab) => {
      if (tab.requiresApprover) return canApproveRegistrations(user);
      return canAccessRoute(tab.href, user.role, user);
    })
    : [];
  if (visible.length < 2) return null;
  const activeTab = visible.find((tab) => isActive(pathname, tab)) ?? visible[0];

  return (
    <>
      <nav className="learning-hub-tabs" aria-label="Разделы сотрудников">
        {visible.map((tab) => (
          <Link
            key={tab.href}
            href={tab.href}
            className={`learning-hub-tab ${isActive(pathname, tab) ? "learning-hub-tab-active" : ""}`}
          >
            <Icon name={tab.icon} size={16} />
            <span>{tab.label}</span>
          </Link>
        ))}
      </nav>
      <label className="learning-hub-select">
        <span>Раздел сотрудников</span>
        <select value={activeTab.href} onChange={(event) => router.push(event.target.value)}>
          {visible.map((tab) => <option key={tab.href} value={tab.href}>{tab.label}</option>)}
        </select>
      </label>
    </>
  );
}
