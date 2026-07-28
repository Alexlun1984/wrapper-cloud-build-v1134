import test from "node:test";
import assert from "node:assert/strict";
import {
  authenticateDemoAccount,
  canAccessRoute,
  defaultRouteByRole,
  userInitials,
} from "../lib/auth/demoAuth.js";

test("демонстрационная учётная запись возвращается без пароля", () => {
  const user = authenticateDemoAccount(" HR@WRAPPER.LOCAL ", "Hr2026!");
  assert.equal(user.id, "HR-01");
  assert.equal(user.role, "hr");
  assert.equal("password" in user, false);
  assert.equal(authenticateDemoAccount("hr@wrapper.local", "wrong"), null);
  assert.equal(authenticateDemoAccount("master@wrapper.local", "Master2026!"), null);
  assert.equal(authenticateDemoAccount("curator@wrapper.local", "Curator2026!"), null);
});

test("маршруты ограничены ролью", () => {
  assert.equal(canAccessRoute("/my-stage", "employee"), true);
  assert.equal(canAccessRoute("/curator", "employee"), false);
  assert.equal(canAccessRoute("/curator", "employee", { isCurator: true }), true);
  assert.equal(canAccessRoute("/reviews", "employee"), false);
  assert.equal(canAccessRoute("/reviews", "employee", { isMentor: true }), true);
  assert.equal(canAccessRoute("/practice/PT-1", "employee"), true);
  assert.equal(canAccessRoute("/hr", "employee"), false);
  assert.equal(canAccessRoute("/reviews", "master"), true);
  assert.equal(canAccessRoute("/audit", "master"), false);
  assert.equal(canAccessRoute("/hr/EMP-1", "hr"), true);
  assert.equal(canAccessRoute("/practice/PT-1", "hr"), true);
  assert.equal(canAccessRoute("/learning/course", "hr"), true);
  assert.equal(canAccessRoute("/admin", "hr"), false);
  assert.equal(canAccessRoute("/admin/users", "admin"), true);
  assert.equal(canAccessRoute("/hr", "admin"), true);
  assert.equal(defaultRouteByRole.admin, "/admin");
  assert.equal(defaultRouteByRole.master, "/reviews");
});

test("инициалы устойчивы для синтетических и обычных имён", () => {
  assert.equal(userInitials("Сотрудник-02"), "02");
  assert.equal(userInitials("Анна Петрова"), "АП");
});
