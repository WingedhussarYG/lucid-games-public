import {z} from 'zod';
import type {MediaSnapshot,WorldMedia} from './world-media';
const int=(max:number,min=0)=>z.number().int().min(min).max(max);
const reply=z.object({choice:int(6),tone:int(2),fans:int(5,-5),room:int(5,-5)});
const session=z.object({id:z.string().max(50),year:int(3000,1900),date:z.string().max(30),topic:z.string().max(130),sport:z.string().max(20),result:z.enum(['pre','win','loss','draw','season']),seed:int(65535),national:z.boolean(),replies:z.array(reply).max(5),limit:int(5,3).optional(),pledge:z.boolean().optional(),asked:z.string().max(30).optional()});
export const pressSchema=z.object({contacts:z.array(int(10,-10)).length(5).optional(),year:int(3000,1900).optional(),fans:int(100),room:int(100),budget:int(4),press:int(10,-10),active:z.array(session).max(2),past:z.array(session).max(8)});
export type Briefing=z.infer<typeof session>;
export type PressAction={type:'press';id:string;step:number;choice:number;tone:number};
export const closed=(q:Briefing)=>q.replies.length>=(q.limit??3)||q.replies.some(r=>r.choice===5);
function hash(s:string){let h=2166136261;for(const c of s)h=Math.imul(h^c.charCodeAt(0),16777619);return h>>>0;}
export function refreshPress(m:WorldMedia,s:MediaSnapshot){
 const p=m.press??={fans:50,room:50,budget:4,press:0,active:[],past:[]} as z.infer<typeof pressSchema>;
 const old=p.active;
 if(p.year!==s.year){p.budget=4;p.year=s.year;}
 const active:Briefing[]=[];
 function add(event:string,team:string,date:string,topic:string,result:Briefing['result']){
  const key=hash([s.sport,s.year,team,event].join('/')),id='mic-'+key.toString(36)+'-'+result;
  const prev=old.concat(p.past).find(q=>q.id===id);
  const pledge=old.concat(p.past).find(q=>q.id==='mic-'+key.toString(36)+'-pre')?.replies[0]?.choice===0;
  active.push(prev||{id,year:s.year,date,topic:topic.slice(0,130),sport:s.sport||'',result,seed:key%65536,national:s.national.includes(team),replies:[],pledge});
 }
 if(s.sport==='racing'){
  const r=s.races?.at(-1);
  if(r)add(r.id,s.club,r.date,r.name+(r.ownPosition?' · P'+r.ownPosition:''),r.ownPosition===1?'win':(r.ownPosition||99)<=10?'draw':'loss');
  if(s.nextRace)add(s.nextRace.id+':race',s.club,s.nextRace.date,s.nextRace.name,'pre');
 }else{
  const owned=(x:{home:string;away:string})=>[s.club,...s.national].find(t=>t&&(x.home===t||x.away===t));
  const done=new Set<string>();
  let last:MediaSnapshot['matches'][number]|undefined,next:NonNullable<MediaSnapshot['fixtures']>[number]|undefined;
  for(const x of s.matches)if(owned(x)){done.add(x.id);if(!last||last.date<=x.date)last=x;}
  for(const x of s.fixtures||[])if(x.date>=s.date&&(!next||x.date<next.date)&&!done.has(x.id)&&owned(x))next=x;
  if(last){const t=owned(last)!,diff=(last.score[0]-last.score[1])*(t===last.home?1:-1);
   add(last.id,t,last.date,last.homeName+' '+last.score.join('–')+' '+last.awayName,last.winner?(last.winner===t?'win':'loss'):diff===0?'draw':diff>0?'win':'loss');}
  if(next)add(next.id,owned(next)!,next.date,next.homeName+' vs '+next.awayName,'pre');
 }
 if(!active.length)add('season',s.club,s.seasonStart,s.clubName,'season');
 p.past=[...old,...p.past].filter(q=>q.replies.length&&q.year>=s.year-1&&!active.some(a=>a.id===q.id)).slice(0,8);
 p.active=active;
}
const clamp=(x:number,max=100,min=0)=>Math.min(max,Math.max(min,x));
export function answerPress(host:unknown,m:WorldMedia,a:PressAction){
 const p=m.press,q=p?.active.find(v=>v.id===a.id);
 if(!p||!q||closed(q)||a.step!==q.replies.length||![0,1,2,3,4,5,6].includes(a.choice)||a.choice===6&&(q.result!=='pre'||a.step!==0)||![0,1,2].includes(a.tone))return;
 const {choice:c,tone:t}=a;
 const loss=q.result==='loss',win=q.result==='win',step=q.replies.length;
 const repeat=step>0&&q.replies[step-1].choice===c;
 const fans=clamp([loss?-2:2,loss?0:1,win?-2:1,loss?3:1,-2,0,1][c]+(t===1&&c<=1?1:t===2&&c!==2?-1:0)-(repeat?1:0)-(loss&&q.pledge&&step===0&&c!==3?1:0),5,-5);
 const room=clamp([loss?-1:1,2,-2,1,-1,0,1][c]+(t===2?-1:0)-(repeat?1:0),5,-5);
 // Only a new controversial exchange opens the floor again. Completed legacy interviews stay closed.
 if(c!==5&&((step===2&&(c===4||t===2||q.replies[0]?.choice===6||p.press<=-3))||
    (step===3&&(t===2||c===2||c===4))))q.limit=step+2;
 q.replies.push({choice:c,tone:t,fans,room});
 p.fans=clamp(p.fans+fans);p.room=clamp(p.room+room);
 const contacts=p.contacts??=[0,0,0,0,0],who=(q.seed+step)%5;
 contacts[who]=clamp(contacts[who]+(c===4||t===2?-2:c===5?-1:repeat?0:1),10,-10);
 p.press=clamp(p.press+(c===4||t===2?-2:c===5?0:1),10,-10);
 if(closed(q)&&c!==5&&!q.national&&p.budget>0){
  const board=(host as {boardTrust?:{score:number}}).boardTrust;
  const net=q.replies.reduce((sum,r)=>sum+r.fans+r.room,0);
  if(board&&Number.isFinite(board.score)&&Math.abs(net)>=4){board.score=clamp(board.score+Math.sign(net));p.budget--;}
 }
}
