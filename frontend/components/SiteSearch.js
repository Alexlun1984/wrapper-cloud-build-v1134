"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useMemo, useRef, useState } from "react";
import { DemoRole } from "@/lib/auth/demoAuth";
import { developmentRepository } from "@/lib/api/repository";
import { formatCatalogCoefficient } from "@/lib/coefficientCatalog";
import { searchSite } from "@/lib/siteSearch";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

export function SiteSearch() {
  const { user } = useAuth();
  const router = useRouter();
  const [query, setQuery] = useState("");
  const [open, setOpen] = useState(false);
  const [coefficientEntries, setCoefficientEntries] = useState([]);
  const containerRef = useRef(null);
  const results = useMemo(() => (user ? searchSite(user.role, query, coefficientEntries) : []), [user, query, coefficientEntries]);

  useEffect(() => {
    function handlePointerDown(event) {
      if (!containerRef.current?.contains(event.target)) setOpen(false);
    }
    document.addEventListener("pointerdown", handlePointerDown);
    return () => document.removeEventListener("pointerdown", handlePointerDown);
  }, []);

  useEffect(() => {
    if (user?.role !== DemoRole.HR) return;
    let cancelled = false;
    developmentRepository.getCoefficients().then((response) => {
      if (cancelled) return;
      setCoefficientEntries(response.data.items.map((coefficient) => ({
        id: `coefficient-${coefficient.id}`,
        label: coefficient.label,
        description: `Коэффициент ${formatCatalogCoefficient(coefficient.value)}`,
        href: "/hr/coefficients",
        icon: "history",
        keywords: [formatCatalogCoefficient(coefficient.value)],
      })));
    }).catch(() => {});
    return () => { cancelled = true; };
  }, [user?.role]);

  function reset() {
    setOpen(false);
    setQuery("");
  }

  function onKeyDown(event) {
    if (event.key === "Enter" && results[0]) {
      event.preventDefault();
      router.push(results[0].href);
      reset();
    }
    if (event.key === "Escape") setOpen(false);
  }

  if (!user) return null;

  return (
    <div className="topbar-search-anchor" ref={containerRef}>
      <label className="topbar-search">
        <Icon name="search" size={17} />
        <input
          value={query}
          onChange={(event) => { setQuery(event.target.value); setOpen(true); }}
          onFocus={() => setOpen(true)}
          onKeyDown={onKeyDown}
          placeholder="Найти раздел или функцию платформы"
          aria-label="Поиск по платформе"
        />
      </label>
      {open && query.trim() && (
        <div className="topbar-search-results" role="listbox">
          {results.length > 0 ? results.map((item) => (
            <Link key={item.id} href={item.href} onClick={reset}>
              <span className="topbar-search-icon"><Icon name={item.icon} size={16} /></span>
              <span><strong>{item.label}</strong><small>{item.description}</small></span>
            </Link>
          )) : (
            <div className="topbar-search-empty">Ничего не найдено. Попробуйте другой запрос.</div>
          )}
        </div>
      )}
    </div>
  );
}
