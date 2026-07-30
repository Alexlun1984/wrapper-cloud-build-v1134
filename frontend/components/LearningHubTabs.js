"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { canAccessRoute } from "@/lib/auth/demoAuth";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

const tabs = [
  { href: "/learning", label: "Каталог", icon: "book", exact: true },
  { href: "/learning/materials", label: "Материалы", icon: "book" },
  { href: "/hr/learning", label: "Курсы", icon: "stage" },
  { href: "/hr/materials", label: "Управление материалами", icon: "book" },
  { href: "/hr/skills", label: "Навыки", icon: "spark" },
  { href: "/admin/tests", label: "Тесты", icon: "check" },
  { href: "/practice-requests", label: "Запросы на практику", icon: "clock" },
];

function isActive(pathname, item) {
  if (item.exact) return pathname === item.href;
  return pathname === item.href || pathname.startsWith(`${item.href}/`);
}

/** Quick navigation between learning-related sections; each role sees only what it can open. */
export function LearningHubTabs() {
  const { user } = useAuth();
  const pathname = usePathname();
  const router = useRouter();
  const visible = user ? tabs.filter((tab) => canAccessRoute(tab.href, user.role)) : [];
  if (visible.length < 2) return null;
  const activeTab = visible.find((tab) => isActive(pathname, tab)) ?? visible[0];

  return (
    <>
      <nav className="learning-hub-tabs" aria-label="Разделы обучения">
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
        <span>Раздел обучения</span>
        <select value={activeTab.href} onChange={(event) => router.push(event.target.value)}>
          {visible.map((tab) => <option key={tab.href} value={tab.href}>{tab.label}</option>)}
        </select>
      </label>
    </>
  );
}
