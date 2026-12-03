'use client';
import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import {useEffect,useRef,useState} from 'react';
import {Swords} from 'lucide-react';
import {Dialog,DialogContent,DialogHeader,DialogTitle,DialogDescription} from '@/components/ui/dialog';
import {prepareRaidEntry,matchesRaidEntry,type RaidEntry} from '@/lib/raid-entry';
import {raidBoss,type RaidBoss} from '@/lib/raid-data';
import type {Action,Game} from '@/lib/game';

type Props={s:Game;boss:RaidBoss;disabled:boolean;act:(a:Action)=>Promise<boolean|undefined>;onStarted?:()=>void};
export function RaidEntryControl({s,boss,disabled,act,onStarted}:Props){
 const {t:uiText,m:uiMessage,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const [entry,setEntry]=useState<RaidEntry|null>(null),[sending,setSending]=useState(false),lock=useRef(false),cancel=useRef<HTMLButtonElement>(null);
 useEffect(()=>{setEntry(null);},[boss.id,s.port,s.raidWeek,s.raidAttempts,s.raid?.id,s.lastRaid?.id]);
 const rewardEligible=s.raidAttempts<3,blocked=(!s.sandbox&&!rewardEligible)||disabled||sending||!!s.raid;
 async function enter(){
  if(lock.current||blocked||!matchesRaidEntry(s,boss.id,entry))return;
  const selected=entry;lock.current=true;setSending(true);setEntry(null);
  try{if(await act({type:'raidChallenge',contactId:selected.bossId,confirmed:true,raidEntry:selected}))onStarted?.();}
  finally{lock.current=false;setSending(false);}
 }
 return <><button type="button" className="gold" disabled={blocked} onClick={()=>{if(!blocked)setEntry(prepareRaidEntry(s,boss.id));}}><Swords size={18}/> {uiText(rewardEligible?`도전 준비 · 주간 보상 ${3-s.raidAttempts}/3회 남음`:s.sandbox?'추가 도전 준비 · 주간 보상 제외':'이번 주 도전 완료 · 3/3회')}</button>
  <Dialog open={!!entry} onOpenChange={open=>{if(!open)setEntry(null);}}><DialogContent className="experiment-dialog" onOpenAutoFocus={e=>{e.preventDefault();cancel.current?.focus();}}><DialogHeader><DialogTitle>{uiMessage("{0} 전투 입장",[boss.name])}</DialogTitle><DialogDescription>{uiText(boss.captain)} · {uiText(boss.portName)} · {uiText(rewardEligible?`이번 주 ${s.raidAttempts+1}번째 보상 도전`:'추가 도전 · 주간 보상 제외')}</DialogDescription></DialogHeader>
   {uiText(rewardEligible?<p>{uiMessage("전투 입장을 누르면 주간 보상 횟수 1회를 사용합니다. 입장 후 남은 보상 횟수: {0}/3회.",[Math.max(0,2-s.raidAttempts)])}</p>:<p>{uiText("이번 주 첫 3회 도전을 모두 마쳤습니다. 추가 도전의 피해량은 주간 포상금·전리품에 반영되지 않으며, 횟수 표시는 3/3회로 유지됩니다.")}</p>)}
   <p>{uiMessage("{0} 매 전투는 직접 입장해야 시작됩니다.",[s.sandbox?'샌드박스에서는 횟수 제한 없이 도전할 수 있습니다.':'주간 3회 안에서 같은 강적에게 재도전하거나 다른 연계 항구의 강적을 선택할 수 있습니다.'])}</p>
   <div className="two-actions"><button type="button" ref={cancel} onClick={()=>setEntry(null)}>{uiText("취소")}</button><button type="button" className="gold" disabled={blocked||!matchesRaidEntry(s,boss.id,entry)} onClick={enter}>{uiText(rewardEligible?'전투 입장 · 보상 1회 사용':'전투 입장 · 주간 보상 제외')}</button></div>
  </DialogContent></Dialog></>;
}

export function RaidAttemptHistory({s}:{s:Game}){
 const {t:uiText,m:uiMessage,locale:uiLocale,n:uiName,f:uiFormat}=useUiLocale();

 const entries=s.raidEntries.filter(e=>e.week===s.raidWeek),older=Math.max(0,s.raidAttempts-entries.length),targets=Object.keys(s.raidDamage).map(id=>raidBoss(id)?.name).filter(Boolean);
 return <details className="raid-attempt-history"><summary>{uiMessage("이번 주 도전 기록 · 보상 횟수 {0}/3회 · {1}",[s.raidAttempts,s.sandbox?'도전 무제한':'주간 합산 3회'])}</summary>
  <p>{uiMessage("{0} 강적 정보 열람·전투 결과 확인·재접속은 횟수를 사용하지 않습니다.",[s.sandbox?'모든 강적을 합산해 주간 첫 3회만 보상에 반영하고, 추가 도전은 무제한입니다.':'매주 전체 강적을 합산해 3회 도전할 수 있습니다.'])}</p>
  {uiText(older>0&&<p>{uiMessage("이전 도전 {0}회 · 상세 입장 기록 없음{1}",[older,targets.length>0?` · 이번 주 교전 대상: ${targets.join(' · ')}`:''])}</p>)}
  {uiText(!s.raidAttempts&&<p>{uiText("이번 주 사용한 도전 횟수가 없습니다.")}</p>)}
  <ol>{entries.map(e=><li key={e.id}><strong>{uiMessage("{0}회차 · {1}",[e.attempt,raidBoss(e.bossId)?.name])}</strong><span>{uiMessage("{0} 입장 · {1}",[new Date(e.startedAt).toLocaleString(uiLocale,{timeZone:'Asia/Seoul'}),e.finishedAt===null?'교전 중':`종료 · 피해 ${e.damage.toLocaleString(uiLocale)}`])}</span></li>)}</ol>
 </details>;
}
