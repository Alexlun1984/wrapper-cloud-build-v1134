// @ts-check

export const DemoRole = Object.freeze({
  EMPLOYEE: "employee",
  MASTER: "master",
  HR: "hr",
  ADMIN: "admin",
  STUDENT: "student",
  CURATOR: "curator",
});

export const roleLabels = Object.freeze({
  [DemoRole.EMPLOYEE]: "Сотрудник",
  [DemoRole.MASTER]: "Наставник",
  [DemoRole.HR]: "HR",
  [DemoRole.ADMIN]: "Администратор",
  [DemoRole.STUDENT]: "Студент",
  [DemoRole.CURATOR]: "Куратор",
});

export const demoAccounts = Object.freeze([
  {
    id: "EMP-TEST-002",
    email: "employee@wrapper.local",
    password: "Employee2026!",
    role: DemoRole.EMPLOYEE,
    displayName: "Алексей Морозов",
    branchId: "MSQ-01",
  },
  {
    id: "HR-01",
    email: "hr@wrapper.local",
    password: "Hr2026!",
    role: DemoRole.HR,
    displayName: "Елена Соколова",
    branchId: "MSQ-01",
  },
  {
    id: "ADMIN-01",
    email: "admin@wrapper.local",
    password: "Admin2026!",
    role: DemoRole.ADMIN,
    displayName: "Администратор",
    branchId: "MSQ-01",
  },
  {
    id: "STUDENT-01",
    email: "student@wrapper.local",
    password: "Student2026!",
    role: DemoRole.STUDENT,
    displayName: "Дмитрий Волков",
    branchId: "MSQ-01",
  },
]);

const routeRules = Object.freeze([
  { prefix: "/news", roles: [DemoRole.EMPLOYEE, DemoRole.MASTER, DemoRole.HR, DemoRole.ADMIN, DemoRole.STUDENT, DemoRole.CURATOR] },
  { prefix: "/my-stage", roles: [DemoRole.EMPLOYEE, DemoRole.CURATOR] },
  { prefix: "/my-practice", roles: [DemoRole.EMPLOYEE, DemoRole.CURATOR] },
  { prefix: "/reviews", roles: [DemoRole.MASTER] },
  { prefix: "/team", roles: [DemoRole.MASTER] },
  { prefix: "/practice-requests", roles: [DemoRole.MASTER, DemoRole.HR, DemoRole.ADMIN] },
  { prefix: "/admin", roles: [DemoRole.ADMIN] },
  { prefix: "/hr", roles: [DemoRole.HR, DemoRole.ADMIN] },
  { prefix: "/audit", roles: [DemoRole.HR, DemoRole.ADMIN] },
  { prefix: "/practice", roles: [DemoRole.EMPLOYEE, DemoRole.MASTER, DemoRole.HR, DemoRole.ADMIN, DemoRole.CURATOR] },
  { prefix: "/learning", roles: [DemoRole.EMPLOYEE, DemoRole.MASTER, DemoRole.HR, DemoRole.ADMIN, DemoRole.STUDENT, DemoRole.CURATOR] },
  { prefix: "/assistant", roles: [DemoRole.EMPLOYEE, DemoRole.MASTER, DemoRole.HR, DemoRole.ADMIN, DemoRole.STUDENT, DemoRole.CURATOR] },
  { prefix: "/my-program", roles: [DemoRole.STUDENT] },
  { prefix: "/curator", roles: [DemoRole.CURATOR, DemoRole.HR, DemoRole.ADMIN] },
  { prefix: "/profile", roles: [DemoRole.EMPLOYEE, DemoRole.MASTER, DemoRole.HR, DemoRole.ADMIN, DemoRole.STUDENT, DemoRole.CURATOR] },
]);

export const defaultRouteByRole = Object.freeze({
  [DemoRole.EMPLOYEE]: "/my-stage",
  [DemoRole.MASTER]: "/reviews",
  [DemoRole.HR]: "/hr",
  [DemoRole.ADMIN]: "/admin",
  [DemoRole.STUDENT]: "/my-program",
  [DemoRole.CURATOR]: "/curator",
});

/**
 * @param {string} email
 * @param {string} password
 */
export function authenticateDemoAccount(email, password) {
  const normalizedEmail = email.trim().toLowerCase();
  const account = demoAccounts.find((item) => item.email === normalizedEmail && item.password === password);
  if (!account) return null;
  const { password: _password, ...sessionUser } = account;
  return sessionUser;
}

/**
 * @param {string} pathname
 * @param {string} role
 */
export function canAccessRoute(pathname, role, capabilities = {}) {
  if (pathname === "/" || pathname.startsWith("/login")) return true;
  if (pathname === "/curator" || pathname.startsWith("/curator/")) {
    return [DemoRole.HR, DemoRole.ADMIN, DemoRole.CURATOR].includes(role)
      || (role === DemoRole.EMPLOYEE && capabilities.isCurator === true);
  }
  if (["/reviews", "/team", "/practice-requests"].some((prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`))) {
    if (role === DemoRole.EMPLOYEE) return capabilities.isMentor === true;
  }
  const rule = routeRules.find((item) => pathname === item.prefix || pathname.startsWith(`${item.prefix}/`));
  return Boolean(rule?.roles.includes(role));
}

/** @param {string} displayName */
export function userInitials(displayName) {
  const parts = displayName.trim().split(/\s+/).filter(Boolean);
  if (parts.length > 1) return parts.slice(0, 2).map((item) => item[0]).join("").toUpperCase();
  const suffix = displayName.match(/\d+$/)?.[0];
  return suffix ? suffix.slice(-2) : displayName.slice(0, 2).toUpperCase();
}
