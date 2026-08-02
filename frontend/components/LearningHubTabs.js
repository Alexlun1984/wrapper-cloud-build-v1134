"use client";

import { usePathname } from "next/navigation";
import { canAccessRoute } from "@/lib/auth/demoAuth";
import { useFeatureFlags } from "@/components/FeatureFlags";
import { useAuth } from "./AuthProvider";
import { WorkspaceTabs } from "./WorkspaceTabs";

const tabs = [
  { href: "/learning", label: "Каталог", icon: "book", exact: true },
  { href: "/learning/materials", label: "Материалы", icon: "book" },
  { href: "/hr/learning", label: "Курсы", icon: "stage" },
  { href: "/hr/materials", label: "Управление материалами", icon: "book" },
  { href: "/hr/skills", label: "Навыки", icon: "spark" },
  { href: "/admin/tests", label: "Тесты", icon: "check", flag: "learningTests" },
  { href: "/practice-requests", label: "Запросы на практику", icon: "clock", flag: "practiceRequestsBoard" },
];

function isActive(pathname, item) {
  if (item.exact) return pathname === item.href;
  return pathname === item.href || pathname.startsWith(`${item.href}/`);
}

/** Quick navigation between learning-related sections; each role sees only what it can open. */
export function LearningHubTabs() {
  const { user } = useAuth();
  const pathname = usePathname();
  const flags = useFeatureFlags();
  const visible = user ? tabs.filter((tab) => canAccessRoute(tab.href, user.role) && (!tab.flag || flags[tab.flag] !== false)) : [];
  if (visible.length < 2) return null;
  const activeTab = visible.find((tab) => isActive(pathname, tab)) ?? visible[0];
  return <WorkspaceTabs items={visible} activeHref={activeTab.href} ariaLabel="Разделы обучения" selectLabel="Раздел обучения" />;
}
