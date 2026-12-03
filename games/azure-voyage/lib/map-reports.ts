import {z} from 'zod';
import {FOG_COLS,FOG_ROWS} from './fog.ts';
import {ports} from './world.ts';
import type {Game} from './game.ts';

export const MAP_REPORT_GOLD=100,MAP_REPORT_FAME=2,MAP_REPORT_HISTORY_LIMIT=50;
const total=FOG_COLS*FOG_ROWS;
const cell=z.number().int().min(0).max(total-1);
export const mapReportFields={
 mapReportedCells:z.array(cell).max(total).transform(ids=>[...new Set(ids)].sort((a,b)=>a-b)).default([]),
 mapReportCount:z.number().int().min(0).max(total).default(0),
 mapReportHistory:z.array(z.object({
  at:z.number().int().nonnegative(),port:z.number().int().min(0).max(ports.length-1),
  cells:z.number().int().min(1).max(total),totalCells:z.number().int().min(1).max(total),
  gold:z.number().int().min(0).max(total*MAP_REPORT_GOLD),fame:z.number().int().min(0).max(total*MAP_REPORT_FAME)
 })).max(MAP_REPORT_HISTORY_LIMIT).default([])
};
export function mapReportQuote(s:Pick<Game,'exploredCells'|'mapReportedCells'>){
 const explored=[...new Set(s.exploredCells)],reported=new Set(s.mapReportedCells);
 const cells=explored.filter(id=>!reported.has(id));
 return {cells,explored:explored.length,reported:reported.size,total,gold:cells.length*MAP_REPORT_GOLD,fame:cells.length*MAP_REPORT_FAME};
}
export function reportMap(s:Game,now:number){
 if(s.admiral===null)throw Error('먼저 제독을 선택하세요.');
 const q=mapReportQuote(s);
 if(!q.cells.length)throw Error('새롭게 보고할 항해도 구역이 없습니다.');
 if(s.gold+q.gold>9e12||s.fame+q.fame>9e12)throw Error('두캇 또는 명성 보유 한도를 초과해 항해도 보상을 받을 수 없습니다.');
 s.gold+=q.gold;s.fame+=q.fame;
 s.mapReportedCells=[...new Set([...s.mapReportedCells,...q.cells])].sort((a,b)=>a-b);
 s.mapReportCount++;
 s.mapReportHistory=[{at:now,port:s.port,cells:q.cells.length,totalCells:s.mapReportedCells.length,gold:q.gold,fame:q.fame},...s.mapReportHistory].slice(0,MAP_REPORT_HISTORY_LIMIT);
 return `항해도 ${q.cells.length.toLocaleString('ko-KR')}구역 보고 · ${q.gold.toLocaleString('ko-KR')} D · 모험 명성 +${q.fame.toLocaleString('ko-KR')}.`;
}
