'use client';
import {useState} from 'react';
import {Button} from './ui/button';
import {Input} from './ui/input';
import {Textarea} from './ui/textarea';
import {Select,SelectContent,SelectItem,SelectTrigger,SelectValue} from './ui/select';
import {DialogDescription,DialogFooter,DialogHeader,DialogTitle} from './ui/dialog';
import {SPORTS,money,type Action,type NativeClub} from '@/lib/empire-game';
import {footballForms} from '@/lib/football-rules';
import {ACQUISITION_FORMS,acquisitionSchema,customClubSchema,type AcquisitionInput,type CustomClubInput} from '@/lib/empire-sandbox';

type Props={club?:NativeClub;group:string;busy:boolean;restructure?:boolean;onConfirm:(action:Action)=>Promise<unknown>;onCancel:()=>void};
export function SandboxAcquisition({club,group,busy,restructure=false,onConfirm,onCancel}:Props){
 const [custom,setCustom]=useState<CustomClubInput>({name:'',city:'',sport:'football',league:'',price:100000000,fans:50000,strength:65});
 const [deal,setDeal]=useState<AcquisitionInput>(club?.acquisition??{kind:'full',share:100,profitShare:100,entity:group,cost:club?.price??100000000,terms:''});
 const [error,setError]=useState('');
 const field=<K extends keyof AcquisitionInput>(k:K,v:AcquisitionInput[K])=>setDeal(d=>({...d,[k]:v}));
 const numeric=(v:string)=>v.trim()===''?NaN:Number(v);
 const inputNumber=(v:number)=>Number.isFinite(v)?v:'';
 async function submit(){
  const parsed=acquisitionSchema.safeParse(deal),target=club?null:customClubSchema.safeParse(custom);
  if(!parsed.success||target&&!target.success){setError('구단 정보와 인수 조건을 확인하세요. 지분·손익 배분율은 0~100%, 금액은 0 이상입니다.');return;}
  try{setError('');await onConfirm({type:restructure?'ownership':'acquire',id:club?.id,acquisition:parsed.data,...(!club&&target?.success?{customClub:target.data}:{})});onCancel();}catch(e){setError((e as Error).message);}
 }
 return <><DialogHeader><DialogTitle>{club?.name??'원하는 구단 직접 등록'} · {restructure?'소유 구조 변경':'자유 인수'}</DialogTitle><DialogDescription>자본·협상·동일 리그 보유 제한 없이 즉시 반영됩니다. 지분과 손익 배분율은 각각 설정할 수 있습니다.</DialogDescription></DialogHeader>
 <div className="acquisition-form">{club&&footballForms(club)&&<p className="financial-warning">회원·리그 기반 구단입니다. 샌드박스에서 지분을 인수하면 가상 소유 계약으로 기록됩니다.</p>}
 {!club&&<div className="sandbox-form-grid">
  <label>구단 이름<Input aria-label="구단 이름" maxLength={80} value={custom.name} onChange={e=>setCustom({...custom,name:e.target.value})}/></label>
  <label>연고지 · 국가<Input aria-label="연고지 · 국가" maxLength={60} value={custom.city} onChange={e=>setCustom({...custom,city:e.target.value})}/></label>
  <label>종목<Select value={custom.sport} onValueChange={v=>setCustom({...custom,sport:v as CustomClubInput['sport']})}><SelectTrigger aria-label="직접 등록 종목" className="w-full"><SelectValue/></SelectTrigger><SelectContent>{Object.entries(SPORTS).map(([v,l])=><SelectItem key={v} value={v}>{l}</SelectItem>)}</SelectContent></Select></label>
  <label>참가 리그<Input aria-label="참가 리그" maxLength={80} value={custom.league} onChange={e=>setCustom({...custom,league:e.target.value})}/></label>
  <label>구단 평가액 · USD<Input type="number" min={0} max={1e15} aria-label="구단 평가액" value={inputNumber(custom.price)} onChange={e=>setCustom({...custom,price:numeric(e.target.value)})}/></label>
  <label>팬 규모<Input type="number" min={0} max={100000000} aria-label="팬 규모" value={inputNumber(custom.fans)} onChange={e=>setCustom({...custom,fans:numeric(e.target.value)})}/></label>
  <label>경쟁력 · 1~100<Input type="number" min={1} max={100} aria-label="경쟁력" value={inputNumber(custom.strength)} onChange={e=>setCustom({...custom,strength:numeric(e.target.value)})}/></label>
 </div>}
 <label>인수 형태<Select value={deal.kind} onValueChange={v=>{const f=ACQUISITION_FORMS.find(f=>f.id===v)!;setDeal(d=>({...d,kind:f.id,share:f.share,profitShare:f.profit,cost:Math.round((club?.price??custom.price)*f.cost)}));}}><SelectTrigger aria-label="인수 형태" className="w-full"><SelectValue/></SelectTrigger><SelectContent>{ACQUISITION_FORMS.map(f=><SelectItem key={f.id} value={f.id}>{f.name}</SelectItem>)}</SelectContent></Select></label>
 <p className="enterprise-callout">{ACQUISITION_FORMS.find(f=>f.id===deal.kind)?.description}</p>
 <div className="sandbox-form-grid">
  <label>보유 지분 · %<Input type="number" min={0} max={100} step="0.1" aria-label="보유 지분" value={inputNumber(deal.share)} onChange={e=>field('share',numeric(e.target.value))}/></label>
  <label>손익 배분율 · %<Input type="number" min={0} max={100} step="0.1" aria-label="손익 배분율" value={inputNumber(deal.profitShare)} onChange={e=>field('profitShare',numeric(e.target.value))}/></label>
  <label>인수 주체<Input aria-label="인수 주체" maxLength={80} value={deal.entity} onChange={e=>field('entity',e.target.value)}/></label>
  <label>계약 금액 · USD<Input type="number" min={0} max={1e15} aria-label="계약 금액" value={inputNumber(deal.cost)} onChange={e=>field('cost',numeric(e.target.value))}/></label>
 </div>
 <label>계약 명칭 · 추가 조건<Textarea aria-label="계약 명칭 · 추가 조건" maxLength={300} rows={2} value={deal.terms} onChange={e=>field('terms',e.target.value)} placeholder="예: 가족 소유 법인 편입, 팬 공동 출자, 10년 운영권"/></label>
 <p className="fine-note">구단 평가액에 보유 지분을 반영하고, 주간 손익에 배분율을 적용합니다. 추가 조건은 계약 기록으로 보관합니다. 샌드박스에서는 모든 경영 기능을 사용할 수 있습니다.</p>
 <div className="deal-summary"><span>계약 금액 <b>{Number.isFinite(deal.cost)?money(deal.cost):'입력 필요'}</b></span><span>거래 후 가용 자본 <b>∞ 무제한</b></span></div>
 {error&&<p role="alert" className="negative">{error}</p>}
 </div>
 <DialogFooter><Button variant="outline" disabled={busy} onClick={onCancel}>취소</Button><Button disabled={busy} onClick={()=>void submit()}>{busy?'저장 중…':restructure?'소유 구조 적용':'즉시 인수'}</Button></DialogFooter></>;
}
