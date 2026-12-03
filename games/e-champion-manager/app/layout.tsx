import {getPlayerUser} from '@/app/player-identity';
import type { Metadata } from "next";
import "./globals.css";
import {LanguageSelector} from "@/components/language-provider";
import SuiteLink from "@/components/suite-link";
export const metadata:Metadata={title:"e-챔피언 매니저",description:"60개 가상 구단과 함께하는 e스포츠 구단 경영 · 감독과 구단주 · 오리지널 AOS",icons:{icon:"/favicon.svg"}};
export default async function RootLayout({children}:{children:React.ReactNode}){return <html lang="ko" className="dark"><body><LanguageSelector signedIn={!!(await getPlayerUser())}/>{children}<SuiteLink/></body></html>;}
