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
import { useAuth } from "./AuthProvider";
import { BrandMark } from "./BrandMark";
import { Icon } from "./Icons";
import { NewsFeed } from "./NewsFeed";
import { SiteSearch } from "./SiteSearch";

const navigationByRole = Object.freeze({
  [DemoRole.EMPLOYEE]: [
    { href: "/my-stage", label: "Прогресс", description: "Текущий этап и следующий шаг", icon: "stage" },
    { href: "/my-practice", label: "Практика", description: "Мои задания и результаты", icon: "history" },
    { href: "/learning", label: "Обучение", description: "Курсы, уроки и тесты", icon: "book" },
  ],
  [DemoRole.MASTER]: [
    { href: "/reviews", label: "Проверка работ", description: "Практические работы сотрудников", icon: "check" },
    { href: "/team", label: "Команда", description: "Сотрудники и их прогресс", icon: "users" },
    { href: "/practice-requests", label: "Запросы на практику", description: "Создание и обработка запросов", icon: "clock" },
    { href: "/learning", label: "Обучение", description: "Курсы и материалы команды", icon: "book" },
  ],
  [DemoRole.HR]: [
    { href: "/hr", label: "Сотрудники", description: "Команда и развитие сотрудников", icon: "users", exact: true },
    { href: "/hr/stages", label: "Этапы", description: "Этапы развития и их порядок", icon: "stage" },
    { href: "/hr/skills", label: "Навыки", description: "Навыки и квалификационные комплекты", icon: "spark" },
    { href: "/hr/materials", label: "Материалы", description: "Управление учебными материалами", icon: "book" },
    { href: "/hr/learning", label: "Курсы", description: "Структура курсов, уроков и тестов", icon: "stage" },
    { href: "/hr/coefficients", label: "Коэффициенты", description: "Шкала и названия коэффициентов", icon: "history" },
    { href: "/practice-requests", label: "Запросы на практику", description: "Запросы мастеров на задания", icon: "clock" },
    { href: "/audit", label: "Аудит", description: "История действий и изменений", icon: "history" },
    { href: "/learning", label: "Каталог обучения", description: "Курсы глазами сотрудника", icon: "book" },
  ],
  [DemoRole.ADMIN]: [
    { href: "/admin", label: "Администрирование", description: "Обзор и управление платформой", icon: "shield", exact: true },
    { href: "/admin/tests", label: "Тесты", description: "Вопросы, ответы и параметры прохождения", icon: "check" },
    { href: "/hr", label: "Сотрудники", description: "Команда и развитие сотрудников", icon: "users" },
    { href: "/hr/stages", label: "Этапы", description: "Этапы развития и их порядок", icon: "stage" },
    { href: "/hr/skills", label: "Навыки", description: "Навыки и квалификационные комплекты", icon: "spark" },
    { href: "/hr/materials", label: "Материалы", description: "Управление учебными материалами", icon: "book" },
    { href: "/hr/learning", label: "Курсы", description: "Структура курсов, уроков и тестов", icon: "stage" },
    { href: "/hr/coefficients", label: "Коэффициенты", description: "Шкала и названия коэффициентов", icon: "history" },
    { href: "/practice-requests", label: "Запросы на практику", description: "Запросы мастеров на задания", icon: "clock" },
    { href: "/audit", label: "Аудит", description: "История действий и изменений", icon: "history" },
    { href: "/learning", label: "Каталог обучения", description: "Курсы глазами сотрудника", icon: "book" },
  ],
});

const notificationsByRole = Object.freeze({
  [DemoRole.EMPLOYEE]: [
    { href: "/my-practice", text: "Выполните назначенное практическое задание" },
    { href: "/learning", text: "Откройте материалы для подготовки к практике" },
  ],
  [DemoRole.MASTER]: [
    { href: "/reviews", text: "Проверьте новые практические задания" },
    { href: "/team", text: "Посмотрите прогресс своей команды" },
  ],
  [DemoRole.HR]: [
    { href: "/hr", text: "Посмотрите, кому нужна помощь прямо сейчас" },
    { href: "/audit", text: "Проверьте последние изменения" },
  ],
  [DemoRole.ADMIN]: [
    { href: "/admin/catalog", text: "Проверьте черновики к публикации" },
    { href: "/admin/users", text: "Управляйте учётными записями" },
    { href: "/admin/tests", text: "Проверьте настройки опубликованных тестов" },
  ],
});

const READ_NOTIFICATIONS_KEY = "wrapper-read-notifications";

function loadReadNotifications(role) {
  if (typeof window === "undefined") return new Set();
  try {
    const raw = window.localStorage.getItem(`${READ_NOTIFICATIONS_KEY}:${role}`);
    return new Set(raw ? JSON.parse(raw) : []);
  } catch {
    return new Set();
  }
}

function saveReadNotifications(role, hrefs) {
  if (typeof window === "undefined") return;
  window.localStorage.setItem(`${READ_NOTIFICATIONS_KEY}:${role}`, JSON.stringify([...hrefs]));
}

function isNavigationActive(pathname, item) {
  if (item.exact) return pathname === item.href;
  return pathname === item.href || pathname.startsWith(`${item.href}/`);
}

function AuthLoading() {
  return <div className="auth-loading"><span className="state-spinner" /><span>Загружаем ваш раздел…</span></div>;
}

function AccessDenied({ user }) {
  return (
    <main className="access-denied">
      <div className="panel">
        <span className="risk-card-icon"><Icon name="shield" /></span>
        <span className="eyebrow">Доступ ограничен</span>
        <h1>Раздел недоступен для роли «{roleLabels[user.role]}»</h1>
        <p>У вашей роли нет доступа к этому разделу. Вернитесь в свой раздел.</p>
        <Link className="button button-primary" href={defaultRouteByRole[user.role]}>Вернуться в мой раздел</Link>
      </div>
    </main>
  );
}

export function AppShell({ children }) {
  const pathname = usePathname();
  const router = useRouter();
  const { user, isReady, logout } = useAuth();
  const [profileOpen, setProfileOpen] = useState(false);
  const [notificationsOpen, setNotificationsOpen] = useState(false);
  const [readNotificationHrefs, setReadNotificationHrefs] = useState(() => new Set());
  const profileRef = useRef(null);
  const isLogin = pathname.startsWith("/login");
  const navigation = useMemo(() => navigationByRole[user?.role] ?? [], [user?.role]);
  const notifications = notificationsByRole[user?.role] ?? [];
  const unreadNotifications = useMemo(
    () => notifications.filter((item) => !readNotificationHrefs.has(item.href)),
    [notifications, readNotificationHrefs],
  );

  useEffect(() => {
    if (!user?.role) return;
    setReadNotificationHrefs(loadReadNotifications(user.role));
  }, [user?.role]);

  function markNotificationsRead(hrefs) {
    if (!user?.role || hrefs.length === 0) return;
    setReadNotificationHrefs((current) => {
      const next = new Set(current);
      for (const href of hrefs) next.add(href);
      saveReadNotifications(user.role, next);
      return next;
    });
  }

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
      <header className="topbar">
        <div className="topbar-top">
          <Link href={defaultRouteByRole[user.role]} className="brand">
            <span className="brand-mark">
              <BrandMark size={34} />
            </span>
            <div className="brand-copy">
              <strong><span>VINYL</span>STUDIO<sup>BY</sup></strong>
              <span>Team</span>
            </div>
          </Link>
          <SiteSearch />
          <div className="topbar-actions" ref={profileRef}>
            <div className="topbar-context"><span>Вы вошли как</span><strong>{roleLabels[user.role]}</strong></div>
            <div className="topbar-popover-anchor">
              <button
                className="icon-button notification-button"
                type="button"
                aria-label="Уведомления"
                aria-expanded={notificationsOpen}
                onClick={() => {
                  setNotificationsOpen((value) => {
                    const next = !value;
                    if (next) markNotificationsRead(notifications.map((item) => item.href));
                    return next;
                  });
                  setProfileOpen(false);
                }}
              >
                <Icon name="bell" />
                {unreadNotifications.length > 0 && (
                  <span className="notification-count">{unreadNotifications.length}</span>
                )}
              </button>
              {notificationsOpen && (
                <div className="topbar-popover notification-popover">
                  <div className="popover-heading">
                    <strong>Что требует внимания</strong>
                    <span>{unreadNotifications.length}</span>
                  </div>
                  {notifications.map((item) => (
                    <Link
                      key={item.href}
                      href={item.href}
                      onClick={() => {
                        markNotificationsRead([item.href]);
                        setNotificationsOpen(false);
                      }}
                    >
                      <span className={`notification-dot${readNotificationHrefs.has(item.href) ? " is-read" : ""}`} />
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
                aria-label={`Профиль: ${roleLabels[user.role]}`}
                aria-expanded={profileOpen}
                onClick={() => {
                  setProfileOpen((value) => !value);
                  setNotificationsOpen(false);
                }}
              >
                {userInitials(roleLabels[user.role])}
              </button>
              {profileOpen && (
                <div className="topbar-popover profile-popover">
                  <div className="profile-popover-user">
                    <span className="avatar">{userInitials(roleLabels[user.role])}</span>
                    <span><strong>{roleLabels[user.role]}</strong></span>
                  </div>
                  <Link href="/profile" onClick={() => setProfileOpen(false)}><Icon name="profile" size={17} /> Профиль</Link>
                  <button type="button" onClick={signOut}><Icon name="logout" size={17} /> Выйти</button>
                </div>
              )}
            </div>
          </div>
        </div>
        <nav className="tab-strip" aria-label="Основная навигация">
          {navigation.map((item) => {
            const active = isNavigationActive(pathname, item);
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`tab-link ${active ? "tab-link-active" : ""}`}
                aria-current={active ? "page" : undefined}
                aria-label={`${item.label}. ${item.description}`}
                title={item.description}
              >
                <Icon name={item.icon} size={17} />
                <span>{item.label}</span>
              </Link>
            );
          })}
        </nav>
      </header>

      <div className="app-body">
        <NewsFeed />
        <div className="app-main">{children}</div>
      </div>
    </div>
  );
}
