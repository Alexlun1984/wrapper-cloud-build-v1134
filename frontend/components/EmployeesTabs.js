"use client";

import { usePathname } from "next/navigation";
import { canAccessRoute, canApproveRegistrations } from "@/lib/auth/demoAuth";
import { useAuth } from "./AuthProvider";
import { WorkspaceTabs } from "./WorkspaceTabs";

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
  const visible = user
    ? tabs.filter((tab) => {
      if (tab.requiresApprover) return canApproveRegistrations(user);
      return canAccessRoute(tab.href, user.role, user);
    })
    : [];
  if (visible.length < 2) return null;
  const activeTab = visible.find((tab) => isActive(pathname, tab)) ?? visible[0];
  return <WorkspaceTabs items={visible} activeHref={activeTab.href} ariaLabel="Разделы сотрудников" selectLabel="Раздел сотрудников" />;
}
