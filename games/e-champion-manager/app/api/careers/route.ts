import {syncMedia} from '@/lib/media-adapter';
import {ensureFinance} from '@/lib/finance';
import {developerAccount} from '@/lib/account-access';
import {normaliseStaff} from '@/lib/staff';
import {capitalBasis} from '@/lib/empire-state';
import {env} from 'cloudflare:workers';
import {loadFeed} from '@/lib/parent-support-client';
import {newCapitalClaims,claimsNewCapital} from '@/lib/parent-support';
import {getPlayerUser} from '@/app/player-identity';
import {careerRow,database,readCareer,writeCareer} from '@/lib/storage';
import {CAREER_FILE_LIMIT} from '@/lib/career-codec';
import {validateSave} from '@/lib/engine';
export const dynamic='force-dynamic';
const json=(body:unknown,init:ResponseInit={})=>Response.json(body,{...init,headers:{...init.headers,'Cache-Control':'no-store'}});
export async function GET(req:Request){
 try{
  const user=await getPlayerUser();
  if(!user)return json({user:null,slots:[]});
  const slot=new URL(req.url).searchParams.get('slot');
  if(slot){
   const saved=await readCareer(user.userId,Number(slot));
   if(!saved)return json({state:null,revision:0});
   const {state,row}=saved;
   normaliseStaff(state);ensureFinance(state);syncMedia(state);
   return json({state,revision:row.revision});
  }
  const rows=await database().prepare('SELECT slot,name,revision,updated_at FROM careers WHERE user_id=? ORDER BY slot').bind(user.userId).all();
  const slots=[];
  for(const row of rows.results){
   const saved=await readCareer(user.userId,Number(row.slot));
   if(!saved)throw Error('Career state missing');
   slots.push({...row,sandbox:!!saved.state.sandbox});
  }
  return json({user:{name:user.displayName,email:user.email,isDeveloper:await developerAccount(user)},slots});
 }catch(e){console.error('Career read failed',e);return json({error:'저장 목록을 불러오지 못했습니다. 잠시 후 다시 시도하세요.'},{status:503});}
}
export async function POST(req:Request){
 try{
  const user=await getPlayerUser();
  if(!user)return json({error:'저장 프로필을 사용할 수 없습니다.'},{status:401});
  const origin=req.headers.get('origin');
  if(origin&&origin!==new URL(req.url).origin)return json({error:'잘못된 요청 출처입니다.'},{status:403});
  if(Number(req.headers.get('content-length'))>CAREER_FILE_LIMIT)return json({error:'저장 파일이 너무 큽니다.'},{status:413});
  const body=await req.arrayBuffer();
  if(body.byteLength>CAREER_FILE_LIMIT)return json({error:'저장 파일이 너무 큽니다.'},{status:413});
  const parsed=JSON.parse(new TextDecoder().decode(body)),{state,revision}=parsed,mutation=parsed.mutation||crypto.randomUUID();
  if(typeof mutation!=='string'||!/^[-a-zA-Z0-9]{16,80}$/.test(mutation))return json({error:'저장 요청을 다시 시도하세요.'},{status:400});
  if(!validateSave(state)||!Number.isInteger(revision)||revision<0)return json({error:'올바른 커리어 파일이 아닙니다.'},{status:400});
  const owner=user.userId,slot=state.slot,previous=await careerRow(owner,slot);
  if(previous?.mutation===mutation)return json({revision:previous.revision,updatedAt:previous.updated_at});
  const conflict=()=>json({error:'다른 화면에서 저장이 변경됐습니다. 파일을 내보낸 뒤 최신 슬롯을 다시 불러오세요.'},{status:409});
  if((previous?.revision??0)!==revision)return conflict();
  const old=previous?await readCareer(owner,slot,previous):null;
  if(old && Boolean(old.state.sandbox)!==Boolean(state.sandbox))return json({error:'기존 슬롯의 플레이 모드는 변경할 수 없습니다.'},{status:409});
  normaliseStaff(state);ensureFinance(state);syncMedia(state);
  state.empireCapitalBasis=old?.state.id===state.id?capitalBasis(old.state):Math.max(0,state.cash);
  if(old?.state.id===state.id&&claimsNewCapital(old.state,state))state.empireCapitalBasis=capitalBasis(old.state)+newCapitalClaims(old.state,state,await loadFeed(env as unknown as {PARENT_SUPPORT?:unknown}).catch(()=>null));
  const now=new Date().toISOString(),db=database(),name=String(state.name).slice(0,120);
  const committed=await writeCareer(state,previous?.state,async value=>{
   const statement=revision===0
    ?db.prepare('INSERT INTO careers (user_id,slot,name,state,revision,updated_at,mutation) VALUES (?,?,?,?,1,?,?) ON CONFLICT(user_id,slot) DO NOTHING').bind(owner,slot,name,value,now,mutation)
    :db.prepare('UPDATE careers SET name=?,state=?,revision=revision+1,updated_at=?,mutation=? WHERE user_id=? AND slot=? AND revision=?').bind(name,value,now,mutation,owner,slot,revision);
   return !!(await statement.run()).meta.changes;
  });
  if(committed)return json({revision:revision+1,updatedAt:now});
  const latest=await db.prepare('SELECT revision,updated_at,mutation FROM careers WHERE user_id=? AND slot=?').bind(owner,slot).first<{revision:number;updated_at:string;mutation:string|null}>();
  return latest?.mutation===mutation?json({revision:latest.revision,updatedAt:latest.updated_at}):conflict();
 }catch(e){console.error('Career save failed',e);return json({error:'저장에 실패했습니다. 진행 내용은 화면에 유지됩니다. 파일 내보내기로 보관할 수 있습니다.'},{status:503});}
}
