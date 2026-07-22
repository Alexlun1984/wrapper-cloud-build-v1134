"use client";

import { useState } from "react";
import { Icon } from "./Icons";

export function DemoAction({ label = "Создать запрос", message = "Демо-запрос создан локально. В API ничего не отправлено." }) {
  const [done, setDone] = useState(false);
  return (
    <div className="demo-action">
      <button className="button button-primary" type="button" onClick={() => setDone(true)} disabled={done}>
        {done ? "Демо-действие выполнено" : label}<Icon name={done ? "check" : "arrow"} size={17} />
      </button>
      {done && <p className="local-notice" role="status"><span className="demo-dot" />{message}</p>}
    </div>
  );
}
