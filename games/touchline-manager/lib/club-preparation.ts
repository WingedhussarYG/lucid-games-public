import {type Game,type Player,role,hash} from './game';
import {matchSkills} from './match-plan';
import {spendSession,weekKey} from './player-growth';
import {playingClub} from './football-career-market';
import {askingPrice} from './market-value';

export type Area='near'|'middle'|'far';
export type Routine={area:Area;kicker:string;runner:string;target:string;guard:string;coach:string;trained?:string};
export type Call={club:string;position:string;duty:'attack'|'cover';limit:number;until:string;created:string;responses?:{id:string;seller:string;fee:number;loan:boolean}[]};
export type Preparation={club:string;corner?:Routine;free?:Routine;call?:Call;last?:{day:string;attempts:number;contacts:number;shots:number;counters:number}};
export const emptyRoutine=():Routine=>({area:'middle',kicker:'',runner:'',target:'',guard:'',coach:''});
export const current=(g:Game):Preparation=>g.preparation?.club===g.teamId?g.preparation:{club:g.teamId};
export const coaches=(g:Game)=>(g.office?.staff||[]).filter(s=>s.role==='assistant'||s.role==='coach');
function manage(g:Game){
 if(g.match||g.career?.mode==='owner'||g.career?.clubJob===null)throw Error('클럽 감독으로 경기 전에 설정하세요.');
}
export function rehearse(g:Game,kind:'corner'|'free',r:Routine){
 manage(g);
 const chosen=[r.kicker,r.runner,r.target,r.guard].filter(Boolean);
 if(new Set(chosen).size!==chosen.length)throw Error('각 역할에 다른 선수를 지정하세요.');
 const roster=g.players.filter(p=>p.teamId===g.teamId&&!p.injury&&role(p.pos)!=='GK');
 if(chosen.some(id=>!roster.some(p=>p.id===id)))throw Error('출전 가능한 필드 선수를 선택하세요.');
 const done=new Map(roster.map(p=>[p.id,spendSession(p,'전술',g.day)]));
 if([...done.values()].filter(x=>!x.rest).length<4)throw Error('이번 주 훈련 시간이 부족합니다.');
 return {...g,players:g.players.map(p=>{const x=done.get(p.id);return !x||x.rest?p:{...x.player,fitness:Math.max(0,p.fitness-2)};}),
  preparation:{...current(g),[kind]:{...r,trained:g.day}}};
}
// Use the players still on the pitch on every restart; no stale substitute IDs.
export function contest(g:Game,xi:Player[],r:Routine,opposition:number,rnd:()=>number){
 const pool=xi.slice(1).filter(Boolean);
 function choose(id:string,weight:(p:Player)=>number){
  const p=pool.find(p=>p.id===id)||pool.sort((a,b)=>weight(b)-weight(a))[0];pool.splice(pool.indexOf(p),1);return p;
 }
 const k=choose(r.kicker,p=>matchSkills(p).passing),a=choose(r.target,p=>matchSkills(p).defending+p.rating),
  n=choose(r.runner,p=>matchSkills(p).shooting+matchSkills(p).dribbling),d=choose(r.guard,p=>matchSkills(p).defending);
 const receiver=r.area==='near'?n:a,trained=r.trained&&weekKey(g.day)===weekKey(r.trained);
 const bonus=trained?.06+(coaches(g).find(s=>s.id===r.coach)?.rating||0)/1600:0;
 const contact=rnd()<.52+bonus+(matchSkills(k).passing+receiver.rating-2*opposition)/240+(r.area==='near'?.09:r.area==='far'?-.05:0);
 const attempt=contact&&rnd()<.55+bonus+(matchSkills(receiver).shooting-65)/160+(r.area==='far'?.14:r.area==='near'?-.09:0);
 const counter=!contact&&rnd()<.23+(70-matchSkills(d).defending)/210+(r.area==='far'?.06:0);
 return {k,receiver,contact,attempt,counter};
}
export function advertise(g:Game,position:string,duty:Call['duty'],limit:number,days:number){
 manage(g);
 if(!['GK','DF','MF','FW'].includes(position)||!Number.isFinite(limit)||limit<0||![7,14,28].includes(days))throw Error('조건을 확인하세요.');
 const until=new Date(Date.parse(g.day)+days*86400000).toISOString().slice(0,10);
 return {...g,preparation:{...current(g),call:{club:g.teamId,position,duty,limit,until,created:g.day}}};
}
export function replies(g:Game):Game{
 const prep=current(g),a=prep.call;
 if(!a||a.club!==g.teamId||a.created>=g.day)return g;
 if(g.day>a.until)return {...g,preparation:{...prep,call:undefined}};
 if(a.responses)return g;
 const clubs=new Set(g.teams.filter(playingClub).map(t=>t.id)),contracts=new Map(g.finance?.contracts.map(c=>[c.player,c]));
 const proposals=[] as NonNullable<Call['responses']>;
 for(const p of g.players){
  if(p.teamId===g.teamId||!clubs.has(p.teamId)||role(p.pos)!==a.position||p.injury)continue;
  const c=contracts.get(p.id);if(c?.loan)continue;
  const loan=p.age<=23&&p.potential>p.rating+2;
  if(!loan&&!(c&&Date.parse(c.end)-Date.parse(g.day)<365*86400000)&&p.age<30)continue;
  const skills=matchSkills(p);
  if(a.position!=='GK'&&(a.duty==='attack'?skills.shooting+skills.passing:skills.defending*2)<p.rating*1.56)continue;
  if(hash(p.id+a.created)%4!==0||p.value*(loan?.06:.5)>a.limit)continue;
  const fee=Math.ceil(askingPrice(g,p,g.teamId).ask*(loan?.12:1));
  if(fee>a.limit||proposals.some(q=>q.seller===p.teamId))continue;
  proposals.push({id:p.id,seller:p.teamId,fee,loan});if(proposals.length===6)break;
 }
 return {...g,preparation:{...prep,call:{...a,responses:proposals}}};
}
