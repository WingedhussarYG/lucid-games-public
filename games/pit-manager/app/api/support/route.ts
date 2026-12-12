// Parent-company support coupons (spec: support-coupon-spec.md). The runtime's env.PARENT_SUPPORT is read on every
// request; without it (standalone package, older launcher) the list is unavailable and the screen stays hidden.
import {env} from 'cloudflare:workers';
import {requireCareerAccess} from '@/lib/account-access';
import {creditOwner,news} from '@/lib/game';
import {loadFeed,claimBlock,weeksLeft} from '@/lib/parent-support-client';
import {supportContext,supportList,settleSupport} from '@/lib/support-coupons';
import {runSavedCommand} from '@/lib/saved-command';
import {json,readJson,revisionOf,slotNumber,withSaveAccount} from '@/lib/save-api';
import {SaveError} from '@/lib/save-store';
export const dynamic='force-dynamic';
const feedOf=()=>loadFeed(env as unknown as {PARENT_SUPPORT?:unknown});
export async function GET(request:Request){return withSaveAccount(request,async(store,user)=>{const slot=slotNumber(new URL(request.url).searchParams.get('slot')??'');const loaded=await store.load(user.userId,slot);requireCareerAccess(loaded.game,user.isDeveloper);const feed=await feedOf();if(!feed)return json({available:false,coupons:[]});const ctx=supportContext(loaded.game,slot);return json({available:true,issuer:{company:feed.issuer.company},coupons:supportList(loaded.game,slot,feed).map(c=>({...c,weeksLeft:weeksLeft(c,feed),block:claimBlock(c,ctx)}))});});}
export async function POST(request:Request){return withSaveAccount(request,async(store,user)=>{const raw=await readJson(request,2000) as {slot?:unknown;id?:unknown;action?:unknown};const slot=slotNumber(String(raw?.slot??'')),revision=revisionOf(request);
 if(typeof raw?.id!=='string'||raw.id.length>120||(raw.action!=='claim'&&raw.action!=='decline'))throw new SaveError(400,'요청 형식이 올바르지 않습니다.');
 // the feed is read again here: only a coupon the runtime still lists for this save can be claimed, never one sent by the page
 const feed=await feedOf();if(!feed)throw new SaveError(409,'모기업 지원을 확인할 수 없는 실행 환경입니다.');
 const command={type:'support',id:raw.id,action:raw.action as 'claim'|'decline'};
 const result=await runSavedCommand(store,user.userId,slot,revision,command,g=>requireCareerAccess(g,user.isDeveloper),(g,c)=>{settleSupport(g,slot,feed,c.id,c.action,(amount,label,equity)=>creditOwner(g,amount,label,equity),text=>news(g,text));return g;});
 return json(result);});}
