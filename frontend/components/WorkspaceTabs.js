"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { Icon } from "./Icons";

export function WorkspaceTabs({ items, activeHref, ariaLabel, selectLabel, className = "" }) {
  const router = useRouter();

  return (
    <>
      <nav className={`workspace-tabs ${className}`.trim()} aria-label={ariaLabel}>
        {items.map((item) => (
          <Link key={item.href} href={item.href} className={`workspace-tab ${activeHref === item.href ? "workspace-tab-active" : ""}`} aria-current={activeHref === item.href ? "page" : undefined}>
            {item.icon ? <Icon name={item.icon} size={16} /> : null}
            <span>{item.label}</span>
            {item.count != null ? <strong>{item.count}</strong> : null}
          </Link>
        ))}
      </nav>
      <label className="workspace-tabs-select">
        <span>{selectLabel}</span>
        <select value={activeHref} onChange={(event) => router.push(event.target.value)}>
          {items.map((item) => <option key={item.href} value={item.href}>{item.label}</option>)}
        </select>
      </label>
    </>
  );
}
