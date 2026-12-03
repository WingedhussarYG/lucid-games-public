import {advancePvp,createPvpRoom,pvpAction,publicPvp,ensurePvpLayout,pvpCapacity,type PvpRoom,type PvpAction,type PvpConfig,type PvpLayout} from './pvp';

type Row={id:string;status:string;state:string;revision:number;mutation:string;created_at:number;updated_at:number};
export class PvpError extends Error{constructor(message:string,public status=400){super(message);}}
const domain=<T>(operation:()=>T):T=>{try{return operation();}catch(error){if(error instanceof Error)throw new PvpError(error.message);throw error;}};
export class PvpStore{
 constructor(private db:D1Database){}
 private row(id:string){return this.db.prepare('SELECT * FROM pvp_rooms WHERE id=?').bind(id).first<Row>();}
 membership(user:string){return this.db.prepare('SELECT room_id FROM pvp_memberships WHERE user_id=?').bind(user).first<{room_id:string}>();}
 async view(id:string,user:string,now:number){return this.change(id,user,null,'',now);}
 async change(id:string,user:string,action:PvpAction|null,requestId:string,now:number):Promise<PvpRoom>{
  for(let attempt=0;attempt<16;attempt++){
   const row=await this.row(id);if(!row)throw new PvpError('대기실을 찾을 수 없습니다.',404);
   const room=JSON.parse(row.state) as PvpRoom,key=user+':'+requestId;
   advancePvp(room,now);
   const duplicate=action&&room.requests.includes(key);
   if(action&&!duplicate){domain(()=>pvpAction(room,user,action,now));room.requests.push(key);room.requests=room.requests.slice(-1024);}
   const player=room.players.find(p=>p.owner===user);if(player&&(room.status==='lobby'||room.status==='active')&&now-player.seenAt>=5000)player.seenAt=now;
   const state=JSON.stringify(room);if(state===row.state)return room;
   const mutation=crypto.randomUUID(),update=this.db.prepare('UPDATE pvp_rooms SET state=?,status=?,revision=revision+1,mutation=?,updated_at=? WHERE id=? AND revision=?').bind(state,room.status,mutation,now,id,row.revision);
   if(action?.type==='join'&&!duplicate){
    const insert=this.db.prepare("INSERT OR IGNORE INTO pvp_memberships(user_id,room_id) SELECT ?,? WHERE EXISTS(SELECT 1 FROM pvp_rooms WHERE id=? AND revision=? AND status='lobby')").bind(user,id,id,row.revision);
    const guarded=this.db.prepare('UPDATE pvp_rooms SET state=?,status=?,revision=revision+1,mutation=?,updated_at=? WHERE id=? AND revision=? AND EXISTS(SELECT 1 FROM pvp_memberships WHERE user_id=? AND room_id=?)').bind(state,room.status,mutation,now,id,row.revision,user,id);
    const result=await this.db.batch([insert,guarded]);if(result[1].meta.changes===1)return room;
    const member=await this.membership(user);if(member&&member.room_id!==id)throw new PvpError('현재 참가 중인 대전에서 먼저 나가세요.',409);
   }else if(action?.type==='leave'&&!duplicate){
    const remove=this.db.prepare('DELETE FROM pvp_memberships WHERE user_id=? AND room_id=? AND EXISTS(SELECT 1 FROM pvp_rooms WHERE id=? AND mutation=?)').bind(user,id,id,mutation);
    const result=await this.db.batch([update,remove]);if(result[0].meta.changes===1)return room;
   }else if((await update.run()).meta.changes===1)return room;
  }
  throw new PvpError('대전 정보가 갱신 중입니다. 잠시 후 다시 시도하세요.',409);
 }
 async available(user:string,now:number,joining?:string){
  const member=await this.membership(user);if(!member||member.room_id===joining)return;
  const room=await this.view(member.room_id,user,now);
  if(!['finished','closed'].includes(room.status))throw new PvpError('현재 참가 중인 대전에서 먼저 나가세요.',409);
  await this.db.prepare("DELETE FROM pvp_memberships WHERE user_id=? AND room_id=? AND EXISTS(SELECT 1 FROM pvp_rooms WHERE id=? AND status IN ('finished','closed'))").bind(user,member.room_id,member.room_id).run();
 }
 async create(user:string,title:string,tier:number,config:PvpConfig,requestId:string,now:number,layout?:PvpLayout,game:'battle'|'galaxy'='battle'){
  const existing=await this.membership(user);if(existing){const room=await this.view(existing.room_id,user,now);if(room.requests.includes(user+':'+requestId))return room;}
  await this.available(user,now);
  const id=crypto.randomUUID().replaceAll('-','').slice(0,8).toUpperCase(),mutation=crypto.randomUUID();
  const room=domain(()=>createPvpRoom(id,title,tier,user,config,now,crypto.getRandomValues(new Uint32Array(1))[0],layout,game));room.requests.push(user+':'+requestId);
  const insert=this.db.prepare("INSERT INTO pvp_rooms(id,status,state,revision,mutation,created_at,updated_at) SELECT ?,'lobby',?,0,?,?,? WHERE NOT EXISTS(SELECT 1 FROM pvp_memberships WHERE user_id=?)").bind(id,JSON.stringify(room),mutation,now,now,user);
  const member=this.db.prepare('INSERT INTO pvp_memberships(user_id,room_id) SELECT ?,? WHERE EXISTS(SELECT 1 FROM pvp_rooms WHERE id=? AND mutation=?)').bind(user,id,id,mutation);
  const result=await this.db.batch([insert,member]);if(result[0].meta.changes!==1)throw new PvpError('이미 참가 중인 대전이 있습니다.',409);return room;
 }
 async lobby(user:string,now:number,selected?:string|null){
  const member=await this.membership(user),id=selected??member?.room_id;
  const room=id?await this.view(id,user,now):null;
  const list=await this.db.prepare("SELECT id,state FROM pvp_rooms WHERE status='lobby' AND updated_at>=? ORDER BY updated_at DESC LIMIT 30").bind(now-30*60_000).all<{id:string;state:string}>();
  return{room:room?publicPvp(room,user,now):null,currentRoomId:member?.room_id??null,rooms:list.results.map(row=>{const r=ensurePvpLayout(JSON.parse(row.state) as PvpRoom);return{id:r.id,game:r.game??'battle',title:r.title,tier:r.tier,layout:r.layout,count:r.players.length,capacity:pvpCapacity(r.layout),blue:r.players.filter(p=>p.team==='blue').length,red:r.players.filter(p=>p.team==='red').length};}),serverNow:now};
 }
}
