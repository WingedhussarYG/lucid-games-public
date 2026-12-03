import {Suspense} from 'react';
import PvpLobby from '@/components/pvp-lobby';
export const dynamic='force-dynamic';
export const metadata={title:'멀티플레이 | Chronica Divina'};
async function Content({searchParams}:{searchParams:Promise<{room?:string}>}){const params=await searchParams,room=/^[A-F0-9]{8}$/.test(params.room??'')?params.room:'';return <PvpLobby initialRoom={room}/>;}
export default function Page({searchParams}:{searchParams:Promise<{room?:string}>}){return <Suspense fallback={<main className="loading-screen">대전 대기실을 불러오는 중입니다.</main>}><Content searchParams={searchParams}/></Suspense>;}
