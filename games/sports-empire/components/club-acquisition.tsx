'use client';
import {localiseText} from './language-provider';
import {useState} from 'react';
import {Button} from './ui/button';
import {DialogHeader,DialogTitle,DialogDescription,DialogFooter} from './ui/dialog';
import {SandboxAcquisition} from './sandbox-acquisition';
import {ACQUISITION_FORMS,standardAcquisition} from '@/lib/empire-sandbox';
import {footballForms,footballGovernance,GOVERNANCE_LABEL} from '@/lib/football-rules';
import {money,type NativeClub,type Action} from '@/lib/empire-game';
export function ClubAcquisition({club,group,busy,sandbox,cash,premium=0,week,restructure,onConfirm,onCancel}:{club?:NativeClub;group:string;busy:boolean;sandbox:boolean;cash:number;premium?:number;week:number;restructure?:boolean;onConfirm:(a:Action)=>Promise<unknown>;onCancel:()=>void}){
 const [form,setForm]=useState(club&&footballForms(club)?'management':'full'),[error,setError]=useState('');if(sandbox)return <SandboxAcquisition club={club} group={group} busy={busy} restructure={restructure} onConfirm={onConfirm} onCancel={onCancel}/>;if(!club)return null;
 const deal=standardAcquisition(form,club,week,group,premium),selected=ACQUISITION_FORMS.find(f=>f.id===form)!;
 return <><DialogHeader><DialogTitle>{club.name} 인수 검토</DialogTitle><DialogDescription>투자 비율과 경영 권한을 선택하세요. 인수 이후 계약에 따른 수익과 의무가 적용됩니다.</DialogDescription></DialogHeader>{club.catalogNote&&<p className="text-xs text-muted-foreground">{club.catalogNote}</p>}<div className="acquisition-form"><label>인수 방식<select className="empire-native-select" value={form} onChange={e=>setForm(e.target.value)}>{ACQUISITION_FORMS.filter(f=>f.id!=='custom'&&(!footballForms(club)||footballForms(club)!.includes(f.id))).map(f=><option key={f.id} value={f.id}>{localiseText(f.name)}</option>)}</select></label><div className="enterprise-callout">{deal.terms}</div>{footballForms(club)&&<p className="fine-note">{GOVERNANCE_LABEL[footballGovernance(club)]} 구단입니다. 지분 매매 대신 게임상 운영 계약으로 참여합니다.</p>}<div className="deal-summary"><span>보유 지분 <b>{deal.share}%</b></span><span>손익 배분 <b>{deal.profitShare}%</b></span><span>계약 기간 <b>{selected.weeks?selected.weeks+'주':footballForms(club)?'회원·공익 참여':'영구 지분'}</b></span>{premium>0&&<span>경쟁 입찰 프리미엄 <b>{(premium*100).toFixed(0)}%</b></span>}<span>인수 금액 <b>{money(deal.cost)}</b></span><span>거래 후 가용 자금 <b>{money(cash-deal.cost)}</b></span></div>{error&&<p role="alert" className="negative">{error}</p>}</div><DialogFooter><Button variant="outline" disabled={busy} onClick={onCancel}>취소</Button><Button disabled={busy||cash<deal.cost} onClick={()=>void onConfirm({type:'acquire',id:club.id,form}).then(onCancel).catch(e=>setError(e.message))}>인수 확정</Button></DialogFooter></>;
}
