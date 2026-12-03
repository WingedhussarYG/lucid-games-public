import {env} from 'cloudflare:workers';
import {getPlayerUser} from '@/app/player-identity';
import {SaveStore} from './save-store';
import {packGame} from './save-wire';
export async function saveSource(){
 const user=await getPlayerUser();if(!user||!env.DB||!env.BUCKET)throw Error('저장소에 연결하지 못했습니다.');
 const store=new SaveStore(env.DB,env.BUCKET),slots=await store.list(user.userId);
 return {slotted:true,items:slots.map(s=>({id:String(s.slot),slot:s.slot,mode:s.sandbox?'sandbox':'player',title:s.title||s.teamName,savedAt:s.savedAt})),async load(id:string){
  if(!/^[1-5]$/.test(id))throw Error('저장 슬롯을 확인하세요.');
  const {game,slot}=await store.load(user.userId,Number(id));
  const {revision,slot:number,createdAt,savedAt,...summary}=slot;
  return {mode:game.career?.sandbox?'sandbox':'player',slot:number,title:slot.title||slot.teamName,savedAt,summary,state:packGame(game)};
 }};
}
