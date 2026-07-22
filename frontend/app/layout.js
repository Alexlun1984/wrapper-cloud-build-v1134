import "./globals.css";
import { AppShell } from "@/components/AppShell";

export const metadata = {
  title: "Развитие оклейщика — stub",
  description: "Статический прототип платформы развития оклейщика автомобилей",
};

export default function RootLayout({ children }) {
  return (
    <html lang="ru">
      <body>
        <AppShell>{children}</AppShell>
      </body>
    </html>
  );
}
