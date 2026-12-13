import {normalizeGenerated,generatedName} from './people-policy';
import {type Game,type Player,type Team,hash,autoXI,notify} from './game';
import {autoRegistration,eligibleXI} from './registration';
import {tacticRoles} from './formations';
import {affiliationsFor} from './club-business';
import {primeEnd,retirementAge} from './football-career-market';
import {archiveRetirements,inheritOneSkill,removePlayers,type Lifecycle} from './retired-footballers';
export type {Lifecycle} from './retired-footballers';
import {compactHistory} from './save-compaction';
export function nationalPlayerIds(g:Game){
 const ids=new Set(g.players.filter(p=>p.id.startsWith('natgen:')).map(p=>p.id));
 for(const record of g.lifecycle?.retired||[])ids.add(record.id);
 return ids;
}
export function reserveNationalId(ids:Set<string>,code:string,year:number,index:number){
 const prefix=`natgen:${code}:${year}:`;
 while(ids.has(prefix+index))index++;
 const id=prefix+index;ids.add(id);return id;
}
const roles=['GK','CB','CB','LB','RB','DM','CM','AM','LW','RW','ST'];
// Clubs outside the modelled leagues (league 'external', about 750 of them) only need a matchday squad. They used to fill
// up to 35 like league clubs, two academy players a year each, which alone added about 1,500 players to a save every year.
export const EXTERNAL_SQUAD=22;
// Other league clubs start around 22 and retire about one player every three years; two academy players a year up to 35
// added thousands of players who never played. They now stop at LEAGUE_SQUAD. The user's club keeps its full academy.
export const LEAGUE_SQUAD=30;
const squadTarget=(t:Team,own?:string)=>t.league==='external'?EXTERNAL_SQUAD:t.id===own?35:LEAGUE_SQUAD;
const QUIET_DAYS=180;
/** External clubs above EXTERNAL_SQUAD release their surplus academy players: generated outfield players who have not
 *  played for QUIET_DAYS, are not under contract, on the shortlist, in a tournament list, in the career's national squad
 *  or on the pitch. Lowest potential goes first. Real (database) players are never released. */
export function releaseExternalSurplus(g:Game,day:string,onPitch:Set<string>=new Set()):{game:Game;released:number}{
 const mine=new Set([g.teamId,...Object.keys(g.career?.clubArchive||{})]),limit=new Map(g.teams.filter(t=>!mine.has(t.id)&&t.id!=='FREE'&&t.id!=='INT-POOL'&&!t.id.startsWith('NT:')).map(t=>[t.id,squadTarget(t)] as const)),external={has:(id:string)=>limit.has(id)};
 const kept=new Set<string>([...g.shortlist,...(g.finance?.contracts||[]).map(c=>c.player),...(g.career?.national?.squad||[]),...onPitch,
  ...Object.values(g.world?.tournamentLists||{}).flatMap(l=>[...l.listA,...l.listB])]);
 const since=new Date(Date.parse(day)-QUIET_DAYS*864e5).toISOString().slice(0,10);
 const squads=new Map<string,Player[]>();
 for(const p of g.players)if(external.has(p.teamId)){const squad=squads.get(p.teamId)||[];squad.push(p);squads.set(p.teamId,squad);}
 const ids=new Set<string>();
 for(const squad of squads.values()){
  const surplus=squad.length-limit.get(squad[0].teamId)!;if(surplus<=0)continue;
  const candidates=squad.filter(p=>p.generated&&p.pos!=='GK'&&!kept.has(p.id)&&!(p.lastAppearance&&p.lastAppearance>=since))
   .sort((a,b)=>a.potential-b.potential||a.rating-b.rating||(a.id<b.id?-1:1));
  for(const p of candidates.slice(0,surplus))ids.add(p.id);
 }
 return {game:removePlayers(g,ids),released:ids.size};
}
export function youthPlayer(g:Game,team:string,year:number,index:number,base=g.players.filter(p=>p.teamId===team)):Player{
 const n=hash(g.id+team+year+':youth:'+index),sample=base[n%Math.max(1,base.length)],other=base[(n>>>6)%Math.max(1,base.length)],nation=sample?.nation||'ENG',age=16+n%4;
 const facility=team===g.teamId?(g.career?.owner?.facilities.academy||0):0,network=affiliationsFor(g,team).some(x=>x.kind==='feeder')?3:0;
 const potential=Math.max(1,Math.min(100,1+(n>>>9)%100+facility+network)),rating=Math.min(potential,1+(n>>>17)%100),pos=roles[index%roles.length];
 const first=sample?.name.split(' ')[0]||'Alex',last=other?.name.split(' ').at(-1)||'Academy',name=nation==='KORS'?['김','이','박','최','정'][n%5]+['민준','서진','도윤','지호','현우','준서','시우'][(n>>>3)%7]:first+' '+last;
 return inheritOneSkill(g,normalizeGenerated({id:`gen:${team}:${year}:${index}`,name:name+' '+String(1+n%99),short:name,teamId:team,pos,positions:[pos],generated:true,abilityBasis:'generated',abilitySource:'아카데미 생성 선수 · 현재/잠재 100점 척도',age,dob:`${year-age}-${String(1+n%12).padStart(2,'0')}-${String(1+(n>>>5)%28).padStart(2,'0')}`,nation,number:30+index,face:'',rating,potential,fitness:100,sharpness:65,conditionDay:g.day,morale:80,value:Math.max(25000,Math.round((rating+potential)**2*55)),wage:Math.max(300,Math.round(rating**2/4)),goals:0,apps:0,injury:0,xp:0},'football',year,50+facility*4+network+Math.max(0,...(g.lifecycle?.appointments?.[team]||[]).filter(a=>a.until>=year&&a.employee.role==='coach').map(a=>a.employee.rating/25))));
}
export function settleLifecycle(g:Game):Game{
 const prior=g.lifecycle||{year:Number(g.created.slice(0,4))||2026,created:0,retired:[]},year=Number(g.day.slice(0,4));
 if(year<=prior.year)return g.lifecycle?g:{...g,lifecycle:{...prior,year}};
 let l:Lifecycle=structuredClone(prior),out={...g,lifecycle:l},released=0;
 for(let y=l.year+1;y<=year;y++){
  const retiring:Player[]=[];
  const contracts=new Set(out.finance?.contracts.filter(c=>c.end>=out.day).map(c=>c.player));
  const onPitch=new Set([out.match,out.career?.national?.match].flatMap(m=>m?[...m.homeXI,...m.awayXI,...(m.bench||[]),...(m.startingXI||[])]:[]));
  const day=y===year?out.day:y+'-12-31';
  out.players=out.players.map(p=>{
   const birth=p.dob?.slice(0,10);
   const age=birth&&/^\d{4}-\d{2}-\d{2}$/.test(birth)?Math.max(12,y-Number(birth.slice(0,4))-(day.slice(5)<birth.slice(5)?1:0)):p.age;
   const n=hash(p.id),decline=Math.max(0,age-primeEnd(p));
   if(p.teamId!=='FREE'&&age>=retirementAge(p)&&!onPitch.has(p.id)){const veteran={...p,age};retiring.push(veteran);return veteran;}
   // The automatic age bonus tapers for high-rated academy players.
   // Actual training, playing time, potential and veteran decline remain separate.
   const ageBonus=p.generated&&p.id.startsWith('gen:')?Math.min(1+n%4,p.rating>=86?1:p.rating>=78?2:4):1+n%4;
   const rating=Math.max(1,Math.min(p.potential,p.rating+(age<25?ageBonus:decline>0?-Math.min(5,1+Math.floor(decline/3)+n%2):0)));
   const value=Math.max(1000,Math.round(p.value*(age<25?1.05:decline?Math.max(.55,.91-decline*.031):1)));
   const wage=!decline||p.teamId==='FREE'||contracts.has(p.id)?p.wage:Math.max(300,Math.round(p.wage*Math.max(.67,.97-decline*.022)));
   // Academy stipends are entry pay. Once a graduate ages into the first
   // team, use the starting database's ability-based scale for unsigned players.
   // A negotiated wage is binding until the end of its term.
   if(p.generated&&p.id.startsWith('gen:')&&age>=19&&p.teamId!=='FREE'&&!contracts.has(p.id)){
    const market=Math.max(100000,Math.round(Math.max(0,rating-38)**3*420*(age>31?.48:age<24?1.2:.9)/100000)*100000);
    const share=Math.min(1,(age-17)/4);
    const target=Math.max(1000,Math.round(market/600000)*1000);
    return {...p,age,rating,value:Math.max(value,market),wage:Math.max(wage,Math.round(target*share))};
   }
   return {...p,age,rating,value,wage};
  });
  if(l.appointments)for(const [club,staff] of Object.entries(l.appointments)){l.appointments[club]=staff.filter(a=>a.until>=y);if(!l.appointments[club].length)delete l.appointments[club];}
  // Make these retirements available to the academy before it admits its new class.
  if(retiring.length){
   const processed=archiveRetirements(out,retiring,day);
   l=processed.lifecycle!;out={...processed,lifecycle:l};
  }
  {const surplus=releaseExternalSurplus(out,day,onPitch);out={...surplus.game,lifecycle:l};released+=surplus.released;}
  const additions:Player[]=[];
  const squads=new Map<string,Player[]>();
  for(const player of out.players){const squad=squads.get(player.teamId)||[];squad.push(player);squads.set(player.teamId,squad);}
  for(const t of out.teams.filter(t=>t.id!=='kd-351474c4'&&t.id!=='FREE'&&t.id!=='INT-POOL'&&!t.id.startsWith('NT:'))){
   const squad=squads.get(t.id)||[],healthy=squad.filter(p=>!p.injury);
   const keepers=healthy.filter(p=>p.pos==='GK').length;
   const needed=['GK',...roles.slice(1)].filter((pos,i)=>i===0?!keepers:!squad.some(p=>p.pos===pos));
   // A large retirement class must still leave a playable starting side.
   const replacements=(keepers?0:1)+Math.max(0,10-(healthy.length-keepers));
   const count=Math.max(replacements,Math.min(2,Math.max(0,squadTarget(t,out.teamId)-squad.length)));
   for(let i=0;i<count;i++){
    const p=youthPlayer(out,t.id,y,i,squad);
    p.pos=needed[i]||roles[1+i%(roles.length-1)];p.positions=[p.pos];additions.push(p);
   }
  }
  const nationalIds=nationalPlayerIds(out);
  for(const t of out.teams.filter(t=>t.id.startsWith('NT:'))){const code=t.id.slice(3),count=out.players.filter(p=>p.nation===code).length;for(let j=0;j<Math.min(1,Math.max(0,24-count));j++){const p=youthPlayer(out,'INT-POOL',y,hash(code)%100000+j);additions.push({...p,id:reserveNationalId(nationalIds,code,y,j),nation:code,name:generatedName(code,p.id),short:generatedName(code,p.id),pos:j===0?'GK':p.pos,positions:[j===0?'GK':p.pos]});}}out={...out,players:[...out.players,...additions]};l.created+=additions.length;l.year=y;
 }
 const ids=new Set(out.players.map(p=>p.id));out={...out,lifecycle:l,shortlist:out.shortlist.filter(id=>ids.has(id)),registrations:undefined};
 out.tactics={...out.tactics,lineup:autoXI(out.players.filter(p=>p.teamId===out.teamId),out.tactics.formation,tacticRoles(out.tactics))};out.registrations={[out.teamId]:autoRegistration(out)};const valid=eligibleXI(out);if(valid.length===11)out.tactics.lineup=valid;
 if(out.career){const c=structuredClone(out.career);for(const [club,state]of Object.entries(c.clubArchive))state.tactics.lineup=autoXI(out.players.filter(p=>p.teamId===club),state.tactics.formation,tacticRoles(state.tactics));if(c.national){const n=c.national,pool=out.players.filter(p=>p.nation===n.country);n.squad=[...new Set([...autoXI(pool),...pool.sort((a,b)=>b.rating-a.rating).map(p=>p.id)])].slice(0,26);n.tactics.lineup=autoXI(pool.filter(p=>n.squad.includes(p.id)),n.tactics.formation,tacticRoles(n.tactics));}out={...out,career:c};}
 return compactHistory(notify(out,'아카데미·선수 세대 교체',`${year}년 선수단을 갱신했습니다. 은퇴 선수를 기록하고 각 구단의 유소년을 충원했습니다. 누적 생성 ${l.created.toLocaleString()}명.`+(released?` 다른 구단의 정원을 넘는, 출전 기록이 없는 유소년 ${released.toLocaleString()}명을 방출했습니다.`:'')));
}
