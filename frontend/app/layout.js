import "./globals.css";
import localFont from "next/font/local";
import { AppShell } from "@/components/AppShell";
import { AuthProvider } from "@/components/AuthProvider";

const openSans = localFont({
  src: "./fonts/OpenSans-Variable.ttf",
  variable: "--font-body",
  weight: "300 800",
  display: "swap",
});

const firaSans = localFont({
  src: [
    { path: "./fonts/FiraSans-Regular.ttf", weight: "400", style: "normal" },
    { path: "./fonts/FiraSans-SemiBold.ttf", weight: "600", style: "normal" },
    { path: "./fonts/FiraSans-ExtraBold.ttf", weight: "800", style: "normal" },
  ],
  variable: "--font-heading",
  display: "swap",
});

export const metadata = {
  title: "VinylStudio — обучение и практика",
  description: "Рабочее пространство для развития специалистов по оклейке автомобилей",
};

export default function RootLayout({ children }) {
  return (
    <html lang="ru">
      <body className={`${openSans.variable} ${firaSans.variable}`}>
        <AuthProvider>
          <AppShell>{children}</AppShell>
        </AuthProvider>
      </body>
    </html>
  );
}
