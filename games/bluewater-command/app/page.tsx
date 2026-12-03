import Game from '@/components/game/Game';
import {cookies} from 'next/headers';
import LanguageProvider from '@/components/i18n/LanguageProvider';
import {LANGUAGE_COOKIE,validLocale} from '@/lib/i18n/locales';
import {catalogFor} from '@/lib/catalog.server';
import {getPlayer} from './player-identity';
export const dynamic='force-dynamic';
export default async function Page({searchParams}:{searchParams:Promise<{mode?:string|string[]}>}){
 const user=await getPlayer(),params=await searchParams;
 const locale=validLocale((await cookies()).get(LANGUAGE_COOKIE)?.value);
 return <LanguageProvider initialLocale={locale}><Game selectedMode={params?.mode==='sandbox'?'sandbox':'player'} key={(user?.userId||'guest')+':'+(params?.mode==='sandbox'?'sandbox':'player')} initialCatalog={catalogFor(false)} account={user?{displayName:user.displayName,email:user.email}:null}/></LanguageProvider>;
}
