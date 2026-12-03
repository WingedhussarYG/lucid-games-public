'use client';
import {useEffect,useState} from 'react';
import {Button} from './ui/button';
import {BrandMark} from './brand-mark';
import {ClubEmblem} from './club-emblem';
import {recognitionMultiplier,type Emblem} from '@/lib/empire-brand';
import type {State,NativeClub,Action} from '@/lib/empire-game';

export function BrandEditor({s,club,busy,act}:{s:State;club?:NativeClub;busy:boolean;act:(a:Action)=>void}){
 const target=club||s,b=target.brand||{awareness:100},original=JSON.stringify(b.emblem??null);
 const [name,setName]=useState(target.name),[kind,setKind]=useState('original'),[text,setText]=useState('SE'),[foreground,setForeground]=useState('#e7ca87'),[background,setBackground]=useState('#203338'),[shape,setShape]=useState<'square'|'circle'|'shield'>('shield'),[url,setUrl]=useState('');
 useEffect(()=>{setName(target.name);const m=JSON.parse(original) as Emblem|null;setKind(m?.kind||'original');if(m?.kind==='monogram'){setText(m.text);setForeground(m.foreground);setBackground(m.background);setShape(m.shape);}if(m?.kind==='image')setUrl(m.url);},[target.name,original]);
 const emblem:Emblem|null=kind==='monogram'?{kind:'monogram',text,foreground,background,shape}:kind==='image'?{kind:'image',url}:null;
 return <section className="brand-editor"><div className="row between"><div className="row">{emblem?<BrandMark emblem={emblem} name={name}/>:club?<ClubEmblem club={{...club,brand:{...b,emblem:undefined}}}/>:<BrandMark name={name}/>}<div><b>{club?'구단 브랜드':'기업 브랜드'}</b><p>인지도 {b.awareness.toFixed(0)}% · 전파 효과 ×{recognitionMultiplier(target).toFixed(2)}</p></div></div></div><progress max={100} value={b.awareness} aria-label="브랜드 인지도"/>
 <p className="muted">변경한 이름·엠블럼이 알려지는 동안 상품·광고·후원 수입이 감소합니다. 매주 기본 5%p씩 회복하며 상업 시설과 홍보 활동이 전파를 돕습니다.</p>
 {b.awareness<100&&<Button variant="outline" disabled={busy||b.lastPromotion===s.week||(!s.sandbox&&s.cash<(club?250000:400000))} onClick={()=>act({type:'brandPromotion',id:club?.id})}>브랜드 전파 +12%p · {club?'$250K':'$400K'}</Button>}
 <details><summary>이름·엠블럼 변경</summary><div className="brand-form"><label>{club?'구단 이름':'기업 이름'}<input value={name} maxLength={club?60:40} onChange={e=>setName(e.target.value)}/></label><label>엠블럼 방식<select value={kind} onChange={e=>setKind(e.target.value)}><option value="original">기본 엠블럼</option><option value="monogram">문자·색상 직접 디자인</option><option value="image">이미지 주소 사용</option></select></label>
 {kind==='monogram'&&<><label>엠블럼 문자 · 최대 4자<input value={text} maxLength={4} onChange={e=>setText(e.target.value)}/></label><div className="brand-colors"><label>문자 색<input type="color" value={foreground} onChange={e=>setForeground(e.target.value)}/></label><label>바탕 색<input type="color" value={background} onChange={e=>setBackground(e.target.value)}/></label><label>형태<select value={shape} onChange={e=>setShape(e.target.value as typeof shape)}><option value="shield">방패</option><option value="circle">원형</option><option value="square">사각</option></select></label></div></>}
 {kind==='image'&&<label>공개된 HTTPS 이미지 주소<input type="url" placeholder="" value={url} onChange={e=>setUrl(e.target.value)}/></label>}
 <p className="muted">이름 변경은 인지도 −35%p, 엠블럼 변경은 −20%p입니다. 함께 변경하면 합산됩니다. 같은 설정을 다시 저장해도 인지도가 줄어들지 않습니다.</p><Button disabled={busy||!name.trim()||(kind==='monogram'&&!text.trim())||(kind==='image'&&!url.startsWith('https://'))} onClick={()=>act({type:'rebrand',id:club?.id,name,emblem})}>브랜드 변경 적용</Button></div></details></section>;
}
