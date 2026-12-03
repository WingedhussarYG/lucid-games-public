import type { Metadata } from "next";
import "./globals.css";
import {UiLocaleProvider,UiText} from "@/components/i18n/locale-provider";

export const metadata: Metadata = {
  title: "청해의 항로 | 항해 RPG",
  description: "리스본에서 시작하는 당신의 항해. 교역, 탐험, 해전과 함대 성장.",
  other: {
    "codex-preview": "development",
  },
  icons: {
    icon: "/favicon.svg",
    shortcut: "/favicon.svg",
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="ko">
      <body className="antialiased"><UiLocaleProvider>{children}</UiLocaleProvider></body>
    </html>
  );
}
