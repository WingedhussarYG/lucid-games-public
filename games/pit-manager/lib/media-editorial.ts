import {buildContextualMatchVoices,contextualRaceVoice} from './contextual-match';
const newVoices=new Set(['clinch','regularFirst','relegation','lastPlace','retirement','callup','promotion','rivalLoss','underdog','majorTitle','nationalTitle','nationalExit','driverClinch','driverLast','upset']);
import type {WorldMedia,MediaSnapshot,NewsArticle,FanPost} from './world-media';
import {mediaKey} from './world-media';
/** Original fictional editorial copy, selected from recorded career facts only. */
export function enrichMedia(m:WorldMedia,s:MediaSnapshot){
 const contextual=buildContextualMatchVoices(s);
 const own=new Set([s.club,...s.national]),cs=new Map(s.competitions.map(c=>[c.id,c]));
 const matches=s.matches.filter(r=>r.date>=s.seasonStart&&r.date<=s.date).sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id));
 const generated=new Map<string,FanPost[]>();
 const fans=(a:NewsArticle,event:string,fields:string[],count=3)=>{
  const size=newVoices.has(event)?4:['win','loss'].includes(event)?6:3,offset=parseInt(mediaKey(a.id+event),36)%size;
  generated.set(a.id,Array.from({length:count},(_,i)=>{const n=parseInt(mediaKey(a.id+':voice:'+i),36),base=['winning','revival','closeWin','internationalWin','podium'].includes(event)?'win':['losing','closeLoss','internationalLoss','raceLoss'].includes(event)?'loss':event,matchEvent=['win','loss','draw','winning','losing','revival','closeWin','closeLoss','internationalWin','internationalLoss','podium','raceLoss'].includes(event),chosen=i===2&&matchEvent&&s.sport?'sport.'+s.sport:i===1?base:event,variants=newVoices.has(chosen)?4:['win','loss'].includes(chosen)?6:3;return {id:a.id+':'+i,article:a.id,season:a.season,date:a.date,author:'@'+['terrace','awaydays','seasonseat','finalwhistle','clubnotes','aftergame'][n%6]+'_'+String(n%10000).padStart(4,'0'),reaction:'world',variant:'fan.'+chosen+'.'+((offset+i)%variants),fields,likes:7+n%630};}));
 };
 for(const a of m.articles){
  if(a.eventKey){fans(a,a.eventKey,a.fields,a.eventKey==='majorTitle'||a.eventKey==='nationalTitle'?4:3);continue;}
  if(a.template==='ownerReview'||a.template==='managerReview')continue;
  const preserved=a.paragraphs;a.paragraphs=[];
  const para=(key:string,fields:string[])=>a.paragraphs!.push({key,fields});
  if(a.template==='result'){
   const r=matches.find(r=>a.id===s.year+':match:'+r.id);if(!r)continue;
   const team=own.has(r.home)?r.home:r.away,name=team===r.home?r.homeName:r.awayName,comp=cs.get(r.competition);
   // Club and national-team sequences never bleed into one another.
   const history=matches.slice(0,matches.indexOf(r)+1).filter(x=>x.home===team||x.away===team);
   const outcome=(x:typeof r)=>!x.winner?'draw':x.winner===team?'win':'loss';
   const result=outcome(r),recent=history.slice(-5),run=history.slice().reverse().findIndex(x=>outcome(x)!==result),streak=run<0?history.length:run;
   const prior=history.slice(0,-1).reverse(),losing=prior.findIndex(x=>outcome(x)!=='loss'),priorLosses=losing<0?prior.length:losing;
   para('report.form',[name,String(recent.length),String(recent.filter(x=>outcome(x)==='win').length),String(recent.filter(x=>outcome(x)==='draw').length),String(recent.filter(x=>outcome(x)==='loss').length)]);
   if(streak>=3&&result!=='draw')para('report.'+result+'Streak',[name,String(streak)]);
   const next=(s.fixtures||[]).filter(f=>f.date>=r.date&&f.id!==r.id&&(f.home===team||f.away===team)).sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id)).find(f=>f.date>r.date);
   if(next)para('report.next',[name,next.date,next.homeName,next.awayName,cs.get(next.competition)?.name||next.competition]);
   let event:string=result;
   const diff=Math.abs(r.score[0]-r.score[1]),close=diff>0&&diff<=(s.sport==='football-us'?7:1);
   if(close&&result!=='draw')event=result==='win'?'closeWin':'closeLoss';
   if(comp?.international||comp?.national)event=result==='win'?'internationalWin':result==='loss'?'internationalLoss':'draw';
   if(streak>=3&&result!=='draw')event=result==='win'?'winning':'losing';
   if(result==='win'&&priorLosses>=3)event='revival';
   const voice=contextual.get(r.id);
   if(voice)fans(a,voice.event,voice.fields,4);else fans(a,event,[name,r.score.join(' : '),String(streak),comp?.name||r.competition,String(diff)]);
  }else if(a.template==='champion'){
   const c=s.competitions.find(c=>a.id===s.year+':champion:'+c.id+':'+c.season);if(!c)continue;
   para('report.champion',[c.name,c.champion||'',String(c.played)]);
   if(c.runnerUpName)para('report.runnerUp',[c.runnerUpName,c.name]);
   if(c.margin!==undefined)para('report.margin',[String(c.margin)]);
   const second=!!c.runnerUpId&&own.has(c.runnerUpId),won=!!c.championId&&own.has(c.championId);
   fans(a,second?'runnerUp':won&&c.national?'internationalTitle':'champion',[second?c.runnerUpName||s.clubName:c.champion||'',c.name,c.margin===undefined?'':String(c.margin)]);
  }else if(a.template==='race'){
   const r=s.races?.find(r=>a.id===s.year+':race:'+r.id);if(!r)continue;
   if(r.ownPosition!==undefined)para('report.raceOwn',[s.clubName,String(r.ownPosition)]);
   const event=r.ownPosition===1?'win':r.ownPosition&&r.ownPosition<=3?'podium':'raceLoss';
   const raceVoice=contextualRaceVoice({id:s.club,name:s.clubName},{name:r.name,ownPosition:r.ownPosition,winnerTeamId:r.winnerTeamId,winnerTeamName:r.team});
   if(raceVoice)fans(a,raceVoice.event,raceVoice.fields,4);else fans(a,event,[s.clubName,r.name,String(r.ownPosition||''),r.winner]);
   para('report.podium',[r.podium.join(' · ')]);
  }else if(a.template==='finance'){
   if(a.date===s.date&&s.finance){para('report.financeOperating',[s.clubName,s.finance.period,String(s.finance.operating),s.currency]);para('report.financeBusiness',[String(s.finance.business),s.currency]);}else a.paragraphs=preserved;
  }else if(a.template==='operation'){
   const op=s.operations.find(op=>a.id===s.year+':operation:'+op.id),body=op?.body||'';
   // Only confirmed public transactions; private board appraisals and offers stay private.
   const kind=op?.kind||(/영입 완료|영입을 완료|계약 완료|FA 계약|영입 확정/.test(body+' '+op?.title)?'transferIn':/매각 완료|매각 ·|이적 확정|포스팅 수입/.test(body+' '+op?.title)?'transferOut':/재계약 완료|연장 계약/.test(body)?'contract':/시설 확충|시설 확장.*완료|시설.*완공/.test(body)?'facility':undefined);
   if(kind){para('report.'+kind,[s.clubName]);fans(a,kind,[s.clubName]);}
  }else if(a.template==='roundup')para('report.world',[a.fields[0],a.fields[1]]);
  else if(a.template==='progress')para('report.progress',[a.fields[0],String(Math.max(0,Number(a.fields[2])-Number(a.fields[1])))]);
  else if(a.template==='season'||a.template==='opening')fans(a,'opening',[a.fields[0]]);
 }
 const untouched=m.posts.filter(p=>!generated.has(p.article));
 m.posts=[...untouched,...[...generated.values()].flat()].sort((a,b)=>b.date.localeCompare(a.date)||a.id.localeCompare(b.id)).slice(0,12000);
 m.articles=m.articles.slice(0,12000);
}
