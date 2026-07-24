"use client";

import { createContext, useContext, useEffect, useMemo, useState } from "react";
import { authenticateDemoAccount } from "@/lib/auth/demoAuth";
import { developmentRepository } from "@/lib/api/repository";

const SESSION_KEY = "wrapper-demo-session-v1";
const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  const [isReady, setIsReady] = useState(false);

  useEffect(() => {
    let active = true;
    async function restore() {
      try {
        const stored = window.localStorage.getItem(SESSION_KEY);
        if (stored) {
          const parsed = JSON.parse(stored);
          if (parsed?.id && parsed?.role && parsed?.displayName) {
            if (parsed.role === "employee") {
              const employee = (await developmentRepository.getEmployee(parsed.id)).data;
              if (employee.access?.blocked || employee.learningAccessBlocked) {
                window.localStorage.removeItem(SESSION_KEY);
              } else if (active) {
                setUser(parsed);
              }
            } else if (active) {
              setUser(parsed);
            }
          }
        }
      } catch {
        window.localStorage.removeItem(SESSION_KEY);
      } finally {
        if (active) setIsReady(true);
      }
    }
    restore();
    return () => { active = false; };
  }, []);

  async function login(email, password) {
    const nextUser = authenticateDemoAccount(email, password);
    if (!nextUser) return null;
    if (nextUser.role === "employee") {
      const employee = (await developmentRepository.getEmployee(nextUser.id)).data;
      if (employee.access?.blocked || employee.learningAccessBlocked) {
        return { blocked: true, reason: employee.access?.reason || "Доступ сотрудника заблокирован HR." };
      }
    }
    window.localStorage.setItem(SESSION_KEY, JSON.stringify(nextUser));
    setUser(nextUser);
    return nextUser;
  }

  function logout() {
    window.localStorage.removeItem(SESSION_KEY);
    setUser(null);
  }

  const value = useMemo(() => ({ user, isReady, login, logout }), [user, isReady]);
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) throw new Error("useAuth должен использоваться внутри AuthProvider");
  return context;
}
