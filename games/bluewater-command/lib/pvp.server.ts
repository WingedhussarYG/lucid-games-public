import {CATALOG_VERSION} from './modern-designs';
import {env} from 'cloudflare:workers';
import {CATALOG} from './catalog.server';
import {readPlayer,PlayerConflictError} from './store.server';
import {publicState,type BattleReport,type GameState} from './state';
import {availableShip} from './operations';
import {modifiedShip} from './naval';
import {advancePvp,beginPvp,publicRoom,sanitizeInput,type PvpPlayer,type PvpRoom,type PvpRoomSummary} from './pvp';
type User={userId:string;fullName:string|null};
type RoomRow={state:string;revision:number};
const demand=(ok:unknown,message:string)=>{if(!ok)throw new Error(message);};
const database=()=>{if(!env.DB)throw new Error('대전 서버에 연결할 수 없습니다.');return env.DB;};
const roomText=(room:PvpRoom)=>JSON.stringify(room,(_k,v)=>v instanceof Map?undefined:v);
async function readRoom(id:string){const row=await database().prepare('SELECT state,revision FROM pvp_rooms WHERE id=?').bind(id).first<RoomRow>();if(!row)throw new Error('대전 방을 찾지 못했습니다.');const room=JSON.parse(row.state) as PvpRoom;if(room.status==='lobby'&&room.players.some(p=>p.ship.era==='modern'&&!p.ship.designId))room.status='closed';return {room,revision:row.revision};}
async function saveRoom(room:PvpRoom,revision:number,now:number){const r=await database().prepare('UPDATE pvp_rooms SET state=?,status=?,revision=revision+1,updated_at=? WHERE id=? AND revision=?').bind(roomText(room),room.status,now,room.id,revision).run();if(r.meta.changes!==1)throw new PlayerConflictError('전황을 동기화하고 있습니다. 다시 시도하십시오.');}
function memberFor(user:User,state:GameState,slot:number,now:number):PvpPlayer{const p=(state.sandbox?state.devProgress:state.progress)[state.era],sh=CATALOG.find(s=>s.id===p.selected)!;availableShip(state,sh,now);return {userId:user.userId,name:(user.fullName||'함대 사령관').slice(0,30),slot,ship:modifiedShip(sh,p),aa:p.upgrades[sh.id]?.aa||0,lastSeen:now,sequence:0,input:null};}
async function listRooms(sandbox:boolean,now:number){const rows=await database().prepare("SELECT state FROM pvp_rooms WHERE status='lobby' AND sandbox=? AND updated_at>? ORDER BY updated_at DESC LIMIT 30").bind(sandbox?1:0,now-30*60000).all<{state:string}>();return rows.results.map(r=>JSON.parse(r.state) as PvpRoom).filter(r=>r.players.length<10&&!r.players.some(p=>p.ship.era==='modern'&&!p.ship.designId)).map(r=>({id:r.id,title:r.title,tier:r.tier,count:r.players.length,teams:[r.players.filter(p=>p.slot<5).length,r.players.filter(p=>p.slot>=5).length]} satisfies PvpRoomSummary));}

// D1 batches are atomic. A unique mutation token couples room reservation to
// the exact player revision, so concurrent game actions cannot double-book ships.
async function membership(user:User,state:GameState,playerRevision:number,room:PvpRoom,roomRevision:number|null,leaving:boolean,now:number){
 const d=database(),token=crypto.randomUUID();state.pvpRoomId=leaving?null:room.id;
 const first=roomRevision===null?
 d.prepare('INSERT INTO pvp_rooms (id,state,status,sandbox,tier,revision,updated_at,mutation_token) SELECT ?,?,?,?,?,0,?,? WHERE EXISTS (SELECT 1 FROM players WHERE id=? AND revision=?)').bind(room.id,roomText(room),room.status,room.sandbox?1:0,room.tier,now,token,user.userId,playerRevision):
 d.prepare('UPDATE pvp_rooms SET state=?,status=?,revision=revision+1,updated_at=?,mutation_token=? WHERE id=? AND revision=? AND EXISTS (SELECT 1 FROM players WHERE id=? AND revision=?)').bind(roomText(room),room.status,now,token,room.id,roomRevision,user.userId,playerRevision);
 const result=await d.batch([first,d.prepare('UPDATE players SET state=?,revision=revision+1,updated_at=? WHERE id=? AND revision=? AND EXISTS (SELECT 1 FROM pvp_rooms WHERE id=? AND mutation_token=?)').bind(JSON.stringify(state),now,user.userId,playerRevision,room.id,token)]);
 if(result[1].meta.changes!==1)throw new PlayerConflictError('참가 정보가 변경되었습니다. 다시 시도하십시오.');
}
async function claim(user:User,state:GameState,revision:number,room:PvpRoom,now:number){
 const me=room.players.find(p=>p.userId===user.userId)!;demand(room.status==='finished'&&room.sim?.result,'아직 대전 중입니다.');
 const result=room.sim!.result!,win=(me.slot<5?result==='victory':result==='defeat'),report:BattleReport={id:room.id,mode:'pvp',result:result==='draw'?'draw':win?'victory':'defeat',map:room.sim!.config.mapId,era:me.ship.era,ship:me.ship.name,damage:Math.round(room.sim!.units[me.slot].damage),kills:room.sim!.units[me.slot].kills,xp:win?1100:400,dollars:Math.round((win?14000:4500)*(1+me.ship.tier*.12)),at:now,sandbox:room.sandbox};
 const p=(room.sandbox?state.devProgress:state.progress)[me.ship.era];p.xp+=report.xp;p.dollars+=report.dollars;p.battles++;if(win)p.wins++;state.history=[report,...state.history].slice(0,40);state.pvpRoomId=null;
 const token=crypto.randomUUID(),d=database();const r=await d.batch([
 d.prepare('INSERT OR IGNORE INTO pvp_rewards (room_id,player_id,token,created_at) SELECT ?,?,?,? WHERE EXISTS (SELECT 1 FROM players WHERE id=? AND revision=?)').bind(room.id,user.userId,token,now,user.userId,revision),
 d.prepare('UPDATE players SET state=?,revision=revision+1,updated_at=? WHERE id=? AND revision=? AND EXISTS (SELECT 1 FROM pvp_rewards WHERE room_id=? AND player_id=? AND token=?)').bind(JSON.stringify(state),now,user.userId,revision,room.id,user.userId,token)]);
 if(r[1].meta.changes!==1)throw new PlayerConflictError('보상 정산 정보를 새로 불러오십시오.');return report;
}
export async function pvpOperation(user:User,developer:boolean,a:Record<string,any>={action:'status'}){
 if(['create','join','start'].includes(a.action)&&a.catalogVersion!==CATALOG_VERSION)throw new Error('함선 편성이 갱신됐습니다. 새로고침 후 다시 시도하십시오.');
 for(let attempt=0;attempt<5;attempt++)try{
  const now=Date.now(),{state,revision}=await readPlayer(user.userId);if(!developer)state.sandbox=false;
  if(a.action==='create'||a.action==='join'){
   demand(!state.pvpRoomId&&!state.active,'진행 중인 작전을 먼저 마치십시오.');
   let room:PvpRoom,roomRevision:number|null=null;
   if(a.action==='create'){
    const me=memberFor(user,state,0,now);room={id:crypto.randomUUID(),title:typeof a.title==='string'&&a.title.trim()?a.title.trim().slice(0,40):`${me.name}의 전대`,host:user.userId,sandbox:state.sandbox,tier:me.ship.tier,status:'lobby',players:[me],createdAt:now,lastTickAt:now};
   }else{
    demand(typeof a.roomId==='string'&&a.roomId.length<=80,'대전 방을 선택하십시오.');const data=await readRoom(a.roomId);room=data.room;roomRevision=data.revision;
    demand(room.status==='lobby'&&room.sandbox===state.sandbox&&now-room.createdAt<30*60000,'참가 가능한 대전 방이 아닙니다.');demand(room.players.length<10,'방이 가득 찼습니다.');
    demand(a.team===0||a.team===1,'참가할 진영을 선택하십시오.');const slots=Array.from({length:5},(_,i)=>i+a.team*5),slot=slots.find(n=>!room.players.some(p=>p.slot===n));demand(slot!==undefined,'선택한 진영이 가득 찼습니다.');
    const me=memberFor(user,state,slot!,now);demand(Math.abs(me.ship.tier-room.tier)<=2,`이 방은 ${Math.max(1,room.tier-2)}~${Math.min(20,room.tier+2)}티어 함선으로 참가할 수 있습니다.`);room.players.push(me);
   }
   await membership(user,state,revision,room,roomRevision,false,now);return {room:publicRoom(room,user.userId,now),rooms:[],boot:publicState(state,CATALOG,developer,user.fullName,revision+1)};
  }
  if(!state.pvpRoomId){if(a.action!=='status'&&a.action!=='claim')throw new Error('먼저 대전 방에 참가하십시오.');return {room:null,rooms:await listRooms(state.sandbox,now),boot:publicState(state,CATALOG,developer,user.fullName,revision)};}
  const {room,revision:rr}=await readRoom(state.pvpRoomId);const me=room.players.find(p=>p.userId===user.userId);demand(me,'이 방의 참가자가 아닙니다.');
  let changed=advancePvp(room,now);
  if(room.status==='lobby'&&now-room.createdAt>30*60000){room.status='closed';changed=true;}
  if(a.action==='leave'){
   demand(room.status==='lobby'||room.status==='closed','진행 중인 대전은 종료 후 보상을 정산하십시오. 접속을 끊으면 AI가 대신 조종합니다.');room.players=room.players.filter(p=>p.userId!==user.userId);if(!room.players.length)room.status='closed';else if(room.host===user.userId)room.host=room.players[0].userId;
   await membership(user,state,revision,room,rr,true,now);return {room:null,rooms:await listRooms(state.sandbox,now),boot:publicState(state,CATALOG,developer,user.fullName,revision+1)};
  }
  if(a.action==='start'){demand(room.status==='lobby'&&room.host===user.userId,'방장만 대기실에서 출항할 수 있습니다.');demand(room.players.length<=10,'참가 인원을 확인하십시오.');beginPvp(room,CATALOG,now);changed=true;}
  if(a.action==='control'){
   demand(room.status==='battle'||room.status==='finished','대전이 아직 시작되지 않았습니다.');demand(Number.isSafeInteger(a.sequence)&&a.sequence>=0,'조작 순서를 확인하십시오.');
   if(room.status==='battle'&&a.sequence>me!.sequence){me!.input=sanitizeInput(a.input);me!.sequence=a.sequence;me!.lastSeen=now;changed=true;}
  }else if(a.action==='status'&&now-me!.lastSeen>5000){me!.lastSeen=now;changed=true;}
  if(!['status','control','start','claim'].includes(a.action))throw new Error('지원하지 않는 대전 명령입니다.');
  if(changed)await saveRoom(room,rr,now);
  if(a.action==='claim'){const report=await claim(user,state,revision,room,now);return {room:null,rooms:[],report,boot:publicState(state,CATALOG,developer,user.fullName,revision+1)};}
  return {room:publicRoom(room,user.userId,now),rooms:[]};
 }catch(e){if(e instanceof PlayerConflictError&&attempt<4)continue;throw e;}
 throw new Error('대전 정보를 다시 불러오십시오.');
}
