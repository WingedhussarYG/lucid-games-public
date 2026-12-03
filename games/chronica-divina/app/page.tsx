import Game from '@/components/campaign';
export const dynamic='force-dynamic';
export default async function Page({searchParams}:{searchParams:Promise<{mode?:string}>}){const params=await searchParams;const mode=params?.mode==='sandbox'?'sandbox':'player';return <Game mode={mode}/>;}
