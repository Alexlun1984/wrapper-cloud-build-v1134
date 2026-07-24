"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  DemoRole,
  canAccessRoute,
  defaultRouteByRole,
  roleLabels,
  userInitials,
} from "@/lib/auth/demoAuth";
import { repositoryDataSource } from "@/lib/api/repository";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

const navigationByRole = Object.freeze({
  [DemoRole.EMPLOYEE]: [
    { href: "/my-stage", label: "Мой этап", icon: "stage" },
    { href: "/my-practice", label: "Моя практика", icon: "history" },
    { href: "/learning", label: "Обучение", icon: "book" },
  ],
  [DemoRole.MASTER]: [
    { href: "/reviews", label: "Master board", icon: "check" },
    { href: "/team", label: "Моя команда", icon: "users" },
    { href: "/learning", label: "База обучения", icon: "book" },
  ],
  [DemoRole.HR]: [
    { href: "/hr", label: "Сотрудники", icon: "users", exact: true },
    { href: "/hr/stages", label: "Этапы", icon: "stage" },
    { href: "/hr/skills", label: "Навыки и комплекты", icon: "spark" },
    { href: "/hr/materials", label: "Учебные материалы", icon: "book" },
    { href: "/hr/learning", label: "Курсы и уроки", icon: "stage" },
    { href: "/hr/coefficients", label: "Коэффициенты", icon: "history" },
    { href: "/hr/teams", label: "Команды", icon: "users" },
    { href: "/risk", label: "Зона риска", icon: "alert" },
    { href: "/audit", label: "Журнал действий", icon: "history" },
    { href: "/learning", label: "База обучения", icon: "book" },
  ],
  [DemoRole.ADMIN]: [
    { href: "/admin/tests", label: "Тесты", icon: "check" },
    { href: "/learning", label: "База обучения", icon: "book" },
  ],
});

const notificationsByRole = Object.freeze({
  [DemoRole.EMPLOYEE]: [
    { href: "/my-practice", text: "Практическое задание ожидает выполнения" },
    { href: "/learning", text: "Доступна база учебных материалов" },
  ],
  [DemoRole.MASTER]: [
    { href: "/reviews", text: "Есть практика, ожидающая проверки" },
    { href: "/team", text: "Открыть сотрудников моей команды" },
  ],
  [DemoRole.HR]: [
    { href: "/risk", text: "Есть сотрудники, требующие внимания" },
    { href: "/audit", text: "Доступен журнал зафиксированных операций" },
  ],
  [DemoRole.ADMIN]: [
    { href: "/admin/tests", text: "Доступно управление учебными тестами" },
  ],
});

function isNavigationActive(pathname, item) {
  if (item.exact) return pathname === item.href;
  return pathname === item.href || pathname.startsWith(`${item.href}/`);
}

function AuthLoading() {
  return <div className="auth-loading"><span className="state-spinner" /><span>Проверяем локальную сессию…</span></div>;
}

function AccessDenied({ user }) {
  return (
    <main className="access-denied">
      <div className="panel">
        <span className="risk-card-icon"><Icon name="shield" /></span>
        <span className="eyebrow">Доступ ограничен</span>
        <h1>Раздел недоступен для роли «{roleLabels[user.role]}»</h1>
        <p>Меню показывает только разрешённые рабочие разделы. Вернитесь в своё рабочее пространство.</p>
        <Link className="button button-primary" href={defaultRouteByRole[user.role]}>На главную роли</Link>
      </div>
    </main>
  );
}

export function AppShell({ children }) {
  const pathname = usePathname();
  const router = useRouter();
  const { user, isReady, logout } = useAuth();
  const [open, setOpen] = useState(false);
  const [profileOpen, setProfileOpen] = useState(false);
  const [notificationsOpen, setNotificationsOpen] = useState(false);
  const profileRef = useRef(null);
  const usesApi = repositoryDataSource === "api";
  const isLogin = pathname.startsWith("/login");
  const navigation = useMemo(() => navigationByRole[user?.role] ?? [], [user?.role]);
  const notifications = notificationsByRole[user?.role] ?? [];

  useEffect(() => {
    if (isReady && !user && !isLogin) {
      router.replace(`/login?next=${encodeURIComponent(pathname)}`);
    }
  }, [isLogin, isReady, pathname, router, user]);

  useEffect(() => {
    function closeMenus(event) {
      if (!profileRef.current?.contains(event.target)) {
        setProfileOpen(false);
        setNotificationsOpen(false);
      }
    }
    document.addEventListener("pointerdown", closeMenus);
    return () => document.removeEventListener("pointerdown", closeMenus);
  }, []);

  if (!isReady) return <AuthLoading />;
  if (isLogin) return children;
  if (!user) return <AuthLoading />;
  if (!canAccessRoute(pathname, user.role)) return <AccessDenied user={user} />;

  function signOut() {
    setProfileOpen(false);
    logout();
    router.replace("/login");
  }

  return (
    <div className="app-shell">
      <aside className={`sidebar ${open ? "sidebar-open" : ""}`}>
        <div className="brand">
          <span className="brand-mark" aria-hidden="true">
            <span className="brand-mark-stroke brand-mark-stroke-left" />
            <span className="brand-mark-stroke brand-mark-stroke-right" />
          </span>
          <div className="brand-copy">
            <strong><span>VINYL</span>STUDIO<sup>BY</sup></strong>
            <span>Платформа развития</span>
          </div>
        </div>
        <button className="icon-button sidebar-close" type="button" aria-label="Закрыть меню" onClick={() => setOpen(false)}><Icon name="close" /></button>
        <nav className="sidebar-nav" aria-label="Основная навигация">
          <span className="nav-label">Рабочее пространство</span>
          {navigation.map((item) => {
            const active = isNavigationActive(pathname, item);
            return (
              <Link key={item.href} href={item.href} className={`nav-link ${active ? "nav-link-active" : ""}`} onClick={() => setOpen(false)}>
                <Icon name={item.icon} size={19} />
                <span>{item.label}</span>
              </Link>
            );
          })}
          <span className="nav-label nav-label-secondary">Аккаунт</span>
          <Link href="/profile" className={`nav-link ${pathname.startsWith("/profile") ? "nav-link-active" : ""}`} onClick={() => setOpen(false)}>
            <Icon name="profile" size={19} />
            <span>Профиль</span>
          </Link>
        </nav>
        <div className="sidebar-note">
          <span className="demo-dot" />
          <div>
            <strong>{usesApi ? "LOCAL API" : "DEMO MODE"}</strong>
            <span>{usesApi ? "Go API · DuckDB" : "Mock repository · без HTTP"}</span>
          </div>
        </div>
      </aside>

      {open && <button className="sidebar-overlay" type="button" aria-label="Закрыть меню" onClick={() => setOpen(false)} />}

      <div className="app-main">
        <header className="topbar">
          <button className="icon-button mobile-menu" type="button" aria-label="Открыть меню" onClick={() => setOpen(true)}><Icon name="menu" /></button>
          <div className="topbar-context"><span>Цифровая платформа развития</span><strong>{user.branchId} · {roleLabels[user.role]}</strong></div>
          <div className="topbar-actions" ref={profileRef}>
            <span className="stub-badge">Синтетические данные</span>
            <div className="topbar-popover-anchor">
              <button
                className="icon-button notification-button"
                type="button"
                aria-label="Уведомления"
                aria-expanded={notificationsOpen}
                onClick={() => {
                  setNotificationsOpen((value) => !value);
                  setProfileOpen(false);
                }}
              >
                <Icon name="bell" />
                {notifications.length > 0 && <span className="notification-count">{notifications.length}</span>}
              </button>
              {notificationsOpen && (
                <div className="topbar-popover notification-popover">
                  <div className="popover-heading"><strong>Уведомления</strong><span>{notifications.length} новых</span></div>
                  {notifications.map((item) => (
                    <Link key={item.href} href={item.href} onClick={() => setNotificationsOpen(false)}>
                      <span className="notification-dot" />
                      <span>{item.text}</span>
                      <Icon name="chevron" size={14} />
                    </Link>
                  ))}
                </div>
              )}
            </div>
            <div className="topbar-popover-anchor">
              <button
                className="avatar avatar-button"
                type="button"
                aria-label={`Профиль: ${user.displayName}`}
                aria-expanded={profileOpen}
                onClick={() => {
                  setProfileOpen((value) => !value);
                  setNotificationsOpen(false);
                }}
              >
                {userInitials(user.displayName)}
              </button>
              {profileOpen && (
                <div className="topbar-popover profile-popover">
                  <div className="profile-popover-user">
                    <span className="avatar">{userInitials(user.displayName)}</span>
                    <span><strong>{user.displayName}</strong><small>{roleLabels[user.role]} · {user.id}</small></span>
                  </div>
                  <Link href="/profile" onClick={() => setProfileOpen(false)}><Icon name="profile" size={17} /> Профиль</Link>
                  <button type="button" onClick={signOut}><Icon name="logout" size={17} /> Выйти</button>
                </div>
              )}
            </div>
          </div>
        </header>
        {children}
      </div>
    </div>
  );
}
