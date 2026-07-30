"use client";

import { createContext, useContext, useEffect, useMemo, useState } from "react";
import { authenticateDemoAccount } from "@/lib/auth/demoAuth";
import { developmentRepository, repositoryAuthMode } from "@/lib/api/repository";

const SESSION_KEY = "wrapper-demo-session-v1";
const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  const [isReady, setIsReady] = useState(false);

  useEffect(() => {
    let active = true;
    async function restore() {
      try {
        if (repositoryAuthMode === "api_session") {
          const session = await developmentRepository.getSession();
          const restoredUser = await enrichSessionUser(session.data.user);
          if (restoredUser.blocked) {
            await developmentRepository.logout();
          } else if (active) {
            setUser(restoredUser);
          }
          return;
        }
        const stored = window.localStorage.getItem(SESSION_KEY);
        if (stored) {
          const parsed = JSON.parse(stored);
          if (parsed?.id && parsed?.role && parsed?.displayName) {
            if (["master", "curator"].includes(parsed.role)) {
              window.localStorage.removeItem(SESSION_KEY);
            } else if (parsed.role === "employee") {
              const employee = (await developmentRepository.getEmployee(parsed.id)).data;
              if (employee.access?.blocked || employee.learningAccessBlocked) {
                window.localStorage.removeItem(SESSION_KEY);
              } else if (active) {
                const restoredUser = {
                  ...parsed,
                  isMentor: Boolean(employee.isMentor),
                  isCurator: Boolean(employee.isCurator),
                  menteeIds: employee.menteeIds ?? [],
                  curatedStudentIds: employee.curatedStudentIds ?? [],
                };
                window.localStorage.setItem(SESSION_KEY, JSON.stringify(restoredUser));
                setUser(restoredUser);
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
    if (repositoryAuthMode === "api_session") {
      const session = await developmentRepository.login(email, password);
      const nextUser = await enrichSessionUser(session.data.user);
      if (nextUser.blocked) {
        await developmentRepository.logout();
        return nextUser;
      }
      setUser(nextUser);
      return nextUser;
    }
    const authenticatedUser = authenticateDemoAccount(email)
      ?? await developmentRepository.loginRegisteredStudent?.(email, password);
    if (!authenticatedUser) return null;
    let nextUser = authenticatedUser;
    if (authenticatedUser.role === "employee") {
      const employee = (await developmentRepository.getEmployee(authenticatedUser.id)).data;
      if (employee.access?.blocked || employee.learningAccessBlocked) {
        return { blocked: true, reason: employee.access?.reason || "Доступ сотрудника заблокирован HR." };
      }
      nextUser = {
        ...authenticatedUser,
        isMentor: Boolean(employee.isMentor),
        isCurator: Boolean(employee.isCurator),
        menteeIds: employee.menteeIds ?? [],
        curatedStudentIds: employee.curatedStudentIds ?? [],
      };
    }
    window.localStorage.setItem(SESSION_KEY, JSON.stringify(nextUser));
    setUser(nextUser);
    return nextUser;
  }

  async function logout() {
    if (repositoryAuthMode === "api_session") {
      try {
        await developmentRepository.logout();
      } catch {
        // The local session is still cleared when the backend is unavailable.
      }
    }
    window.localStorage.removeItem(SESSION_KEY);
    setUser(null);
  }

  const value = useMemo(() => ({ user, isReady, login, logout }), [user, isReady]);
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

async function enrichSessionUser(account) {
  const sessionUser = {
    id: account.id,
    email: account.email,
    role: account.role,
    displayName: account.displayName,
    linkedEmployeeId: account.linkedEmployeeId ?? "",
  };
  const employeeID = account.linkedEmployeeId || (account.role === "employee" ? account.id : "");
  if (!employeeID) return sessionUser;
  const employee = (await developmentRepository.getEmployee(employeeID)).data;
  if (employee.access?.blocked || employee.learningAccessBlocked) {
    return {
      blocked: true,
      reason: employee.access?.reason || "Доступ сотрудника заблокирован HR.",
    };
  }
  return {
    ...sessionUser,
    isMentor: Boolean(employee.isMentor),
    isCurator: Boolean(employee.isCurator),
    menteeIds: employee.menteeIds ?? [],
    curatedStudentIds: employee.curatedStudentIds ?? [],
  };
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) throw new Error("useAuth должен использоваться внутри AuthProvider");
  return context;
}
