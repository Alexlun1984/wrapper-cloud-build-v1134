"use client";

import { useEffect } from "react";
import { Icon } from "./Icons";

export function ToastNotice({ message, kind = "success", onClose }) {
  useEffect(() => {
    if (!message || !onClose) return undefined;
    const timer = window.setTimeout(onClose, 3600);
    return () => window.clearTimeout(timer);
  }, [message, onClose]);

  if (!message) return null;

  return (
    <div className={`app-toast app-toast-${kind}`} role={kind === "error" ? "alert" : "status"}>
      <span className="app-toast-icon">
        <Icon name={kind === "error" ? "alert" : "check"} size={17} />
      </span>
      <span>{message}</span>
      {onClose && (
        <button type="button" onClick={onClose} aria-label="Закрыть уведомление">
          ×
        </button>
      )}
    </div>
  );
}
