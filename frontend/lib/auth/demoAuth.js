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
    id: "EMP-011",
    email: "employee@wrapper.local",
    role: DemoRole.EMPLOYEE,
    displayName: "Смирнов Вячеслав Игоревич",
    branchId: "MSQ-01",
  },
  {
    id: "EMP-040",
    email: "master@wrapper.local",
    role: DemoRole.MASTER,
    displayName: "Орлов Денис Сергеевич",
    branchId: "MSQ-01",
  },
  {
    id: "HR-01",
    email: "hr@wrapper.local",
    role: DemoRole.HR,
    displayName: "Елена Соколова",
    branchId: "MSQ-01",
  },
  {
    id: "ADMIN-01",
    email: "admin@wrapper.local",
    role: DemoRole.ADMIN,
    displayName: "Администратор",
    branchId: "MSQ-01",
  },
  {
    id: "STUDENT-01",
    email: "student@wrapper.local",
    role: DemoRole.STUDENT,
    displayName: "Дмитрий Волков",
    branchId: "MSQ-01",
  },
  {
    id: "EMP-036",
    email: "curator@wrapper.local",
    role: DemoRole.CURATOR,
    displayName: "Козлов Денис Васильевич",
    branchId: "MSQ-01",
  },
]);

/** Roles available to invite-approved testers while the product is in feedback mode. */
export const testModeAccounts = demoAccounts;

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
 */
export function authenticateDemoAccount(email) {
  const normalizedEmail = email.trim().toLowerCase();
  const account = demoAccounts.find((item) => item.email === normalizedEmail);
  if (!account) return null;
  return account;
}

/**
 * @param {string} pathname
 * @param {string} role
 */
export function canAccessRoute(pathname, role, capabilities = {}) {
  if (pathname === "/" || pathname.startsWith("/login") || pathname.startsWith("/register")) return true;
  if (
    pathname === "/approvals"
    || pathname.startsWith("/approvals/")
    || pathname === "/hr/registrations"
    || pathname.startsWith("/hr/registrations/")
  ) {
    return canApproveRegistrations({ ...capabilities, role });
  }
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

export function canApproveRegistrations(user) {
  if (!user) return false;
  const email = String(user.testerEmail || user.email || "").trim().toLowerCase();
  if (!email) return false;
  const configured = (process.env.NEXT_PUBLIC_REGISTRATION_APPROVER_EMAILS ?? "marsianinp6@gmail.com")
    .split(",")
    .map((item) => item.trim().toLowerCase())
    .filter(Boolean);
  return configured.includes(email);
}

/** @param {string} displayName */
export function userInitials(displayName) {
  const parts = displayName.trim().split(/\s+/).filter(Boolean);
  if (parts.length > 1) return parts.slice(0, 2).map((item) => item[0]).join("").toUpperCase();
  const suffix = displayName.match(/\d+$/)?.[0];
  return suffix ? suffix.slice(-2) : displayName.slice(0, 2).toUpperCase();
}
