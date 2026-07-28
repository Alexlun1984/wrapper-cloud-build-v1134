"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { developmentRepository } from "@/lib/api/repository";
import { Icon } from "./Icons";

const NEWS_RAIL_COLLAPSED_KEY = "wrapper-news-rail-collapsed";

function loadCollapsed() {
  if (typeof window === "undefined") return false;
  try {
    return window.localStorage.getItem(NEWS_RAIL_COLLAPSED_KEY) === "1";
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

  useEffect(() => {
    setCollapsed(loadCollapsed());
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
    refreshNews();
    window.addEventListener("wrapper:news-updated", refreshNews);
    return () => {
      cancelled = true;
      window.removeEventListener("wrapper:news-updated", refreshNews);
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
          {items.map((item) => (
            <li key={item.id} className="news-item">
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
      </button>
    </div>
  );
}
