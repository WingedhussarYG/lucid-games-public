import Game from '@/components/campaign';
export const dynamic='force-dynamic';
export const metadata={title:'공유 은하 원정 | Chronica Divina'};
export default async function Page({searchParams}:{searchParams:Promise<{room?:string}>}){const {room}=await searchParams;if(!room||!/^[A-F0-9]{8}$/.test(room))return <main className="loading-screen"><a href="/pvp">멀티플레이 대기실로 돌아가기</a></main>;return <Game multiplayerRoom={room}/>;}
