"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { Icon } from "./Icons";

const tabs = [
  { href: "/hr", label: "Сотрудники", icon: "users", exact: true },
  { href: "/hr/registrations", label: "Регистрации", icon: "check" },
  { href: "/hr/student-decisions", label: "Решения", icon: "shield" },
];

function isActive(pathname, tab) {
  if (tab.exact) return pathname === tab.href;
  return pathname === tab.href || pathname.startsWith(`${tab.href}/`);
}

export function EmployeesTabs() {
  const pathname = usePathname();
  const router = useRouter();
  const activeTab = tabs.find((tab) => isActive(pathname, tab)) ?? tabs[0];

  return (
    <>
      <nav className="learning-hub-tabs" aria-label="Разделы сотрудников">
        {tabs.map((tab) => (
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
          {tabs.map((tab) => <option key={tab.href} value={tab.href}>{tab.label}</option>)}
        </select>
      </label>
    </>
  );
}
