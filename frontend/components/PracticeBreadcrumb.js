"use client";

import Link from "next/link";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

export function PracticeBreadcrumb({ task }) {
  const { user } = useAuth();
  const parent = user?.role === "master"
    ? { href: "/reviews", label: "Проверка практики" }
    : user?.role === "hr"
      ? { href: "/audit", label: "Журнал действий" }
      : { href: "/my-practice", label: "Моя практика" };
  return (
    <div className="breadcrumb">
      <Link href={parent.href}>{parent.label}</Link>
      <Icon name="chevron" size={14} />
      <span>{task.title}</span>
    </div>
  );
}
