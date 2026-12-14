'use client';
import {useLanguage as useLang43} from './language-provider';
import {useState,useEffect} from 'react';
import {Button} from './ui/button';
import {Input} from './ui/input';
import {Tabs,TabsList,TabsTrigger,TabsContent} from './ui/tabs';
import {Table,TableHeader,TableRow,TableHead,TableBody,TableCell} from './ui/table';
import {money,type State,type NativeClub,type Action} from '@/lib/empire-game';
import {SANDBOX_CLUBS,hasControl} from '@/lib/empire-sandbox';
import {FOOTBALL_RULES,GOVERNANCE_LABEL,footballCalendar,footballDate,footballDivision,footballGovernance,footballFictional,footballMoney,type FootballPolicy,type FootballMatch} from '@/lib/football-rules';
import {footballClubContext,footballStandings,footballScoreLabel,footballCapacity} from '@/lib/football-season';
import {capSummary,rosterSummary,teamPower} from '@/lib/football-roster';
import {footballValuation} from '@/lib/football-finance';

export function FootballClubPanel({s,club,busy,act}:{s:State;club:NativeClub;busy:boolean;act:(a:Action)=>void}){
 const context=footballClubContext(s,club);if(!context)return null;
 return <LeaguePanel key={club.id} s={s} club={club} busy={busy} act={act} context={context}/>;
}
function LeaguePanel({s,club,busy,act,context}:{s:State;club:NativeClub;busy:boolean;act:(a:Action)=>void;context:NonNullable<ReturnType<typeof footballClubContext>>}){
 const labels43:Record<string,string>={ko:'재계약 위임|기본|단장 · 유망주 우선|감독 · 전력 우선|등번호 · 사용 중인 번호는 교환',en:'Renewals|Default|GM · potential|Head coach · ability|Squad number · occupied numbers swap',ja:'契約更新|標準|GM · 潜在力|監督 · 実力|背番号 · 使用中は交換',zh:'续约|默认|总经理 · 潜力|主教练 · 实力|球衣号码 · 占用则交换',de:'Verlängerungen|Standard|GM · Potenzial|Trainer · Stärke|Nummer · belegte tauschen',fr:'Prolongations|Défaut|Direction · potentiel|Coach · niveau|Numéro · échange si attribué',es:'Renovaciones|Estándar|Dirección · potencial|Técnico · nivel|Dorsal · intercambio si ocupado'};
 const w=(labels43[useLang43().slice(0,2)]||labels43.en).split('|');
 const {league,season,team}=context,rules=FOOTBALL_RULES[league],cap=capSummary(team,league),roster=rosterSummary(team,league),calendar=footballCalendar(s.week),table=footballStandings(season),rank=table.findIndex(r=>r.id===club.id)+1,power=teamPower(team,league,club);
 const [policy,setPolicy]=useState<FootballPolicy>({...team.policy}),[selected,setSelected]=useState<string>('');
 useEffect(()=>setPolicy({...team.policy}),[team.policy]);
 const name=(id:string)=>s.clubs.find(c=>c.id===id)?.name||SANDBOX_CLUBS.find(c=>c.id===id)?.name||id;
 const fixtures=season.fixtures.filter(m=>m.home===club.id||m.away===club.id),last=fixtures.filter(m=>m.result).at(-1),detail=season.fixtures.find(m=>m.id===selected)||last;
 const pending=fixtures.filter(m=>!m.result).slice(0,4),locked=busy||!!club.expired||!hasControl(club,s.sandbox)||team.authority!=='empire';
 const localMoney=(n:number)=>footballMoney(n,league),patch=(key:keyof FootballPolicy,value:number|string)=>setPolicy(p=>({...p,[key]:value}));
 return <section className="football-office" aria-label={`${league} 리그 경영`}>
  <div className="football-office-heading"><div><span className="badge">{league} · {rules.label}</span><h3>{season.season} 시즌 · {rank}위</h3><p>{footballDate(s.week)} · 시즌 {calendar.week}/52주 · 우승 {team.titles}회</p></div><b>{table[rank-1]?.wins??0}승 {table[rank-1]?.draws??0}무 {table[rank-1]?.losses??0}패</b></div>
  <div className="football-metrics"><span>선수 캡 사용<b>{(cap.charge/cap.limit*100).toFixed(1)}%</b><small>{localMoney(cap.room)} 여유</small></span><span>{league==='ARF'?'회원':'시즌 회원'}<b>{team.members.toLocaleString()}명</b><small>유지 {(team.memberRetention*100).toFixed(1)}%</small></span><span>현재 가용 선수<b>{roster.eligible}명</b><small>부상 {roster.injured}명</small></span></div>
  {team.cashFloorWeeks>=4&&<p className="financial-warning">리그 관리 경고 · 운영자금 부족 {team.cashFloorWeeks}주. 지원 후 신규 경기부서 예산을 늘릴 수 있습니다.</p>}
  {team.authority==='linked-manager'&&<p className="financial-warning">연결된 매니저가 경기 결과를 관리합니다. 스포츠 엠파이어에서는 이 구단의 경기를 중복 생성하지 않습니다.</p>}
  <Tabs defaultValue="season"><TabsList className="football-tabs"><TabsTrigger value="season">시즌</TabsTrigger><TabsTrigger value="roster">선수단</TabsTrigger><TabsTrigger value="policy">운영 정책</TabsTrigger><TabsTrigger value="rules">리그 규정</TabsTrigger></TabsList>
   <TabsContent value="season">
    {season.champion&&<div className="enterprise-callout">{season.season} {league==='CGL'?'Grey Cup':'Grand Final'} 우승 · {name(season.champion)}</div>}
    <h3>다음 일정</h3>{pending.length?pending.map(m=><div className="football-fixture" key={m.id}><span>{m.round}<small>시즌 {m.week}주 · {m.neutral?'중립':m.home===club.id?'홈':'원정'}</small></span><b>{name(m.home===club.id?m.away:m.home)}</b></div>):<p className="muted">현재 확정된 남은 일정이 없습니다. 플레이오프는 진출 조건 충족 후 편성됩니다.</p>}
    <p className="fine-note">경기 수·휴식주와 진출 구조를 적용한 게임 일정입니다.</p>
    <h3>리그 순위</h3><div className="football-table"><Table><TableHeader><TableRow><TableHead>순위 · 구단</TableHead>{league==='CGL'&&<TableHead>지구</TableHead>}<TableHead>경기</TableHead><TableHead>승·무·패</TableHead><TableHead>승점</TableHead><TableHead>{league==='ARF'?'Percentage':'득점–실점'}</TableHead></TableRow></TableHeader><TableBody>{table.map((r,i)=><TableRow key={r.id} className={r.id===club.id?'football-selected':''}><TableCell>{i+1}. {name(r.id)}</TableCell>{league==='CGL'&&<TableCell>{footballDivision(r.id)}</TableCell>}<TableCell>{r.played}/{rules.games}</TableCell><TableCell>{r.wins}·{r.draws}·{r.losses}</TableCell><TableCell>{r.points}</TableCell><TableCell>{league==='ARF'?r.percentage.toFixed(2)+'%':`${r.for}–${r.against}`}</TableCell></TableRow>)}</TableBody></Table></div>
    {season.playoffSeeds&&<details open><summary>플레이오프</summary>{season.fixtures.filter(m=>m.phase==='playoff').map(m=><div className="football-fixture" key={m.id}><span>{m.round}<small>{name(m.home)} / {name(m.away)}</small></span><b>{footballScoreLabel(m,league)}</b></div>)}</details>}
    <h3>경기 기록</h3>{last?<><label className="funding-input">경기 선택<select value={detail?.id||''} onChange={e=>setSelected(e.target.value)}>{fixtures.filter(m=>m.result).toReversed().map(m=><option key={m.id} value={m.id}>{m.round} · {footballScoreLabel(m,league,club.id)}</option>)}</select></label>{detail&&<MatchDetail match={detail} league={league} name={name}/>}</>:<p className="muted">정규시즌이 시작되면 쿼터별 점수와 득점 기록이 저장됩니다.</p>}
    {!!season.history.length&&<details><summary>역대 시즌 우승 기록</summary>{season.history.toReversed().map(h=><p key={h.season}>{h.season} · {name(h.champion)}</p>)}</details>}
   </TabsContent>
   <TabsContent value="roster">
    <label>{w[0]} <select className="empire-native-select" disabled={locked} value={team.renewBy||'default'} onChange={e=>act({type:'squad43',id:club.id,assignment:e.target.value as 'gm'|'coach'|'default'})}>{['default','gm','coach'].map((v,i)=><option key={v} value={v}>{w[1+i]}</option>)}</select></label><p>{w[4]}</p>
    <p className="fine-note">게임 생성 선수단입니다. 감독과 단장이 출전·계약·영입을 처리합니다.</p>
    <div className="finance-breakdown"><span>주요 전력<b>공격 {power.attack.toFixed(0)} · 수비 {power.defense.toFixed(0)}{league==='ARF'?` · 미드필드 ${power.midfield.toFixed(0)} · 럭 ${power.ruck.toFixed(0)}`:` · 특수팀 ${power.special.toFixed(0)}`}</b></span><span>등록 선수<b>{league==='CGL'?`National ${roster.national} / American ${roster.american} / Global ${roster.global}`:`Primary ${roster.primary} / A ${roster.rookieA} / B ${roster.rookieB}`}</b></span><span>선수 현금 급여 / 캡 산입<b>{localMoney(cap.salary)} / {localMoney(cap.charge)}</b></span><span>추가 서비스 계약<b>{localMoney(cap.asa)} / {localMoney(rules.asaCap)}</b></span></div>
    <div className="football-table"><Table><TableHeader><TableRow><TableHead>선수 · 역할</TableHead><TableHead>등록 · 자격</TableHead><TableHead>능력/잠재</TableHead><TableHead>연봉 · 만료</TableHead><TableHead>상태</TableHead></TableRow></TableHeader><TableBody>{team.players.map(p=><TableRow key={p.id}><TableCell><input style={{width:65,marginInlineEnd:6}} type="number" min={0} max={99} aria-label={'# '+p.name} disabled={locked} key={p.id+':'+p.number} defaultValue={p.number??''} onBlur={e=>{const x=e.currentTarget;if(!x.value||!x.checkValidity()){x.value=String(p.number??'');return}if(x.valueAsNumber!==p.number)act({type:'squad43',id:club.id,assignment:{player:p.id,number:x.valueAsNumber}})}}/>{p.name}<small>{p.age}세 · {p.role} · {p.nationality}</small></TableCell><TableCell>{league==='CGL'?p.eligibility:p.list}<small>{p.route}{p.nationalizedAmerican?' · Nationalized 자격':''}</small></TableCell><TableCell>{p.rating.toFixed(0)}/{p.potential.toFixed(0)}</TableCell><TableCell>{localMoney(p.salary)}<small>{p.contractEnd} 시즌 말</small></TableCell><TableCell>{p.injuryWeeks?`부상 ${p.injuryWeeks}주`:`피로 ${p.fatigue.toFixed(0)}`}</TableCell></TableRow>)}</TableBody></Table></div>
    <details><summary>드래프트 자산 · 보유 지명권</summary>{season.picks.filter(p=>p.owner===club.id).map(p=><p key={p.id}>{p.season} {p.kind} {p.round}R · {p.used?'지명 완료':'미사용'}{p.originalClub!==club.id?' · '+name(p.originalClub)+'에서 획득':''}</p>)}</details>
    <details><summary>단장 보고 · 계약·선수 이동</summary>{team.transactions.length?team.transactions.map((t,i)=><p key={i}>W{t.week} · {t.text}</p>):<p>계약 만료·신인 수급은 비시즌 결산 때 보고합니다.</p>}</details>
   </TabsContent>
   <TabsContent value="policy">
    <p className="fine-note">선수 예산은 기존 계약과 리그 캡 안에서 설정합니다. 모기업 지원·후원으로 캡을 늘릴 수 없습니다. 예산과 시설 투자는 선수 육성·단장 영입에 점진적으로 반영됩니다.</p>
    <div className="football-policy-grid">
     <label>선수 연간 예산 · {rules.currency}<Input type="number" min={Math.ceil(rules.playerCap*.95)} max={rules.playerCap} value={policy.playerBudget} onChange={e=>patch('playerBudget',Number(e.target.value))}/></label>
     <label>경기부서 연간 예산 · {rules.currency}<Input type="number" min={league==='CGL'?1200000:rules.softCap*.5} max={league==='CGL'?5000000:rules.softCap*1.2} value={policy.departmentBudget} onChange={e=>patch('departmentBudget',Number(e.target.value))}/></label>
     <label>추가 서비스 연간 예산 · {rules.currency}<Input type="number" min={0} max={rules.asaCap} value={policy.asaBudget} onChange={e=>patch('asaBudget',Number(e.target.value))}/></label>
     <label>회원·시즌권 가격 · {rules.currency}<Input type="number" min={100} max={1000} value={policy.membershipPrice} onChange={e=>patch('membershipPrice',Number(e.target.value))}/></label>
     <label>단장 영입 방향<select className="empire-native-select" value={policy.recruitment} onChange={e=>patch('recruitment',e.target.value)}><option value="balanced">균형 유지</option><option value="youth">유망주·육성</option><option value="contend">즉시 전력·우승 도전</option></select></label>
    </div><Button disabled={locked} onClick={()=>act({type:'footballPolicy',id:club.id,policy})}>운영 정책 저장</Button>
    <div className="finance-breakdown"><span>감독 / 단장 역량<b>{team.policy.headCoach.toFixed(0)} / {team.policy.generalManager.toFixed(0)}</b></span><span>경기부서 비용 / 초과 부담금<b>{localMoney(cap.department)} / {localMoney(cap.levy)}</b></span><span>회원 신규 / 이탈<b>{team.memberNew.toLocaleString()} / {team.memberLost.toLocaleString()}명</b></span><span>입장권 포함 회원<b>{team.seasonTicketHolders.toLocaleString()}명</b></span><span>구단 경제적 평가액 · 게임 기준<b>{money(footballValuation(club))}</b></span><span>체결 계약 비용 / 취득 지분<b>{money(club.acquisition?.cost??club.price)} / {club.acquisition?.share??100}%</b></span><span>경기장 사용<b>임차 · 게임 수용 {footballCapacity(club).toLocaleString()}명</b></span></div>
    <p className="fine-note">캡은 현지 통화, 그룹 정산은 USD입니다. 고정 게임 환산율 1 {rules.currency} = ${rules.fxUSD}를 사용합니다. 실시간 환율이 아닙니다. 회원비는 시즌당 한 번 받으며 입장권 포함 회원은 정규 홈경기 티켓 매출에서 제외합니다. 경기장 자체는 보유 자산에 포함하지 않습니다.</p>
   </TabsContent>
   <TabsContent value="rules">
    <div className="finance-breakdown"><span>규정 기준<b>{rules.version} · 2026 규칙 고정</b></span><span>경기<b>{rules.fieldPlayers}명 · {rules.clock}</b></span><span>필드<b>{rules.field}</b></span><span>득점<b>{rules.scoring}</b></span><span>정규시즌<b>{rules.teams}구단 · {rules.games}경기 / {rules.rounds}주</b></span><span>소유 구조<b>{GOVERNANCE_LABEL[footballGovernance(club)]}</b></span></div>
    <p>{league==='CGL'?'지구별 3팀 진출. 반대 지구 4위가 3위보다 승점이 높으면 크로스오버합니다. 지구 1위는 준결승을 면제받습니다. 정규 연장 2회 뒤에는 2점 컨버트로 승자를 정합니다.':'승리 4점·무승부 2점, 동률은 득점/실점 percentage를 우선합니다. 7–10위·8–9위 와일드카드 승자는 정규순위로 재배정합니다. 상위 4팀은 퀄리파잉 파이널 패배 후에도 세미 파이널에 진출합니다.'}</p>
    <p>{rules.rosterNote}</p><p>{rules.capNote}</p>
    {footballFictional(club)&&<p className="financial-warning">{club.footballOwnership==='legacy-fictional'?'기존 저장의 가상 소유 계약을 유지합니다.':'개발자 샌드박스의 가상 소유 계약입니다.'} 회원·리그 기반 구단의 지분은 게임상 운영 계약으로 표현합니다.</p>}
    <p className="fine-note">세부 전술·실시간 조작은 포함하지 않습니다. 선수 계약·드래프트·FA·트레이드는 단장 AI로 간소화합니다. ARF 우선권 매칭은 보유 지명권 행사로 추상화하며 입찰 점수·FA 보상 공식은 단순화했습니다. ARF 경기부서 초과 부담금은 초과액 75%의 게임 요율입니다. 미래 시즌도 이 규칙을 사용하며 CGL 2027 변경을 자동 적용하지 않습니다.</p>
    <p className="fine-note">통화 환산, 구단 평가액, 회원·관중, 리그 배분금과 재무비용은 게임 설정입니다.</p>
    
   </TabsContent>
  </Tabs>
 </section>;
}
function MatchDetail({match,league,name}:{match:FootballMatch;league:'CGL'|'ARF';name:(id:string)=>string}){
 const r=match.result;if(!r)return null;const kinds=league==='CGL'?['TD','FG','S','R','C1','C2']:['G','B','MISS'];
 return <div className="football-match-detail"><b>{name(match.home)} / {name(match.away)}</b><strong>{footballScoreLabel(match,league)}</strong><div className="football-table"><Table><TableHeader><TableRow><TableHead>팀</TableHead>{Array.from({length:Math.max(r.home.quarters.length,r.away.quarters.length)},(_,q)=><TableHead key={q}>{q<4?`Q${q+1}`:`OT${q-3}`}</TableHead>)}</TableRow></TableHeader><TableBody>{([['home',match.home],['away',match.away]] as const).map(([side,id])=><TableRow key={id}><TableCell>{name(id)}</TableCell>{Array.from({length:Math.max(r.home.quarters.length,r.away.quarters.length)},(_,q)=><TableCell key={q}>{r[side].quarters[q]??0}</TableCell>)}</TableRow>)}</TableBody></Table></div><p>{kinds.map(k=>`${k} ${r.events.filter(e=>e[1]===0&&e[2]===k).length}:${r.events.filter(e=>e[1]===1&&e[2]===k).length}`).join(' · ')}</p><small>관중 {r.attendance.toLocaleString()}명 · 신규 부상 {r.injuries.length}명 · 저장된 경기 결과</small></div>;
}
