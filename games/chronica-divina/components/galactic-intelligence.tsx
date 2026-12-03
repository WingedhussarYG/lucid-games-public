'use client';
import {Localise} from './localisation';


import {useMemo,useState} from 'react';
import {ArrowDownWideNarrow,ArrowUpWideNarrow,ArrowUpRight,ChartNoAxesCombined,Globe2,Network,ScanLine,Swords} from 'lucide-react';
import {buildings,governments,researchBranches,species} from '@/lib/cosmos';
import type {State} from '@/lib/engine';
import {developmentFields,nationIntelligence,nationRelation,relationLabels,sortNations,type DevelopmentField,type NationIntel,type NationRelation} from '@/lib/intelligence';
import {Tabs,TabsContent,TabsList,TabsTrigger} from './ui/tabs';
import {Table,TableBody,TableCaption,TableCell,TableHead,TableHeader,TableRow} from './ui/table';
import {Btn,Choice,Metric,Panel,num} from './game-ui';

function RelationBadge({relation}:{relation:NationRelation}){
  return <Localise><span className={`intel-relation relation-${relation.status}`} title={relation.permanent?'상시 적대 · 평화 접촉 불가':relation.score===null?relationLabels[relation.status]:`호감도 ${relation.score>0?'+':''}${relation.score}`}>
    <i aria-hidden="true"/>{relationLabels[relation.status]}
  </span></Localise>;
}

function NationButton({nation,selected,onSelect}:{nation:NationIntel;selected:boolean;onSelect:()=>void}){
  return <Localise><button className="intel-nation" onClick={onSelect} aria-pressed={selected} title={`${nation.name} 국가 정보`}>
    <i style={{background:nation.color}} aria-hidden="true"/><span><b>{nation.name}</b><small>{species[nation.race].name}{nation.active?' · 조종 중':''}{!nation.alive?' · 소멸':''}</small></span>
  </button></Localise>;
}

export function GalacticIntelligence({s,selectDestination}:{s:State;selectDestination:(planet:number)=>void}){
  const [field,setField]=useState<DevelopmentField>('development');
  const [direction,setDirection]=useState<'asc'|'desc'>('desc');
  const [includeExtinct,setIncludeExtinct]=useState(false);
  const [selectedId,setSelectedId]=useState(s.activeRealm);
  const nations=useMemo(()=>nationIntelligence(s),[s]),active=nations[0];
  const visible=nations.filter(n=>includeExtinct||n.alive||n.active);
  const selected=visible.find(n=>n.id===selectedId)??visible[0];
  const metric=developmentFields.find(m=>m.key===field)!;
  const ordered=sortNations(visible,field,direction),maximum=Math.max(1,...visible.map(n=>n.metrics[field]));
  const living=nations.filter(n=>n.alive);
  const partners=(nation:NationIntel,statuses:NationRelation['status'][])=>nations.filter(n=>n.id!==nation.id&&n.alive&&statuses.includes(nationRelation(s,nation,n).status));
  const relations=[
    {label:'전쟁 중',statuses:['war']},
    {label:'적대 관계',statuses:['hostile']},
    {label:'동맹국',statuses:['alliance']},
    {label:'교역 상대',statuses:['trade']},
  ] as const;
  const value=(nation:NationIntel)=>nation.metrics[field].toLocaleString('ko-KR',{minimumFractionDigits:metric.digits,maximumFractionDigits:metric.digits});

  return <Localise><Panel className="galactic-intelligence" title={<><ScanLine size={18}/> 은하 정세</>} extra={<span className="micro">{s.day}일 기준</span>}>
    <div className="intel-summary">
      <Metric label="존속 국가" value={`${living.length}개국`}/>
      <Metric label="우리와 전쟁 중" value={`${partners(active,['war']).length}개국`}/>
      <Metric label="우리의 동맹" value={`${partners(active,['alliance']).length}개국`}/>
      <Metric label="독립 행성" value={`${s.worlds.filter(w=>w.owner<0).length}곳`}/>
    </div>
    <Tabs defaultValue="development" className="intel-tabs">
      <div className="intel-tabs-header">
        <TabsList aria-label="은하 정세 보기">
          <TabsTrigger value="development"><ChartNoAxesCombined size={16}/>국가별 발전도</TabsTrigger>
          <TabsTrigger value="relations"><Network size={16}/>국가 간 관계</TabsTrigger>
          <TabsTrigger value="research"><Globe2 size={16}/>연구 분야</TabsTrigger>
        </TabsList>
        <label className="intel-extinct"><input type="checkbox" checked={includeExtinct} onChange={e=>setIncludeExtinct(e.target.checked)}/>소멸 국가 포함</label>
      </div>
      <TabsContent value="development">
        <div className="intel-toolbar">
          <div><span className="field-label">비교 분야</span><Choice label="비교 분야" value={field} onChange={v=>setField(v as DevelopmentField)} options={developmentFields.map(m=>({value:m.key,label:m.name}))}/></div>
          <Btn kind="secondary" onClick={()=>setDirection(direction==='desc'?'asc':'desc')}>{direction==='desc'?<ArrowDownWideNarrow size={16}/>:<ArrowUpWideNarrow size={16}/>} {direction==='desc'?'높은 순':'낮은 순'}</Btn>
          <p className="micro">{metric.description}. 아래 국가를 선택하면 다른 분야도 함께 확인할 수 있습니다.</p>
        </div>
        <Table className="intel-development-table">
          <TableCaption>{metric.name} 비교 · 막대는 표시된 국가 중 최댓값을 기준으로 합니다. 시설 단계는 생산량이나 함대 전투력과 다릅니다.</TableCaption>
          <TableHeader><TableRow><TableHead scope="col">국가</TableHead><TableHead scope="col">우리와의 관계</TableHead><TableHead scope="col">지배 행성</TableHead><TableHead scope="col">{metric.name}</TableHead></TableRow></TableHeader>
          <TableBody>{ordered.map(n=><TableRow key={n.id} data-state={selected.id===n.id?'selected':undefined}>
            <TableCell><NationButton nation={n} selected={selected.id===n.id} onSelect={()=>setSelectedId(n.id)}/></TableCell>
            <TableCell><RelationBadge relation={nationRelation(s,active,n)}/></TableCell>
            <TableCell>{num(n.metrics.colonies)}</TableCell>
            <TableCell><div className="intel-comparison"><span className="intel-track" aria-hidden="true"><i style={{width:`${n.metrics[field]/maximum*100}%`,background:n.color}}/></span><strong>{value(n)} <small>{metric.unit}</small></strong></div></TableCell>
          </TableRow>)}</TableBody>
        </Table>
      </TabsContent>
      <TabsContent value="relations">
        <p className="intel-note micro">전쟁은 실제 교전 관계, 적대는 협정 없이 호감도가 음수인 관계입니다. 미접촉 국가끼리는 중립이며 카빌라는 모든 국가와 상시 적대합니다.</p>
        <div className="intel-legend">{(['war','hostile','alliance','trade','friendly','neutral'] as const).map(status=><RelationBadge key={status} relation={{status,score:null,permanent:false}}/>)}</div>
        <Table className="intel-relations-table">
          <TableCaption>행과 열이 만나는 칸에서 두 국가의 관계를 확인하세요. 국가 이름을 누르면 상세 정보가 바뀝니다.</TableCaption>
          <TableHeader><TableRow><TableHead scope="col">국가</TableHead>{visible.map(n=><TableHead key={n.id} scope="col"><button className="intel-column-country" title={n.name} aria-label={`${n.name} 국가 정보`} aria-pressed={selected.id===n.id} onClick={()=>setSelectedId(n.id)}>{n.name}{n.active&&<small>조종 중</small>}</button></TableHead>)}</TableRow></TableHeader>
          <TableBody>{visible.map(a=><TableRow key={a.id}><TableHead scope="row"><NationButton nation={a} selected={selected.id===a.id} onSelect={()=>setSelectedId(a.id)}/></TableHead>{visible.map(b=>{const r=nationRelation(s,a,b);return <TableCell key={b.id} aria-label={`${a.name} · ${b.name}: ${relationLabels[r.status]}${r.score===null?'':`, 호감도 ${r.score}`}`}><RelationBadge relation={r}/></TableCell>;})}</TableRow>)}</TableBody>
        </Table>
      </TabsContent>
      <TabsContent value="research">
        <p className="intel-note micro">각 연구 분야는 0~4단계입니다. 확인된 연구 기록만 표시하며, 기록이 없는 국가는 미확인으로 표시합니다.</p>
        <Table className="intel-research-table">
          <TableCaption>연구단지의 시설 규모는 국가별 발전도 → 과학 기반에서 비교할 수 있습니다.</TableCaption>
          <TableHeader><TableRow><TableHead scope="col">국가</TableHead>{researchBranches.map(branch=><TableHead key={branch.key} scope="col">{branch.name}</TableHead>)}</TableRow></TableHeader>
          <TableBody>{visible.map(n=><TableRow key={n.id} data-state={selected.id===n.id?'selected':undefined}><TableCell><NationButton nation={n} selected={selected.id===n.id} onSelect={()=>setSelectedId(n.id)}/></TableCell>{researchBranches.map(branch=><TableCell key={branch.key}>{n.tech?<span className="intel-tech-level" aria-label={`${n.name} ${branch.name} ${n.tech[branch.key]}단계`}><strong>{n.tech[branch.key]}<small> / 4</small></strong><span aria-hidden="true">{Array.from({length:4},(_,i)=><i key={i} className={i<n.tech![branch.key]?'complete':''}/>)}</span></span>:<span className="muted">미확인</span>}</TableCell>)}</TableRow>)}</TableBody>
        </Table>
      </TabsContent>
    </Tabs>
    <div className="intel-country-detail" aria-label={`${selected.name} 상세 정보`}>
      <div className="intel-country-heading"><div><span className="section-kicker">국가 정보</span><h3><i style={{background:selected.color}} aria-hidden="true"/>{selected.name}</h3><p>{species[selected.race].name} · {governments[selected.government].name}{selected.controlLost?' · 군체 중추 통제 상실':''}</p></div><RelationBadge relation={nationRelation(s,active,selected)}/>{selected.home>=0&&<Btn kind="secondary" onClick={()=>selectDestination(selected.home)}>지배 행성 확인 <ArrowUpRight size={15}/></Btn>}</div>
      <div className="intel-country-metrics">{developmentFields.map(m=><Metric key={m.key} label={m.name} value={`${selected.metrics[m.key].toLocaleString('ko-KR',{maximumFractionDigits:m.digits})}${m.unit}`} note={m.description}/>)}</div>
      <div className="intel-partners"><h4><Swords size={16}/> 외교 관계</h4>{relations.map(group=>{const countries=partners(selected,[...group.statuses]);return <div key={group.label}><b>{group.label}</b><span>{countries.length?countries.map(n=><button key={n.id} className="text-button" onClick={()=>setSelectedId(n.id)}>{n.name}</button>):'없음'}</span></div>;})}</div>
      <details className="intel-facilities"><summary>시설별 발전 단계 보기</summary><dl>{buildings.map(b=><div key={b.key}><dt>{b.name}</dt><dd>{selected.facilities[b.key]}단계 합계</dd></div>)}</dl></details>
    </div>
  </Panel></Localise>;
}
