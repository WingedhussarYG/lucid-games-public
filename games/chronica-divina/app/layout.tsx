import type { Metadata } from "next";
import "./globals.css";
import {LanguageProvider} from "@/components/localisation";

export const metadata: Metadata = {
  title: "신성 연대기 · Chronica Divina",
  description: "별 사이의 교역에서 은하 제국까지. 탐사·개척·외교·전투가 이어지는 우주 전략 게임.",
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
      <body className="antialiased"><LanguageProvider>{children}</LanguageProvider></body>
    </html>
  );
}
