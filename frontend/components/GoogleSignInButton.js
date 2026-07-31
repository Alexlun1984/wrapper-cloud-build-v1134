"use client";

import { useEffect, useRef, useState } from "react";

const GIS_SCRIPT = "https://accounts.google.com/gsi/client";

/**
 * Renders Google Identity Services button when NEXT_PUBLIC_GOOGLE_OAUTH_CLIENT_ID is set.
 * @param {{ onCredential: (credential: string) => void | Promise<void>, disabled?: boolean, label?: string }} props
 */
export function GoogleSignInButton({ onCredential, disabled = false, label = "Войти через Google" }) {
  const clientId = (process.env.NEXT_PUBLIC_GOOGLE_OAUTH_CLIENT_ID ?? "").trim();
  const hostRef = useRef(null);
  const [error, setError] = useState("");
  const [ready, setReady] = useState(false);

  useEffect(() => {
    if (!clientId || disabled) return undefined;
    let cancelled = false;

    function renderButton() {
      if (cancelled || !hostRef.current || !window.google?.accounts?.id) return;
      hostRef.current.innerHTML = "";
      window.google.accounts.id.initialize({
        client_id: clientId,
        callback: async (response) => {
          if (!response?.credential) {
            setError("Google не вернул credential.");
            return;
          }
          setError("");
          await onCredential(response.credential);
        },
        auto_select: false,
        cancel_on_tap_outside: true,
      });
      window.google.accounts.id.renderButton(hostRef.current, {
        type: "standard",
        theme: "outline",
        size: "large",
        text: "continue_with",
        shape: "rectangular",
        width: 360,
        locale: "ru",
      });
      setReady(true);
    }

    const existing = document.querySelector(`script[src="${GIS_SCRIPT}"]`);
    if (existing) {
      if (window.google?.accounts?.id) renderButton();
      else existing.addEventListener("load", renderButton, { once: true });
      return () => { cancelled = true; };
    }

    const script = document.createElement("script");
    script.src = GIS_SCRIPT;
    script.async = true;
    script.onload = renderButton;
    script.onerror = () => setError("Не удалось загрузить Google Identity Services.");
    document.head.appendChild(script);
    return () => { cancelled = true; };
  }, [clientId, disabled, onCredential]);

  if (!clientId) {
    return null;
  }

  return (
    <div className="google-signin">
      <div ref={hostRef} className="google-signin-host" aria-label={label} />
      {!ready && !error && <p className="cell-subtitle">Загружаем вход Google…</p>}
      {error && <div className="form-notice notice-error" role="alert">{error}</div>}
      <p className="cell-subtitle">После входа через Google доступ всё равно должен одобрить HR.</p>
    </div>
  );
}
