'use client';
import {galaxyOf} from '@/lib/galaxy-data';
import type {State} from '@/lib/engine';
import {DAY_MS} from '@/lib/cosmos';
import {rebellionClock,rebellionIsEarly,rapidSuppressionStatus,SPREAD_MS} from '@/lib/surface-rebellion';
import {surfaceControl} from '@/lib/surface';
import {Localise} from './localisation';
import {Btn,type PlayProps} from './game-ui';
export function SectorRebellionPanel({s,run,busy,planet:p}:PlayProps&{planet:number}){
 const board=s.surface?.boards[p];if(!board||board.controller!==s.activeRealm||s.worlds[p].owner!==0)return null;
 const r=board.rebellion,clock=rebellionClock(s),status=rapidSuppressionStatus(s,board),active=clock?.activeMs??0;
 return <Localise><div className="notice" role={r?'alert':'status'}><b>행성 섹터 반란 · 접속 중 진행</b><p>국가 전체 20활동일마다 10% · 동시 1건. 오프라인·시간 정지 중에는 발생과 확산이 멈춥니다.</p><p className="micro">1활동일은 접속 중 진행한 10초입니다. 진압 후 국가 40활동일·해당 행성 120활동일 동안 재발을 막습니다.</p>
 {!r&&<p>행성 보호 {Math.ceil(Math.max(0,(board.unrest?.protectedUntil??0)-active)/DAY_MS)}활동일 · 국가 보호 {Math.ceil(Math.max(0,(clock?.protectedUntil??0)-active)/DAY_MS)}활동일</p>}
 {r&&<><b>{r.restored?'완전 지배 상실 · 정규 재점령 필요':rebellionIsEarly(board)?'초기 반란 · 원격 신속진압 가능':'반란 확산 중'}</b><p>상실 섹터 {12-surfaceControl(s,p).held}개 · 다음 확산 {r.restored?'—':Math.ceil(Math.max(0,(r.nextSpreadMs??SPREAD_MS)-(r.elapsedMs??0))/DAY_MS)}활동일</p><p>점령 면적에 따라 세금·자원이 줄어듭니다. 섹터 투자와 시설은 보존되며 재점령하면 효과가 복구됩니다.</p>
 {rebellionIsEarly(board)&&<><p>현지 궤도 병력으로 원격 진압합니다. 첫 성공률 99%, 실패 후 다음 유효 진압은 확정 성공합니다.</p><p className="micro">2활동일마다 한 번 명령할 수 있습니다. 공군은 다음 턴 재사용 불가·지상 화력 −10%입니다. 항공만 있으면 재시도까지 쉬는 턴이 필요합니다.</p><p>다음 명령 {Math.ceil(status.waitMs/1000)}초 · 공군 재정비 {Math.ceil(status.airWaitMs/1000)}초 · 성공률 {Math.round(status.chance*100)}%</p><div className="action-row"><Btn disabled={busy||!status.ready||status.waitMs>0||!status.drop} onClick={()=>run({type:'sectorSuppress',target:p,operation:r.id,round:r.round,mode:'drop'})}>원격 궤도 강하 · 주둔군 20명</Btn><Btn kind="secondary" disabled={busy||!status.ready||status.waitMs>0||status.airWaitMs>0||!status.air} onClick={()=>run({type:'sectorSuppress',target:p,operation:r.id,round:r.round,mode:'air'})}>원격 공중 강습</Btn></div>{!status.ready&&<p>가용한 궤도 방어망이 필요합니다. 봉쇄·침공·다른 상륙 작전을 먼저 해소하세요.</p>}</>}
 <p className="micro">60활동일마다 한 섹터씩 확산합니다. 초기 구도로 돌아가도 형식적 소유권과 투자 기록은 유지됩니다.</p></>}
 </div></Localise>;
}
export function SectorRebellionAlerts({s,open}:{s:State;open:(p:number)=>void}){const {planets}=galaxyOf(s);
 const boards=Object.values(s.surface?.boards??{}).filter(b=>b.controller===s.activeRealm&&s.worlds[b.planet]?.owner===0&&b.rebellion);
 if(!boards.length)return null;
 return <Localise><div className="ground-operation-banner" role="alert"><span><b>행성 섹터 반란 · 접속 중 진행</b> · {boards.length}개 행성</span><div className="action-row">{boards.map(b=><Btn key={b.planet} kind="secondary" onClick={()=>open(b.planet)}>{planets[b.planet].name} · {12-surfaceControl(s,b.planet).held}/12</Btn>)}</div></div></Localise>;
}
