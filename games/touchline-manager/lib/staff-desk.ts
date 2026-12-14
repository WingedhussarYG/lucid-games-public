import {review43} from './transfer-offers';
import {rulesOf,type Mandate} from './mandate';
import {answerPress,closed} from './press-room';
import type {WorldMedia} from './world-media';
type Host={career?:{mode?:string;clubJob?:string|null};mode?:string;teamId?:string;club?:string;year?:number;day?:string|number;delegation?:Mandate;managerFeatures?:{media?:WorldMedia}};
type Proposal={id:string;task:'press'|'digest';date:string;count:number;label:string;keys:string[];mode:'approve'|'auto';blocked:boolean};
export type Response42={id:string;allow:boolean};
function stamp(str:string){
 let a=2166136261;for(const c of str)a=Math.imul(a^c.charCodeAt(0),16777619);
 return (a>>>0).toString(36);
}
// Actions are regenerated from current data. No writable model, prices, article list
// or answers are accepted from the client.
export function proposals(value:unknown):Proposal[]{
 const g=value as Host,d=g?.delegation,m=g?.managerFeatures?.media,box=m?.dispatch;
 if(!d?.rules||!m||!box||(g.career?.mode??g.mode)!=='manager'||g.career?.clubJob===null)return [];
 const club=g.career?.clubJob||g.teamId||g.club;
 const date=typeof g.day==='number'&&g.year?new Date(Date.UTC(g.year,0,1+g.day)).toISOString().slice(0,10):g.day;
 if(!club||box.club!==club||!date||box.date!==date)return [];
 const rules=rulesOf(d.rules),out:Proposal[]=[];
 const add=(task:Proposal['task'],keys:string[],count:number,label:string,context='')=>{
  const r=rules[task];
  if(!r||r.mode==='manual'||!count)return;
  const id=task+'-'+stamp(JSON.stringify([date,club,keys,label,count,context,r.mode,r.total]));
  const done=d.decisions?.some(a=>a.task===task&&a.date===date&&(a.id===id||a.reason==='handled'));
  if(!done)out.push({id,task,date,keys,count,label,mode:r.mode,blocked:r.mode==='auto'&&(!Number.isSafeInteger(r.total)||r.total<count)});
 };
 const q=m.press?.active.find(q=>q.year===m.season&&!q.national&&!q.pledge&&!q.replies.length&&q.result!=='pre'&&q.date<=date&&!closed(q));
 if(q&&m.press){
  const steps=q.limit??(m.press.press<=-5?4:3);
  add('press',[q.id],steps,q.topic,JSON.stringify([q.date,q.result,m.press.press]));
 }
 const unread=m.articles.filter(a=>!a.read&&a.date<=date&&((a.category==='league'&&a.template==='opening')||(a.category==='world'&&a.template==='roundup')));
 if(unread.length)add('digest',unread.map(a=>a.id).sort(),unread.length,unread.at(-1)!.date+' – '+unread[0].date);
 return out;
}
function apply(value:unknown,p:Proposal,accept:boolean){
 const g=value as Host,d=g.delegation!,m=g.managerFeatures!.media!;
 if(accept&&p.task==='digest'){
  const ids=new Set(p.keys);
  for(const a of m.articles)if(ids.has(a.id))a.read=true;
 }else if(accept){
  const q=m.press!.active.find(q=>q.id===p.keys[0])!;
  for(let step=0;step<p.count&&!closed(q);step++){
   const support=(step%2===0)!==(q.result==='loss');
   answerPress(value,m,{type:'press',id:q.id,step,choice:support?1:3,tone:0});
  }
 }
 d.decisions=[{id:p.id,date:p.date,task:p.task,cost:p.count,person:p.label,until:p.date,reason:accept?'handled':'declined'},...(d.decisions||[])].slice(0,30);
}
export function applyStaff(value:unknown){
 for(const p of proposals(value))if(p.mode==='auto'&&!p.blocked)apply(value,p,true);
}
export function respond(value:unknown,raw:unknown){
 const r=raw as Response42;
 if(!r||typeof r.id!=='string'||typeof r.allow!=='boolean')return;
 if(r.id.startsWith('renew:')){review43(value as Parameters<typeof review43>[0],r);return}
 const p=proposals(value).find(p=>p.id===r.id&&p.mode==='approve');
 if(p)apply(value,p,r.allow);
}
