'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {Compass} from 'lucide-react';
import {Progress} from '@/components/ui/progress';
import {mapReportQuote,MAP_REPORT_GOLD,MAP_REPORT_FAME,MAP_REPORT_HISTORY_LIMIT} from '@/lib/map-reports';
import {ports} from '@/lib/world';
import {dualName} from '@/lib/place-names';
import type {Game,Action} from '@/lib/game';
const fmt=(n:number)=>n.toLocaleString('ko-KR');
const date=new Intl.DateTimeFormat('ko-KR',{timeZone:'Asia/Seoul',year:'numeric',month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',hour12:false});

export function MapReportPanel({s,disabled,act}:{s:Game;disabled:boolean;act:(a:Action)=>Promise<boolean|undefined>}){
 const {t:uiText,m:uiMessage,number:fmt,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();const date=new Intl.DateTimeFormat(uiLocale,{timeZone:'Asia/Seoul',year:'numeric',month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',hour12:false});
 const q=mapReportQuote(s);
 return <section className="map-report-panel" aria-label={uiText("항해도 탐사 보고")}>
  <h3><Compass size={20}/>{uiText("항해도 탐사 보고")}</h3>
  <p>{uiMessage("지금까지 직접 밝힌 지도 구역을 세계 수집가 연맹에 보고합니다. 새 구역 1칸당 {0} D · 모험 명성 +{1}. 모든 수집가 저택이 보고 기록을 공유합니다.",[fmt(MAP_REPORT_GOLD),MAP_REPORT_FAME])}</p>
  <dl className="map-report-totals"><div><dt>{uiText("밝힌 구역")}</dt><dd>{uiText(fmt(q.explored))} / {uiText(fmt(q.total))}</dd></div><div><dt>{uiText("보고 완료")}</dt><dd>{uiText(fmt(q.reported))}</dd></div><div><dt>{uiText("새 보고 구역")}</dt><dd>{uiText(fmt(q.cells.length))}</dd></div></dl>
  <Progress value={q.explored/q.total*100} aria-label={uiText("세계 항해도 탐험률")}/><p>{uiMessage("세계 지도 {0}% 탐험",[(q.explored/q.total*100).toFixed(2)])}</p>
  <button className="gold" disabled={disabled||s.admiral===null||!q.cells.length} onClick={()=>act({type:'reportMap'})}>{uiMessage("항해도 보고 · {0} D · 명성 +{1}",[fmt(q.gold),fmt(q.fame)])}</button>
  {uiText(!q.cells.length&&<p className="muted">{uiText("밝힌 구역을 모두 보고했습니다. 새로운 해역을 탐험하면 다시 보고할 수 있습니다.")}</p>)}
  <details className="map-report-history"><summary>{uiMessage("항해도 보고 기록 · 총 {0}회",[fmt(s.mapReportCount)])}</summary><p>{uiMessage("누적 {0} D · 모험 명성 +{1} · 최근 {2}회 기록 · 한국 시간",[fmt(q.reported*MAP_REPORT_GOLD),fmt(q.reported*MAP_REPORT_FAME),MAP_REPORT_HISTORY_LIMIT])}</p>
   {uiText(s.mapReportHistory.length?<ol>{s.mapReportHistory.map((r,i)=><li key={`${r.at}-${r.totalCells}`}><div><strong>{uiMessage("{0}차 보고 · {1}",[s.mapReportCount-i,dualName(ports[r.port])])}</strong><time dateTime={new Date(r.at).toISOString()}>{uiText(date.format(r.at))}</time></div><span>{uiMessage("새 구역 {0}칸 · 누적 {1}칸",[fmt(r.cells),fmt(r.totalCells)])}<br/>{uiMessage("{0} D · 명성 +{1}",[fmt(r.gold),fmt(r.fame)])}</span></li>)}</ol>:<p>{uiText("아직 보고한 항해도가 없습니다.")}</p>)}
  </details>
 </section>;
}
