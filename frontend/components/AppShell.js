"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  DemoRole,
  canAccessRoute,
  canApproveRegistrations,
  defaultRouteByRole,
  roleLabels,
  userInitials,
} from "@/lib/auth/demoAuth";
import { developmentRepository } from "@/lib/api/repository";
import { useFeatureFlags } from "@/components/FeatureFlags";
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
    { href: "/assistant", label: "AI-наставник", description: "Вопросы по учебным материалам", icon: "spark" },
  ],
  [DemoRole.MASTER]: [
    { href: "/reviews", label: "Проверка работ", description: "Практические работы сотрудников", icon: "check" },
    { href: "/team", label: "Команда", description: "Сотрудники и их прогресс", icon: "users" },
    { href: "/practice-requests", label: "Запросы на практику", description: "Создание и обработка запросов", icon: "clock" },
    { href: "/learning", label: "Обучение", description: "Курсы и материалы команды", icon: "book" },
    { href: "/assistant", label: "AI-наставник", description: "Вопросы по учебным материалам", icon: "spark" },
  ],
  [DemoRole.HR]: [
    { href: "/hr", label: "Сотрудники", description: "Команда, развитие и запросы на практику", icon: "users", exact: true },
    { href: "/hr/stages", label: "Этапы", description: "Этапы развития и их порядок", icon: "stage" },
    { href: "/hr/coefficients", label: "Коэффициенты", description: "Шкала и названия коэффициентов", icon: "history" },
    { href: "/audit", label: "Аудит", description: "История действий и изменений", icon: "history" },
    { href: "/learning", label: "Обучение", description: "Каталог, курсы, материалы, навыки и тесты", icon: "book" },
    { href: "/assistant", label: "AI-наставник", description: "Вопросы по учебным материалам", icon: "spark" },
  ],
  [DemoRole.ADMIN]: [
    { href: "/admin", label: "Администрирование", description: "Обзор и управление платформой", icon: "shield", exact: true },
    { href: "/hr", label: "Сотрудники", description: "Команда, развитие и запросы на практику", icon: "users", exact: true },
    { href: "/hr/stages", label: "Этапы", description: "Этапы развития и их порядок", icon: "stage" },
    { href: "/hr/coefficients", label: "Коэффициенты", description: "Шкала и названия коэффициентов", icon: "history" },
    { href: "/audit", label: "Аудит", description: "История действий и изменений", icon: "history" },
    { href: "/learning", label: "Обучение", description: "Каталог, курсы, материалы, навыки и тесты", icon: "book" },
    { href: "/assistant", label: "AI-наставник", description: "Вопросы по учебным материалам", icon: "spark" },
  ],
  [DemoRole.STUDENT]: [
    { href: "/my-program", label: "Моя программа", description: "Этап, куратор и задания практикума", icon: "stage", exact: true },
    { href: "/learning", label: "Обучение", description: "Теоретическая часть программы", icon: "book" },
    { href: "/assistant", label: "AI-наставник", description: "Вопросы по учебным материалам", icon: "spark" },
  ],
  [DemoRole.CURATOR]: [
    { href: "/my-stage", label: "Прогресс", description: "Текущий этап и следующий шаг", icon: "stage" },
    { href: "/my-practice", label: "Практика", description: "Мои задания и результаты", icon: "history" },
    { href: "/learning", label: "Обучение", description: "Курсы, уроки и тесты", icon: "book" },
    { href: "/assistant", label: "AI-наставник", description: "Вопросы по учебным материалам", icon: "spark" },
    { href: "/curator", label: "Мои студенты", description: "Поток, этапы и задания практикума", icon: "users", exact: true },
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
    { href: "/admin/catalog", text: "Откройте каталог материалов" },
    { href: "/admin/users", text: "Управляйте учётными записями" },
    { href: "/admin/tests", text: "Проверьте настройки опубликованных тестов" },
  ],
  [DemoRole.STUDENT]: [
    { href: "/my-program", text: "Проверьте задания практикума от куратора" },
  ],
  [DemoRole.CURATOR]: [
    { href: "/curator", text: "Проверьте отправленные задания студентов" },
  ],
});

const READ_NOTIFICATIONS_KEY = "wrapper-read-notifications";

function loadReadNotifications(ownerId) {
  if (typeof window === "undefined") return new Set();
  try {
    const raw = window.localStorage.getItem(`${READ_NOTIFICATIONS_KEY}:${ownerId}`);
    return new Set(raw ? JSON.parse(raw) : []);
  } catch {
    return new Set();
  }
}

function saveReadNotifications(ownerId, hrefs) {
  if (typeof window === "undefined") return;
  window.localStorage.setItem(`${READ_NOTIFICATIONS_KEY}:${ownerId}`, JSON.stringify([...hrefs]));
}

function notificationKey(item) {
  return item.id ?? item.href;
}

function isNavigationActive(pathname, item) {
  if (item.exact) {
    if (pathname === item.href) return true;
    // /hr stays active on employee cards (/hr/EMP-01) and /hr/new, but not on sibling sections.
    if (item.href === "/hr") {
      if (pathname === "/hr/new") return true;
      const match = pathname.match(/^\/hr\/([^/]+)$/);
      if (!match) return false;
      const reserved = new Set(["stages", "coefficients", "learning", "materials", "skills", "registrations", "new"]);
      return !reserved.has(match[1]);
    }
    return false;
  }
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
  const featureFlags = useFeatureFlags();
  const [profileOpen, setProfileOpen] = useState(false);
  const [notificationsOpen, setNotificationsOpen] = useState(false);
  const [mobileNavigationOpen, setMobileNavigationOpen] = useState(false);
  const [readNotificationHrefs, setReadNotificationHrefs] = useState(() => new Set());
  const [sentNotifications, setSentNotifications] = useState([]);
  const profileRef = useRef(null);
  const isLogin = pathname.startsWith("/login") || pathname.startsWith("/register");
  const notificationOwnerId = user?.id ?? user?.role;
  const navigation = useMemo(() => {
    const items = navigationByRole[user?.role] ?? [];
    let next = items;
    if (user?.role === DemoRole.EMPLOYEE) {
      const capabilityItems = [];
      if (user.isMentor) {
        capabilityItems.push(
          { href: "/reviews", label: "Проверка работ", description: "Практические работы закреплённых сотрудников", icon: "check" },
          { href: "/team", label: "Моя команда", description: "Закреплённые сотрудники, их прогресс и запросы на практику", icon: "users" },
        );
      }
      if (user.isCurator) {
        capabilityItems.push({ href: "/curator", label: "Мои студенты", description: "Поток, этапы и задания практикума", icon: "users", exact: true });
      }
      next = [...items, ...capabilityItems];
    }
    if (canApproveRegistrations(user)) {
      next = [
        { href: "/approvals", label: "Одобрение доступа", description: "Заявки на вход на сайт", icon: "check", exact: true },
        ...next,
      ];
    }
    return next.filter((item) => {
      if (item.href === "/practice-requests" && !featureFlags.practiceRequestsBoard) return false;
      if (item.href === "/admin/tests" && !featureFlags.learningTests) return false;
      return true;
    });
  }, [featureFlags.learningTests, featureFlags.practiceRequestsBoard, user]);
  const notifications = useMemo(() => {
    const roleNotifications = user?.role === DemoRole.CURATOR
      ? [...notificationsByRole[DemoRole.EMPLOYEE], ...notificationsByRole[DemoRole.CURATOR]]
      : (notificationsByRole[user?.role] ?? []);
    return [
      ...sentNotifications,
      ...roleNotifications
        .filter((item) => !(item.href === "/admin/tests" && !featureFlags.learningTests))
        .map((item) => ({ ...item, id: `system:${item.href}` })),
    ];
  }, [featureFlags.learningTests, sentNotifications, user?.role]);
  const unreadNotifications = useMemo(
    () => notifications.filter((item) => !readNotificationHrefs.has(notificationKey(item))),
    [notifications, readNotificationHrefs],
  );

  useEffect(() => {
    if (!notificationOwnerId) return;
    setReadNotificationHrefs(loadReadNotifications(notificationOwnerId));
    if (user.role !== DemoRole.EMPLOYEE) {
      setSentNotifications([]);
      return;
    }
    let active = true;
    function refresh() {
      developmentRepository.getNotifications("employee", user.id)
        .then((response) => { if (active) setSentNotifications(response.data.items ?? []); })
        .catch(() => { if (active) setSentNotifications([]); });
    }
    // The layout mounts once per login and never remounts on navigation, so without
    // polling a notification an HR sends mid-session would never reach an already-open tab.
    refresh();
    const interval = setInterval(refresh, 30000);
    return () => { active = false; clearInterval(interval); };
  }, [notificationOwnerId, user?.role, user?.id]);

  function markNotificationsRead(hrefs) {
    if (!notificationOwnerId || hrefs.length === 0) return;
    setReadNotificationHrefs((current) => {
      const next = new Set(current);
      for (const href of hrefs) next.add(href);
      saveReadNotifications(notificationOwnerId, next);
      return next;
    });
  }

  function toggleNotifications() {
    const nextOpen = !notificationsOpen;
    setNotificationsOpen(nextOpen);
    setProfileOpen(false);
    if (nextOpen) markNotificationsRead(notifications.map(notificationKey));
  }

  useEffect(() => {
    if (isReady && !user && !isLogin) {
      router.replace(`/login?next=${encodeURIComponent(pathname)}`);
    }
  }, [isLogin, isReady, pathname, router, user]);

  useEffect(() => {
    setMobileNavigationOpen(false);
  }, [pathname]);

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
  if (!canAccessRoute(pathname, user.role, user)) return <AccessDenied user={user} />;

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
          <SiteSearch />
          <div className="topbar-actions" ref={profileRef}>
            <button
              className="icon-button mobile-navigation-toggle"
              type="button"
              aria-label={mobileNavigationOpen ? "Закрыть меню" : "Открыть меню"}
              aria-expanded={mobileNavigationOpen}
              aria-controls="mobile-main-navigation"
              onClick={() => {
                setMobileNavigationOpen((value) => !value);
                setNotificationsOpen(false);
                setProfileOpen(false);
              }}
            >
              <Icon name={mobileNavigationOpen ? "close" : "menu"} />
            </button>
            <div className="topbar-popover-anchor">
              <button
                className="icon-button notification-button"
                type="button"
                aria-label="Уведомления"
                aria-expanded={notificationsOpen}
                onClick={toggleNotifications}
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
                      key={notificationKey(item)}
                      href={item.href}
                      onClick={() => {
                        markNotificationsRead([notificationKey(item)]);
                        setNotificationsOpen(false);
                      }}
                    >
                      <span className={`notification-dot${readNotificationHrefs.has(notificationKey(item)) ? " is-read" : ""}`} />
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
                    <span>
                      <strong>{roleLabels[user.role]}</strong>
                      {user.testMode && <small>Тестовый режим</small>}
                    </span>
                  </div>
                  <Link href="/profile" onClick={() => setProfileOpen(false)}><Icon name="profile" size={17} /> Профиль{user.testMode ? " и роли" : ""}</Link>
                  <button type="button" onClick={signOut}><Icon name="logout" size={17} /> Выйти</button>
                </div>
              )}
            </div>
          </div>
        </div>
        {mobileNavigationOpen && (
          <nav id="mobile-main-navigation" className="mobile-navigation" aria-label="Мобильная навигация">
            {navigation.map((item) => {
              const active = isNavigationActive(pathname, item);
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  className={active ? "is-active" : ""}
                  aria-current={active ? "page" : undefined}
                >
                  <Icon name={item.icon} size={18} />
                  <span>
                    <strong>{item.label}</strong>
                    <small>{item.description}</small>
                  </span>
                  <Icon name="chevron" size={15} />
                </Link>
              );
            })}
          </nav>
        )}
      </header>

      <div className="app-body">
        <NewsFeed />
        <div className="app-main">{children}</div>
      </div>
    </div>
  );
}
