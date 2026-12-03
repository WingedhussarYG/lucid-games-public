import {getPlayerUser} from '@/app/player-identity';
import { LanguageSelector, LocalisedElement } from "@/components/language-provider";
import type {Metadata} from 'next';
import './globals.css';
export const metadata:Metadata={title:'스포츠 엠파이어',description:'여러 종목의 구단을 경영하는 스포츠 그룹 타이쿤',icons:{icon:'/favicon.svg'}};
export default async function Layout({children}:{children:React.ReactNode}){return <html lang="ko"><body><LanguageSelector signedIn={!!(await getPlayerUser())}/>{children}</body></html>}
