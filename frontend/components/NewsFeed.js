"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { developmentRepository } from "@/lib/api/repository";
import { Icon } from "./Icons";

const NEWS_RAIL_COLLAPSED_KEY = "wrapper-news-rail-collapsed";
const NEWS_READ_KEY = "wrapper-news-read-ids";

function loadReadIds() {
  if (typeof window === "undefined") return new Set();
  try {
    return new Set(JSON.parse(window.localStorage.getItem(NEWS_READ_KEY) || "[]"));
  } catch {
    return new Set();
  }
}

function loadCollapsed() {
  if (typeof window === "undefined") return false;
  try {
    const stored = window.localStorage.getItem(NEWS_RAIL_COLLAPSED_KEY);
    if (stored !== null) return stored === "1";
    return window.matchMedia("(max-width: 820px)").matches;
  } catch {
    return false;
  }
}

function saveCollapsed(collapsed) {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(NEWS_RAIL_COLLAPSED_KEY, collapsed ? "1" : "0");
  } catch {
    /* ignore */
  }
}

export function NewsFeed() {
  const [items, setItems] = useState([]);
  const [collapsed, setCollapsed] = useState(false);
  const [readIds, setReadIds] = useState(() => new Set());

  useEffect(() => {
    setCollapsed(loadCollapsed());
    setReadIds(loadReadIds());
  }, []);

  useEffect(() => {
    let cancelled = false;
    async function refreshNews() {
      try {
        const response = await developmentRepository.getNews();
        if (!cancelled) setItems(response.data.items);
      } catch {
        if (!cancelled) setItems([]);
      }
    }
    function syncRead() { setReadIds(loadReadIds()); }
    refreshNews();
    window.addEventListener("wrapper:news-updated", refreshNews);
    window.addEventListener("wrapper:news-read", syncRead);
    return () => {
      cancelled = true;
      window.removeEventListener("wrapper:news-updated", refreshNews);
      window.removeEventListener("wrapper:news-read", syncRead);
    };
  }, []);

  function toggleCollapsed() {
    setCollapsed((current) => {
      const next = !current;
      saveCollapsed(next);
      return next;
    });
  }

  if (items.length === 0) return null;
  const visibleItems = items.slice(0, 3);

  return (
    <div className={`news-rail-shell ${collapsed ? "is-collapsed" : ""}`}>
      <aside className="news-rail" aria-label="Новости">
        <div className="news-rail-heading">
          <h2>
            <Icon name="bell" size={20} />
            <Link className="news-rail-title" href="/news">Новости</Link>
          </h2>
          {!collapsed && <Link className="news-rail-all" href="/news">Все новости <Icon name="arrow" size={14} /></Link>}
        </div>
        <ul className="news-list" aria-hidden={collapsed}>
          {visibleItems.map((item) => (
            <li key={item.id} className={`news-item ${readIds.has(item.id) ? "is-read" : "is-unread"}`}>
              <div className="news-item-meta">
                <span className="news-date">{item.date}</span>
                {item.important && <span className="news-flag">Важно</span>}
              </div>
              <p>{item.text}</p>
            </li>
          ))}
        </ul>
      </aside>
      <button
        type="button"
        className="news-rail-toggle"
        aria-expanded={!collapsed}
        aria-label={collapsed ? "Развернуть новости" : "Свернуть новости"}
        title={collapsed ? "Развернуть новости" : "Свернуть новости"}
        onClick={toggleCollapsed}
      >
        <Icon
          name="chevron"
          size={16}
          className={collapsed ? "" : "news-rail-toggle-icon-flipped"}
        />
        <span className="news-rail-toggle-label">Новости</span>
      </button>
    </div>
  );
}
