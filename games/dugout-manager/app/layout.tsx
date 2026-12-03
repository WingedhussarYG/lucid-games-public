import {getPlayerUser} from '@/app/player-identity';
import {LanguageSelector} from "@/components/language-provider";
import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "더그아웃 매니저",
  description: "GLB · KDL · JDL · TDL. 당신의 야구를 시작하세요.",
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
      <body className="antialiased"><LanguageSelector signedIn={!!(await getPlayerUser())}/>
        {children}
        
      </body>
    </html>
  );
}
