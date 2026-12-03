import {getPlayerUser} from '@/app/player-identity';
import {LanguageSelector} from "@/components/language-provider";
import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "터치라인 매니저 26/27",
  description: "당신의 전술, 당신의 구단. 오리지널 선수단과 함께하는 26/27 축구 매니지먼트 게임.",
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
