import {calendarBudget} from './calendar-budget';
import {normalizeStoredProtection} from './forty-man';
import {SaveError,SaveStore} from './save-store';
import {requireCareerAccess} from './account-access';
import {simulationStep,simulationTarget,nextSeasonOpening,simulationBusy,simulationSummary,type SimGame} from './simulation-engine';
import {PERIODS,type Simulation,type SimPeriod} from './simulation-types';
import {stopKeys,newStops} from './work-items';


type Row={owner_id:string;slot:number;id:string;revision:string;base_revision:string;base_key:string;work_key:string;meta:string};
export class SimulationStore {
 private saves:SaveStore;private owner:string;private slot:number;private developer:boolean;
 constructor(saves:SaveStore,owner:string,slot:number,developer:boolean){this.saves=saves;this.owner=owner;this.slot=slot;this.developer=developer;}
 private async row(){return this.saves.db.prepare('SELECT * FROM career_simulations WHERE owner_id=? AND slot=?').bind(this.owner,this.slot).first<Row>();}
 private async metadata(row:Row){
  const meta=JSON.parse(row.meta) as Simulation;
  if(meta.period==='season'&&!meta.openingGameTarget&&!meta.confirming){
   const work=await this.read(row.work_key);
   meta.target=nextSeasonOpening(work,Number(meta.target.slice(0,4)));
   meta.done=!!meta.stopped||meta.day>=meta.target;
   meta.openingGameTarget=true;
  }
  return meta;
 }
 async status(){const row=await this.row();return row?this.metadata(row):null;}
 private async read(key:string){const obj=await this.saves.bucket.get(key);if(!obj)throw new SaveError(503,'자동 진행 기록을 불러오지 못했습니다. 다시 연결하세요.');return normalizeStoredProtection(await obj.json<SimGame>());}
 private async put(g:SimGame){const key=`simulations/${crypto.randomUUID()}.json`;await this.saves.bucket.put(key,JSON.stringify((g)),{httpMetadata:{contentType:'application/json'}});return key;}
 private async clean(keys:string[]){try{await this.saves.bucket.delete([...new Set(keys)]);}catch{console.warn('Simulation object cleanup deferred.');}}
 async start(period:SimPeriod){
  if(!PERIODS.some(p=>p.id===period))throw new SaveError(400,'진행 기간을 선택하세요.');
  const existing=await this.row();if(existing)return this.metadata(existing);
  const {game,slot}=await this.saves.load(this.owner,this.slot);requireCareerAccess(game,this.developer);
  if(simulationBusy(game))throw new SaveError(400,'진행 중인 경기 결과를 먼저 확정하세요.');
  const id=crypto.randomUUID(),revision=crypto.randomUUID(),key=await this.put(game);
  const meta:Simulation={id,revision,period,from:game.day,target:simulationTarget(game,period),openingGameTarget:period==='season'||undefined,day:game.day,attempt:1,done:false,results:[],summary:simulationSummary(game,[]),known:stopKeys(game)};
  const added=await this.saves.db.prepare('INSERT OR IGNORE INTO career_simulations(owner_id,slot,id,revision,base_revision,base_key,work_key,meta) VALUES(?,?,?,?,?,?,?,?) RETURNING id').bind(this.owner,this.slot,id,revision,slot.revision,key,key,JSON.stringify(meta)).first();
  if(!added){await this.clean([key]);return this.status();}return meta;
 }
 async action(action:string,id:string,revision:string){
  const row=await this.row();if(!row){if(action==='cancel')return null;if(action==='confirm'){const slot=(await this.saves.list(this.owner)).find(s=>s.slot===this.slot);if(slot?.revision===id)return {confirmed:true,slot};}throw new SaveError(404,'진행 중인 자동 진행이 없습니다.');}
  if(row.id!==id||(row.revision!==revision&&!(action==='confirm'&&JSON.parse(row.meta).confirming)))throw new SaveError(409,'다른 창에서 자동 진행 기록이 변경되었습니다. 다시 연결하세요.');
  const meta=action==='cancel'?JSON.parse(row.meta) as Simulation:await this.metadata(row);
  if(meta.confirming&&action!=='confirm')throw new SaveError(409,'결과를 확정하고 있습니다. 기록을 다시 불러온 후 확정을 이어서 완료하세요.');
  if(action==='cancel'){
   const removed=await this.saves.db.prepare('DELETE FROM career_simulations WHERE owner_id=? AND slot=? AND revision=? RETURNING id').bind(this.owner,this.slot,revision).first();
   if(!removed)throw new SaveError(409,'진행 기록이 변경되었습니다.');await this.clean([row.base_key,row.work_key]);return null;
  }
  const current=(await this.saves.list(this.owner)).find(s=>s.slot===this.slot);
  if(!current)throw new SaveError(404,'원본 저장 슬롯이 삭제되었습니다.');
  if(action==='confirm'){
   if(!meta.done)throw new SaveError(400,'설정한 기간까지 진행한 후 확정하세요.');
   const lock='confirm:'+row.id;
   if(!meta.confirming){meta.confirming=true;meta.revision=lock;const claimed=await this.saves.db.prepare('UPDATE career_simulations SET revision=?,meta=? WHERE owner_id=? AND slot=? AND revision=? RETURNING id').bind(lock,JSON.stringify(meta),this.owner,this.slot,row.revision).first();if(!claimed)throw new SaveError(409,'다른 창에서 진행 기록이 변경되었습니다.');}
   try{
    const game=await this.read(row.work_key);requireCareerAccess(game,this.developer);
    // Stable operation ID also recovers a response lost after the career was committed.
    const slot=await this.saves.update(this.owner,this.slot,row.base_revision,game,row.id);
    await this.saves.db.prepare('DELETE FROM career_simulations WHERE owner_id=? AND slot=? AND revision=?').bind(this.owner,this.slot,lock).run();
    await this.clean([row.base_key,row.work_key]);return {confirmed:true,slot};
   }catch(e){meta.confirming=false;meta.revision=crypto.randomUUID();await this.saves.db.prepare('UPDATE career_simulations SET revision=?,meta=? WHERE owner_id=? AND slot=? AND revision=?').bind(meta.revision,JSON.stringify(meta),this.owner,this.slot,lock).run();throw e;}
  }
  if(current.revision!==row.base_revision)throw new SaveError(409,'다른 창에서 원본 커리어가 변경되었습니다. 자동 진행을 취소하고 최신 저장에서 시작하세요.');
  if(!['step','restart'].includes(action))throw new SaveError(400,'지원하지 않는 진행 명령입니다.');
  let game=await this.read(action==='restart'?row.base_key:row.work_key);requireCareerAccess(game,this.developer);
  if(action==='restart'){meta.attempt++;meta.day=meta.from;meta.target=simulationTarget(game,meta.period);meta.done=false;meta.results=[];delete meta.stopped;game.seed=(game.seed+104729*meta.attempt)>>>0;}
  else if(!meta.done){
   const seen=new Set(meta.results.map(r=>r.id));
   const limit=calendarBudget(game);
   for(let day=0;day<limit&&!meta.done;day++){
    const before=game.day,previousYear=game.year,next=simulationStep(game,meta.target,this.developer);game=next.game;
    if(meta.period==='season'&&game.year!==previousYear)meta.target=nextSeasonOpening(game,game.year);
    for(const r of next.results)if(!seen.has(r.id)){seen.add(r.id);meta.results.push(r);}
    meta.day=game.day;meta.done=game.day>=meta.target;
    // CM-05: a new decision outside the delegation scope ends the run on this day (the results so far can be confirmed).
    if(!meta.done&&meta.known){const stops=newStops(game,meta.known);if(stops.length){meta.done=true;meta.stopped={day:game.day,items:stops};}}
    if(game.day<=before&&!meta.done)throw new SaveError(422,'일정이 진행되지 않았습니다. 원본은 보존되어 있습니다. 취소 후 일정을 확인하세요.');
    if(game.year!==previousYear)break;
   }
  }
  meta.summary=simulationSummary(game,meta.results);
  const key=await this.put(game);meta.revision=crypto.randomUUID();
  const saved=await this.saves.db.prepare('UPDATE career_simulations SET revision=?,work_key=?,meta=? WHERE owner_id=? AND slot=? AND revision=? RETURNING id').bind(meta.revision,key,JSON.stringify(meta),this.owner,this.slot,revision).first();
  if(!saved){await this.clean([key]);throw new SaveError(409,'다른 창에서 자동 진행이 변경되었습니다.');}
  if(row.work_key!==row.base_key)await this.clean([row.work_key]);return meta;
 }
}
