import type {Metadata} from 'next';
import {cookies} from 'next/headers';
import {LANGUAGE_COOKIE,validLocale} from '@/lib/i18n/locales';
import './globals.css';
import './battle-hud.css';
import './languages.css';
export const metadata:Metadata={title:'대양 함대 | Bluewater Command',description:'나만의 함대를 지휘하는 10 대 10 싱글플레이 해전.',icons:{icon:'/favicon.svg',shortcut:'/favicon.svg'}};
export default async function Layout({children}:{children:React.ReactNode}){const locale=validLocale((await cookies()).get(LANGUAGE_COOKIE)?.value);return <html lang={locale}><body>{children}</body></html>}
