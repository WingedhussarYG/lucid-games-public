import {getPlayerUser} from '@/app/player-identity';
import {LanguageSelector} from "@/components/language-provider";
import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "피트 매니저 | PIT MANAGER",
  description: "레이스 전략과 드라이버 계약, 차량 개발을 지휘하는 GP1 팀 매니지먼트 게임",
  icons: {
    icon: "/favicon.svg",
    shortcut: "/favicon.svg",
  },
};

export default async function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="ko">
      <body className="antialiased"><LanguageSelector signedIn={!!(await getPlayerUser())}/>{children}</body>
    </html>
  );
}
