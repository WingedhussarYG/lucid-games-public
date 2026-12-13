'use client';
import {useState} from 'react';
import {closed,type Briefing} from '@/lib/press-room';
import type {WorldMedia,MediaAction} from '@/lib/world-media';
import {useLanguage,mediaLabel} from './language-provider';
import {lexicon} from './market-words';
import './press-room.css';
type Props={data?:WorldMedia['press'];onAction:(a:MediaAction)=>void;disabled:boolean};
const signed=(n:number)=>(n>0?'+':'')+n;
const question=(q:Briefing,i:number,hard:boolean)=>i===4?'repair':i===3?(q.replies[2].choice===4?'silence':q.replies[0].choice===6?'reveal':'recheck'):i===0?(q.result==='pre'?q.sport:q.pledge&&q.result!=='win'?'broken':'q'+q.result):i===1?'f'+q.replies[0].choice:hard?'hard':'last';
const answer=(q:Briefing,i:number,c:number)=>c===6?'plan'+q.sport:c>=4?'a'+c:(i>=3?'e':i===2?'c':i===1||q.result==='win'||q.result==='loss'||q.result==='draw'?'b':'a')+c;
function Session({q,data,onAction,disabled}:{q:Briefing}&Props){
 const [tone,setTone]=useState(0),t=lexicon(useLanguage()),step=q.replies.length,who=(q.seed+step)%5,rapport=data?.contacts?.[who]??0,hard=rapport<0||(data?.press??0)<0||(data?.fans??50)<44;
 const reporter=['J. Vega · Matchday','M. Choi · Tribune','T. Mori · Arena','A. Fox · The Desk','L. Roy · Sport 24'];
 const phase=q.result==='season'?'season':q.result==='pre'?'pre':'post';
 return <details className="pr-event" open={!closed(q)}>
  <summary>{t(phase)} · {q.date} · {mediaLabel(q.topic)} <small>{closed(q)?t('end'):(step+1)+'/'+(q.limit??3)}</small></summary>
  {q.replies.map((r,i)=><div className="pr-quote" key={'quote'+i}><span><small>{reporter[(q.seed+i)%5]} · {t(question(q,i,false))}</small><br/>{t('tone'+r.tone)} · “{t(answer(q,i,r.choice))}”</span><small>{t('fans')} {signed(r.fans)} · {t('room')} {signed(r.room)}</small></div>)}
  {!closed(q)&&<div className="pr-question"><small>{reporter[who]} · {t('trust')} {signed(rapport)}</small>
   <h4 aria-live="polite">{t(rapport<=-3&&step===2?'tough':question(q,step,hard))}</h4>
   <div className="pr-tone">{[0,1,2].map(n=><button type="button" key={'tone'+n} aria-pressed={tone===n} onClick={()=>setTone(n)}>{t('tone'+n)}</button>)}</div>
   <div className="pr-answer">{(q.result==='pre'&&!step?[6,0,1,2,3,4,5]:[0,1,2,3,4,5]).map(c=><button type="button" key={'answer'+c} data-answer={c} disabled={disabled} onClick={()=>onAction({type:'press',step,id:q.id,tone,choice:c})}>{t(answer(q,step,c))}</button>)}</div>
  </div>}
 </details>;
}
export function PressRoom(props:Props){
 const p=props.data,t=lexicon(useLanguage());
 return p?<section translate="no" className="pr-room"><header><strong>{t('title')}</strong><small>{t('fans')} {p.fans} · {t('room')} {p.room} · {t('media')} {signed(p.press)}</small></header>
 {p.active.map(q=><Session key={q.id} q={q} {...props}/>)}</section>:null;
}
export function PressFeed({data:p}:{data?:WorldMedia['press']}){
 const t=lexicon(useLanguage());
 if(!p)return null;
 const users=['@northside','@frontrow','@nightshift','@since98','@upstairs','@awaydays','@stopwatch','@huddle','@seventh','@seasonpass','@southgate','@thebench'];
 return <>{p.active.concat(p.past).flatMap(q=>q.replies.map((r,i)=>{
  const seed=q.seed+i*13+r.tone*5+r.choice*7,who=(n:number)=>users[(seed+n)%users.length];
  const pro=r.fans>0||(r.fans===0&&seed%2===1);
  const lines=i>=3&&r.choice<4?['split'+r.choice,'retort',r.tone===2?'echo':'r'+seed%3]:[(pro?'y':'n')+r.choice,(pro?'n':'y')+r.choice,'r'+seed%3,'r'+(q.result==='pre'?5:3+seed%2),['cool','warm','hot'][r.tone]];
  if(r.tone===2&&i<3)lines.push('echo');
  if(q.pledge)lines.push(q.result==='win'?'credit':'revisit');
  if(i&&q.replies[i-1].choice!==r.choice&&Math.abs(q.replies[i-1].choice-r.choice)>=2)lines.push('trend');
  if(r.tone===2||!pro||seed%3===0)lines.push('clash','context');
  return <article translate="no" key={q.id+'-'+i} className="wm-post pr-thread"><small>{t('title')} · {mediaLabel(q.topic)} · {q.date}</small><h4>“{t(answer(q,i,r.choice))}”</h4>
   {lines.map((line,j)=><div key={'fan'+j} className={j>0&&j!==4?'pr-reply':''}><strong>{who(j===2?0:j)}</strong> {j>0&&j!==4&&<small>↪ {who(j===2?1:j===lines.length-1&&line==='context'?j-1:0)} </small>}{t(line)} <small>♡ {Math.round((12+(seed+j*43)%85)*(1+(j<2?(j===0?1:-1)*Math.abs(r.fans)*.15:0)))}</small></div>)}
  </article>;
 }).reverse())}</>;
}
