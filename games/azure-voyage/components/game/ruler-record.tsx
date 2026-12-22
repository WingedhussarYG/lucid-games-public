'use client';
import {useMemo,useState} from 'react';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {Dialog,DialogContent,DialogHeader,DialogTitle,DialogDescription} from '@/components/ui/dialog';
import {createGrandStrategy} from '@/lib/grand-strategy';
import {rulerNations,type RulerSummary} from '@/lib/ruler-record';
import type {PlayRecord} from '@/lib/access-policy';
import type {Game,Action} from '@/lib/game';
import {strategyLabels} from './strategy-labels';

type Props={
 s:Game;
 record:PlayRecord;
 summary:RulerSummary|null;
 disabled:boolean;
 act:(a:Action)=>Promise<boolean|undefined>;
 onRecord:(record:PlayRecord)=>void;
};
// A ruler game is a separate sandbox record. This control starts it, opens it and leaves it.
export function RulerRecordControl({s,record,summary,disabled,act,onRecord}:Props){
 const {t,m,locale}=useUiLocale(),l=strategyLabels(locale);
 const [open,setOpen]=useState(false),[nation,setNation]=useState(''),[confirmed,setConfirmed]=useState(false);
 const nations=useMemo(()=>open?rulerNations(createGrandStrategy(s,0)):[],[open,s.seed]);
 const chosen=nations.includes(nation)?nation:nations.includes(s.nationality)?s.nationality:nations[0]??'';
 if(record==='ruler')return <span className="ruler-control"><button type="button" disabled={disabled} onClick={()=>onRecord('main')}>{l('ruleLeave')}</button></span>;
 async function start(){
  if(await act({type:'rulerStart',name:chosen,...(summary?{confirmed:true}:{})})){setOpen(false);onRecord('ruler');}
 }
 return <span className="ruler-control">
  {summary&&<button type="button" disabled={disabled} onClick={()=>onRecord('ruler')}>{l('ruleOpen')} · {t(summary.nation)}</button>}
  <button type="button" disabled={disabled} onClick={()=>{setConfirmed(false);setOpen(true);}}>{l('rule')}</button>
  <Dialog open={open} onOpenChange={next=>{if(!disabled)setOpen(next);}}>
   <DialogContent className="ruler-dialog">
    <DialogHeader><DialogTitle>{l('rule')}</DialogTitle><DialogDescription>{l('ruleNote')}</DialogDescription></DialogHeader>
    <div className="ruler-form">
     <label>{l('ruleNation')}<select value={chosen} onChange={e=>setNation(e.target.value)}>{nations.map(x=><option key={x} value={x}>{t(x)}</option>)}</select></label>
     {summary&&<>
      <p>{l('ruleManage')} · {t(summary.nation)} · {m('전략 {0}개월',[summary.month])}</p>
      <label className="ruler-check"><input type="checkbox" checked={confirmed} onChange={e=>setConfirmed(e.target.checked)}/><span>{l('ruleReplace')}</span></label>
     </>}
     <div className="ruler-actions">
      <button type="button" disabled={disabled} onClick={()=>setOpen(false)}>{l('cancel')}</button>
      <button type="button" className="gold" disabled={disabled||!chosen||!!summary&&!confirmed} onClick={()=>void start()}>{l('rule')}</button>
     </div>
    </div>
   </DialogContent>
  </Dialog>
 </span>;
}
