'use client';
// DV-02: growth by ability group, weekly training hours and the season record (training / match play / ageing).
import type {Game} from '@/lib/game';
import {growthView,GROUP_LABEL,WEEK_HOURS} from '@/lib/player-growth';
import {Progress} from './ui/progress';
import {Table,TableHeader,TableHead,TableBody,TableRow,TableCell} from './ui/table';
import './growth-panel.css';
const sign=(n:number)=>(n>0?'+':'')+n.toFixed(1);
export function GrowthPanel({g}:{g:Game}){
 const squad=g.players.filter(p=>p.teamId===g.teamId).sort((a,b)=>a.age-b.age||b.potential-a.potential);
 return <section className="panel growth-panel" aria-label="능력별 성장">
  <div className="panel-head"><h2>능력별 성장 · 훈련 시간</h2><span className="muted">주당 {WEEK_HOURS}시간</span></div>
  <p className="readiness-note">기술 훈련은 고른 분야만 키웁니다. 주 포지션에 중요한 분야면 종합 능력도 오르고, 아니면 그 분야만 오릅니다. 한 주 훈련 시간을 다 쓰면 그날 훈련은 휴식으로 바뀝니다.</p>
  <p className="readiness-note">시즌 기록은 훈련·실전(23세 이하 주전 출전)·노화(성숙)를 따로 셉니다. 훈련으로 오를 수 있는 양은 나이에 따라 시즌마다 정해져 있고, 모든 구단에 같은 규칙이 적용됩니다.</p>
  <div className="growth-table"><Table><TableHeader><TableRow><TableHead>선수</TableHead><TableHead>이번 주 훈련</TableHead><TableHead>이번 시즌 훈련</TableHead><TableHead>지난 시즌</TableHead><TableHead>능력군 변화</TableHead></TableRow></TableHeader><TableBody>
   {squad.map(p=>{const v=growthView(p,g.day);return <TableRow key={p.id}>
    <TableCell><b>{p.name}</b><small className="growth-sub">{p.pos} · {p.age}세 · {p.rating}/{p.potential}</small></TableCell>
    <TableCell><span className="growth-hours">{v.hours.toFixed(1)} / {WEEK_HOURS}시간</span><Progress value={v.hours/WEEK_HOURS*100}/></TableCell>
    <TableCell>{sign(v.season.t)} / 최대 {v.cap}<small className="growth-sub">분야: {GROUP_LABEL[v.focus]}</small></TableCell>
    <TableCell>{v.last?<span>훈련 {sign(v.last.t)} · 실전 {sign(v.last.m)} · 노화 {sign(v.last.a)}</span>:<span className="muted">기록 없음</span>}</TableCell>
    <TableCell><ul className="growth-groups">{v.groups.map(x=><li key={x.group}><span>{GROUP_LABEL[x.group]}</span><b data-sign={x.change>0?'up':x.change<0?'down':undefined}>{sign(x.change)}</b></li>)}</ul></TableCell>
   </TableRow>;})}
  </TableBody></Table></div>
 </section>;
}
