import {selectionHealthy} from './injury-status';
import {recordCash} from './accounting';
import {nationalRoster,validateNationalRoster,eventPool} from './national-eligibility';
import {commitFootballHealth} from './football-health';
import {canonicalNation} from './nation-catalog';
import {prepareNationalMatchSquad,prepareOwnerRegistration} from './match-squads';
import {coachProfile,coachFit} from './coaching-profiles';
import {FORMATIONS} from './formations';
import {migratePeople,officeDay,officeAction} from './office-adapter';
import {staffCatalog} from './club-office';
import {ARMY,recruitmentIssue,enlistPlayer} from './recruitment-policy';
import {financialEntry} from './financial-fairplay';
import {foundClub} from './club-founding';
import {rivalBids} from './ai-market';
import {MORE_NATIONS} from './nation-catalog';
import {syncNationalCalendar} from './cups';
import {finishWorldMinute,aggregateBefore,decideFixture} from './world';
import {prepareCareerMatch} from './career-calendar';
import {buildMatchReview} from './match-review';
import {afterMatch} from './tactical-readiness';
import {useFacilityFund} from './parent-support';
import {appearanceCondition,matchMinutes,selectionScore} from './player-development';
import {tacticRoles} from './formations';
import {selectionSlots,autoRegistration,eligibleXI} from './registration';
import {recordResult,syncManagers} from './records';
import {settleWorld} from './world';
import {defaultDeal,negotiateTransfer} from './transfers';
import { autoXI, advanceDays, beginMatch, createGame, finishRound, hash, inWindow, money, mySquad, notify, reputation, role, roundDate, substitute, teamName, tickMatch, transfer, uuid, type Database, type Game, type Player, type Team } from './game';
import type { Career, CareerSetup, ClubState, FacilityKind, JobKind, NationalState, OwnerState, OwnerStyle, Staff, StaffRole } from './career-types';

export const OWNER_STYLES: { id: OwnerStyle; name: string; description: string; benefit: string }[] = [
 { id: 'property', name: '부동산 재벌', description: '구장과 주변 개발을 중심으로 장기 가치를 키웁니다.', benefit: '경기장 건설·확충 비용 25% 절감' },
 { id: 'corporate', name: '대기업 재벌', description: '그룹의 사업망으로 구단의 상업 수익을 확대합니다.', benefit: '라운드별 상업 수익 40% 증가' },
 { id: 'royal', name: '중동 산유국 왕족', description: '대규모 자본을 투입하고 빠른 성과를 요구합니다.', benefit: '초기 투자 가능 자금 50% 증가 · 패배 시 지지도 하락 증가' },
 { id: 'empire', name: '스포츠 제국', description: '여러 구단을 운영하는 조직의 발굴·육성망을 활용합니다.', benefit: '스카우팅 시설 비용 30% 절감 · 유망주 탐색 능력 증가' },
 { id: 'consortium', name: '투자 컨소시엄', description: '여러 기업과 투자자가 공동으로 구단을 운영합니다.', benefit: '초기 투자 가능 자금 20% 증가 · 투자 1회에 잔여 자금의 25%까지' },
 { id: 'socios', name: '소시오 · 서포터 조합', description: '회원이 공동 소유하고 선출된 회장이 구단을 운영합니다.', benefit: '초기 회원 지지도 85 · 이적 지원은 잔고의 60%까지' },
];
export const WEALTH_LEVELS = [
 { level: 1, name: '지역 자산가', reserve: 25_000_000 },
 { level: 2, name: '중견 재력가', reserve: 150_000_000 },
 { level: 3, name: '대형 재벌', reserve: 750_000_000 },
 { level: 4, name: '세계적 거부', reserve: 3_000_000_000 },
 { level: 5, name: '초대형 자본', reserve: 15_000_000_000 },
];
export const FACILITIES: { id: FacilityKind; name: string; benefit: string; base: number }[] = [
 { id:'stadium', name:'경기장', benefit:'레벨당 홈경기 수입 +€120K', base:12_000_000 },
 { id:'training', name:'훈련장', benefit:'레벨당 훈련 경험 추가 · 선수 성장', base:4_000_000 },
 { id:'academy', name:'유소년 아카데미', benefit:'23세 이하 선수 성장 가속', base:3_000_000 },
 { id:'medical', name:'의료 센터', benefit:'부상 예방 · 일일 치료 효율', base:2_000_000 },
 { id:'scouting', name:'스카우팅 센터', benefit:'영입 검토 범위와 후보 평가 개선', base:1_500_000 },
];
const COUNTRIES=MORE_NATIONS;
export const nationName = (code:string) => COUNTRIES[code]?.[0] || code;
export const nationFlag = (code:string) => COUNTRIES[code]?.[1] || '🌐';
export function availableNations(players: {id:string;nation:string;pos:string}[]) {
 // One pass over the players (a world holds about 25,000), not one pass per country.
 const tally=new Map<string,{count:number;gk:number}>();
 for(const p of new Map(players.map(p=>[p.id,p])).values()){const code=canonicalNation(p.nation);let t=tally.get(code);if(!t)tally.set(code,t={count:0,gk:0});t.count++;if(role(p.pos)==='GK')t.gk++;}
 return Object.keys(COUNTRIES).map(code=>{const t=tally.get(code);return {code,name:nationName(code),flag:nationFlag(code),count:t?.count??0,gk:t?.gk??0};}).filter(n=>n.count>=16&&n.gk>=1).sort((a,b)=>a.name.localeCompare(b.name,'ko'));
}
import {settleBoardTrust,appointBoardTrust} from './board-trust';
import {MATCH_RULES} from './match-plan';
export function careerOf(g: Game): Career {
 return g.career || { version:2,mode:'manager',sandbox:false,clubJob:g.teamId,nationalJob:null,national:null,clubArchive:{},offers:[],jobHistory:[],owner:null };
}
export const hasClub = (g:Game) => !!careerOf(g).clubJob;
export const isOwner = (g:Game) => careerOf(g).mode==='owner';
export const isSandbox = (g:Game) => careerOf(g).sandbox;
export function nationalTeam(code:string):Team{return {id:'NT:'+code,name:nationName(code),short:nationName(code),abbr:code,color:'#78b9e6',logo:'',league:'international'};}
function clubState(g:Game):ClubState{return {tactics:g.tactics,budget:g.budget,balance:g.balance,wageLimit:g.wageLimit,confidence:g.confidence};}
function bestCallups(players:Player[],code:string,g?:Game){const pool=players.filter(p=>p.nation===code&&(g?selectionHealthy(g,p):!p.injury));const xi=autoXI(pool);const keepers=pool.filter(p=>role(p.pos)==='GK'&&!xi.includes(p.id)).sort((a,b)=>b.rating-a.rating).slice(0,2);return [...new Set([...xi,...keepers.map(p=>p.id),...pool.sort((a,b)=>b.rating-a.rating).map(p=>p.id)])].slice(0,23);}
export function makeNational(g:Game,code:string):NationalState {
 const countries=availableNations(g.players).map(n=>n.code);if(!countries.includes(code))throw Error('국가대표를 구성할 선수 자료가 부족합니다.');
 const others=countries.filter(c=>c!==code),start=hash(code+g.year)%others.length;
 const fixtures=[0,6,12,18,24,30,36,42].filter(r=>g.world||r>=g.round).map((round,i)=>{const opponent=others[(start+i*7)%others.length];return {id:uuid(),...(g.world?{date:new Date(Date.parse(g.day)+i*42*86400000).toISOString().slice(0,10)}:{}),home:i%2?opponent:code,away:i%2?code:opponent,round,year:g.year,hg:null,ag:null};});
 const scheduled=Object.values(g.schedules).flat(2).filter(f=>f.hg===null&&(f.h==='NT:'+code||f.a==='NT:'+code)).sort((a,b)=>(a.date||'').localeCompare(b.date||'')).slice(0,30).map((f,i)=>({id:f.id!,date:f.date,home:f.h.slice(3),away:f.a.slice(3),round:i,year:Number(f.date!.slice(0,4)),hg:null,ag:null,competition:f.competition,phase:f.phase,decider:f.decider}));
 const squad=nationalRoster(g,code,scheduled[0]?.competition);return {country:code,squad,tactics:{formation:'4-3-3',mentality:'균형',press:'보통',passing:'혼합',lineup:autoXI(g.players.filter(p=>squad.includes(p.id)),'4-3-3',undefined,g)},fixtures:scheduled.length?scheduled:fixtures,index:0,match:null,confidence:75,results:[]};
}
const STAFF_NAMES:Record<StaffRole,string[]>={manager:['김민준','이정우','박태현','마르코 발렌티','알렉스 모건스','다니엘 베르너'],coach:['정시우','한도윤','오준서','루이스 알메이다','페테르 홀름','마테오 브루넬리'],scout:['윤지호','최현우','임건우','안드레 노박','에릭 린드','루카스 아벨'],operations:['서진혁','강도현','조민석','빅토르 메이어','니콜라스 베른','토마스 리베라']};
export const STAFF_LABELS:Record<StaffRole,string>={manager:'감독',coach:'수석 코치',scout:'수석 스카우트',operations:'운영 책임자'};
export function staffCandidates(g:Game,roleName:StaffRole):Staff[]{const roles:Record<StaffRole,string[]>= {manager:['manager'],coach:['assistant','coach'],scout:['scout_head','scout'],operations:['operations']};return staffCatalog('football').filter(p=>roles[roleName].includes(p.role)).map((p,i)=>({id:p.id,name:p.name,role:roleName,rating:p.rating,wage:p.salary/52,fee:p.salary/4,formation:['4-3-3','4-2-3-1','4-4-2','3-5-2'][i%4],philosophy:p.style==='development'?'유망주 육성':'즉시 전력'}));}
export function startCareer(db:Database,teamId:string,manager:string,title:string,setup:CareerSetup):Game {
 let g=createGame(db,teamId,manager,title);let owner:OwnerState|null=null;
 if(setup.mode==='owner'){
  const tier=WEALTH_LEVELS.find(w=>w.level===setup.wealth);if(!tier||!OWNER_STYLES.some(s=>s.id===setup.style))throw Error('구단주 유형과 재산 단계를 선택하세요.');
  const reserve=tier.reserve*(setup.style==='royal'?1.5:setup.style==='consortium'?1.2:1);
  owner={style:setup.style,wealth:tier.level,reserve,invested:0,approval:setup.style==='socios'?85:65,staff:(['manager','coach','scout','operations'] as StaffRole[]).map(r=>staffCandidates(g,r)[1]||staffCandidates(g,r)[0]),facilities:{stadium:1,training:1,academy:0,medical:0,scouting:1},projects:[],priority:'balanced',support:0,lastRecruitRound:-1,log:[]};
 }
 const club=setup.mode==='owner'||setup.job!=='national';
 const national=setup.mode==='manager'&&setup.job!=='club'?makeNational(g,setup.nation):null;
 g={...g,career:{version:2,mode:setup.mode,sandbox:setup.sandbox,clubJob:club?teamId:null,nationalJob:national?.country||null,national,clubArchive:{},offers:[],jobHistory:[...(club?[{day:g.day,kind:'club' as const,target:teamId,action:'appointed' as const}]:[]),...(national?[{day:g.day,kind:'national' as const,target:national.country,action:'appointed' as const}]:[])],owner},messages:[]};
 g=migratePeople(g);if(setup.founding)g=foundClub(g,setup.founding);
 g={...appointBoardTrust(g,setup.board),rules:MATCH_RULES};
 return notify(syncManagers(g),'새 커리어 시작',setup.mode==='owner'?'감독과 지원진에게 선수단을 맡기고 구단의 경영을 시작합니다.':club?(national?'프로팀과 국가대표의 감독직을 함께 맡았습니다. 두 직책의 계약은 독립적으로 관리됩니다.':'프로팀 감독으로 부임했습니다. 직책·오퍼에서 국가대표 겸임을 신청할 수 있습니다.'):'국가대표 감독으로 부임했습니다. 직책·오퍼에서 프로팀 겸임을 신청할 수 있습니다.');
}
const barredClub=(g:Game)=>g.boardConfidence?.barred&&g.day<g.boardConfidence.barred.until?g.boardConfidence.barred.club:undefined;
export function requestOffer(g:Game,kind:JobKind,target:string):Game {
 const c=careerOf(g);if(c.mode!=='manager')throw Error('감독 커리어에서 사용할 수 있습니다.');
 if((kind==='club'?c.clubJob:c.nationalJob)===target)throw Error('이미 맡고 있는 직책입니다.');
 let name='';
 if(kind==='club'&&barredClub(g)===target)throw Error('최근 경질된 구단에는 1년 동안 다시 지원할 수 없습니다.');
 if(kind==='club'){const t=g.teams.find(t=>t.id===target);if(!t||['international','external'].includes(t.league)||t.inactive||g.players.filter(p=>p.teamId===target).length<11)throw Error('부임할 수 없는 구단입니다.');name=teamName(t);}else {if(!availableNations(g.players).some(n=>n.code===target))throw Error('선수 자료가 부족한 국가대표입니다.');name=nationName(target);}
 const expires=new Date(Date.parse(g.day)+30*86400000).toISOString().slice(0,10);
 const offer={id:uuid(),kind,target,name,offered:g.day,expires,salary:kind==='club'?Math.round(reputation(g.teams.find(t=>t.id===target)!)*150):8000};
 return notify({...g,career:{...c,offers:[offer,...c.offers.filter(o=>o.kind!==kind||o.target!==target)].slice(0,30)}},`${name} · 감독직 제안`,`${kind==='club'?'프로팀':'국가대표'} 감독직 제안을 받았습니다. ${expires}까지 수락할 수 있습니다. 다른 직책은 유지됩니다.`);
}
export function acceptOffer(g:Game,id:string):Game {
 const c=careerOf(g),offer=c.offers.find(o=>o.id===id);if(!offer||c.mode!=='manager')throw Error('유효한 감독직 오퍼가 없습니다.');if(offer.expires<g.day)throw Error('기한이 지난 오퍼입니다. 새로 지원하세요.');
 const history=[...c.jobHistory,...((offer.kind==='club'?c.clubJob:c.nationalJob)?[{day:g.day,kind:offer.kind,target:(offer.kind==='club'?c.clubJob:c.nationalJob)!,action:'resigned' as const}]:[]),{day:g.day,kind:offer.kind,target:offer.target,action:'appointed' as const}].slice(-200);
 if(offer.kind==='national'){
  if(c.national?.match)throw Error('국가대표 경기를 마친 뒤 부임하세요.');
  return notify({...g,career:{...c,nationalJob:offer.target,national:makeNational(g,offer.target),offers:c.offers.filter(o=>o.kind!=='national'),jobHistory:history}},`${offer.name} 국가대표 부임`,'프로팀 직책과 계약·전술·재정은 유지됩니다.');
 }
 if(g.match)throw Error('프로팀 경기를 마친 뒤 부임하세요.');
 const roster=g.players.filter(p=>p.teamId===offer.target),team=g.teams.find(t=>t.id===offer.target)!;
 const budget=Math.round((reputation(team)-45)**2*46000);
 const state=c.clubArchive[offer.target]?{...c.clubArchive[offer.target]}:{tactics:{formation:'4-3-3',mentality:'균형',press:'보통',passing:'혼합',lineup:autoXI(roster)},budget,balance:budget*2.5,wageLimit:Math.round(roster.reduce((s,p)=>s+p.wage,0)*1.45),confidence:75};
 if(state.tactics.lineup.length!==11||state.tactics.lineup.some(id=>!roster.some(p=>p.id===id)))state.tactics={...state.tactics,lineup:autoXI(roster,state.tactics.formation,undefined,g)};
 const archive={...c.clubArchive,...(c.clubJob?{[g.teamId]:clubState(g)}:{})};delete archive[offer.target];
 return appointBoardTrust(notify({...g,...state,teamId:offer.target,trainedDay:'',career:{...c,clubJob:offer.target,clubArchive:archive,offers:c.offers.filter(o=>o.kind!=='club'),jobHistory:history}},`${offer.name} 프로팀 부임`,'국가대표 직책과 소집 명단·전술·일정은 유지됩니다.'));
}
export function resignJob(g:Game,kind:JobKind):Game {
 const c=careerOf(g),target=kind==='club'?c.clubJob:c.nationalJob;if(c.mode!=='manager'||!target)throw Error('사임할 직책이 없습니다.');
 if(kind==='club'&&g.match||kind==='national'&&c.national?.match)throw Error('해당 팀의 경기를 마친 뒤 사임하세요.');
 const next={...c,jobHistory:[...c.jobHistory,{day:g.day,kind,target,action:'resigned' as const}].slice(-200)};
 if(kind==='club'){next.clubJob=null;next.clubArchive={...c.clubArchive,[g.teamId]:clubState(g)};}else{next.nationalJob=null;next.national=null;}
 return notify({...g,career:next},`${kind==='club'?'프로팀':'국가대표'} 감독 사임`,'다른 감독직과 해당 팀의 운영 상태는 그대로 유지됩니다. 직책·오퍼에서 언제든 다시 지원할 수 있습니다.');
}
export function declineOffer(g:Game,id:string){return {...g,career:{...careerOf(g),offers:careerOf(g).offers.filter(o=>o.id!==id)}};}
export function nationalProjection(g:Game):Game {
 const n=careerOf(g).national;if(!n)throw Error('국가대표 감독직이 없습니다.');
 const codes=[...new Set([n.country,...n.fixtures.flatMap(f=>[f.home,f.away])])];
 return {...g,world:undefined,afd:undefined,career:undefined,teamId:'NT:'+n.country,teams:[...g.teams.filter(t=>!codes.some(code=>t.id==='NT:'+code)),...codes.map(nationalTeam)],tactics:n.tactics,match:n.match};
}
export function nationalDue(g:Game){const n=careerOf(g).national;return !!n&&(!!n.match||!!n.fixtures[n.index]&&(n.fixtures[n.index].date?n.fixtures[n.index].date!<=roundDate(g):n.fixtures[n.index].round<=g.round));}
export function changeNational(g:Game,fn:(n:NationalState)=>NationalState):Game{const c=careerOf(g);if(!c.national)throw Error('국가대표 감독직이 없습니다.');return {...g,career:{...c,national:fn(c.national)}};}
export function callupPlayer(g:Game,id:string):Game {
 return changeNational(g,n=>{if(n.match)throw Error('경기 중에는 소집 명단을 바꿀 수 없습니다.');const p=g.players.find(p=>p.id===id&&p.nation===n.country);if(!p)throw Error('해당 국가의 선수가 아닙니다.');const squad=n.squad.includes(id)?n.squad.filter(x=>x!==id):[...n.squad,id];validateNationalRoster(g,squad,n.fixtures[n.index]?.competition);if(!g.players.some(p=>squad.includes(p.id)&&role(p.pos)==='GK'))throw Error('골키퍼를 최소 1명 소집하세요.');return {...n,squad,tactics:{...n.tactics,lineup:autoXI(g.players.filter(p=>squad.includes(p.id)),n.tactics.formation,tacticRoles(n.tactics),g)}};});
}
export function autoNationalXI(g:Game):Game{return changeNational(g,n=>{if(n.match)throw Error('경기 중에는 선발을 바꿀 수 없습니다.');const lineup=autoXI(g.players.filter(p=>n.squad.includes(p.id)&&selectionHealthy(g,p)),n.tactics.formation,tacticRoles(n.tactics),g);return {...n,tactics:{...n.tactics,lineup:selectionSlots(g,lineup)}};});}
export function autoNational(g:Game):Game{return changeNational(g,n=>{if(n.match)throw Error('경기 중에는 소집을 바꿀 수 없습니다.');const squad=nationalRoster(g,n.country,n.fixtures[n.index]?.competition);return {...n,squad,tactics:{...n.tactics,lineup:autoXI(g.players.filter(p=>squad.includes(p.id)),n.tactics.formation,tacticRoles(n.tactics),g)}};});}
export function beginNational(g:Game,syncCalendar=true):Game {
 if(!g.match&&!g.career?.national?.match&&syncCalendar)g=prepareCareerMatch(g,'national');
 const n=careerOf(g).national;if(!n)throw Error('국가대표 감독직이 없습니다.');if(n.match)return g;if(g.match)throw Error('진행 중인 프로팀 경기를 먼저 마치세요.');const f=n.fixtures[n.index];if(!f)throw Error('이번 시즌의 국가대표 일정이 끝났습니다.');
 const days=Math.max(0,Math.ceil((Date.parse(f.date||roundDate(g))-Date.parse(g.day))/86400000));g=advanceDays(g,days);
 validateNationalRoster(g,n.squad,f.competition);const own=g.players.filter(p=>n.squad.includes(p.id));if(n.tactics.lineup.length!==11||new Set(n.tactics.lineup).size!==11||n.tactics.lineup.some(id=>!own.some(p=>p.id===id&&selectionHealthy(g,p)&&p.lastAppearance!==g.day))||role(own.find(p=>p.id===n.tactics.lineup[0])!.pos)!=='GK')throw Error('부상 선수를 제외하고 골키퍼를 포함한 선발 11명을 구성하세요.');
 const opponent=f.home===n.country?f.away:f.home;g=prepareNationalMatchSquad(g,opponent,g.world?.competitions[f.competition||'']);
 const opp=eventPool(g.players.filter(p=>canonicalNation(p.nation)===canonicalNation(opponent)&&selectionHealthy(g,p)&&p.lastAppearance!==g.day),g.world?.competitions[f.competition||'']);
 return changeNational(g,n=>({...n,match:{home:'NT:'+f.home,away:'NT:'+f.away,minutes:{},minute:0,hg:0,ag:0,shots:[0,0],onTarget:[0,0],possession:[0,0],events:[{minute:0,kind:'info',text:(g.world?.competitions[f.competition||'']?.name||'국제 경기')+' 시작!'}],homeXI:f.home===n.country?n.tactics.lineup:autoXI(opp),awayXI:f.away===n.country?n.tactics.lineup:autoXI(opp),subs:0,off:[],seed:hash(g.id+f.id),half:false,finished:false,scorers:[],ball:[50,50],owner:6}}));
}
export function tickNational(g:Game):Game {if(g.career?.national?.match?.finished)return g;return changeNational(g,n=>{const match=tickMatch(nationalProjection(g),g).match!;const f=n.fixtures[n.index],fixture=g.schedules[f.competition||'']?.flat().find(x=>x.id===f.id);if(fixture&&match.minute>=90){let seed=match.seed;finishWorldMinute(g,match,fixture,()=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed/4294967296;});match.seed=seed;}return {...n,match};});}
export function subNational(g:Game,out:string,into:string):Game {
 const n=careerOf(g).national!;if(!n.squad.includes(into))throw Error('소집된 선수만 교체할 수 있습니다.');
 const projection=nationalProjection(g);projection.players=g.players.map(p=>n.squad.includes(p.id)?{...p,teamId:projection.teamId}:p);
 return changeNational(g,n=>({...n,match:substitute(projection,out,into).match}));
}
export function finishNational(g:Game):Game {
 const n=careerOf(g).national,m=n?.match;if(!n||!m?.finished)throw Error('국가대표 경기를 먼저 마치세요.');
 const f=n.fixtures[n.index],diff=m.home==='NT:'+n.country?m.hg-m.ag:m.ag-m.hg;
 let out=changeNational(g,n=>({...n,match:null,index:n.index+1,confidence:Math.max(10,Math.min(100,n.confidence+(diff>0?3:diff<0?-4:0))),fixtures:n.fixtures.map((x,i)=>i===n.index?{...x,hg:m.hg,ag:m.ag}:x),results:[...n.results,{year:g.year,home:f.home,away:f.away,hg:m.hg,ag:m.ag}].slice(-100)}));
 if(!f.competition&&out.career!.national!.index>=out.career!.national!.fixtures.length){const nextBase={...out,day:new Date(Date.parse(out.day)+42*86400000).toISOString().slice(0,10)};const next=makeNational(nextBase,n.country);out=changeNational(out,prior=>({...next,tactics:prior.tactics,squad:prior.squad,results:prior.results,confidence:prior.confidence}));}
 out=recordResult(syncManagers({...out,matchCheckpoint:undefined}),{h:m.home,a:m.away,hg:m.hg,ag:m.ag});
 const minutes=matchMinutes(m);out={...out,players:out.players.map(p=>appearanceCondition(p,minutes[p.id]||0,out.day,p.nation===n.country?n.tactics.press:'보통'))};
 commitFootballHealth(out,m);
 if(f.competition){out={...out,schedules:{...out.schedules,[f.competition]:out.schedules[f.competition].map(row=>row.map(x=>{if(x.id!==f.id)return x;const [h,a]=aggregateBefore(out,x);return {...x,hg:m.hg,ag:m.ag,pens:m.pens,winner:m.pens?(m.pens[0]>m.pens[1]?x.h:x.a):m.hg+h>m.ag+a?x.h:m.hg+h<m.ag+a?x.a:undefined};}))}};}out=settleWorld(out,out.day);
 return notify(out,`${nationName(f.home)} ${m.hg} : ${m.ag} ${nationName(f.away)}`,'국가대표 경기 결과와 출전 선수의 체력·경기 감각을 반영했습니다. 클럽과 국가대표 일정은 같은 날짜로 진행됩니다.');
}
function ownerOf(g:Game):OwnerState {const o=careerOf(g).owner;if(!isOwner(g)||!o)throw Error('구단주 커리어에서 사용할 수 있습니다.');return o;}
function ownerChange(g:Game,owner:OwnerState,text:string){return notify({...g,career:{...careerOf(g),owner:{...owner,log:[{day:g.day,text},...owner.log].slice(0,60)}}},'구단 운영 보고',text);}
function charge(g:Game,amount:number,category='severance'){if(!Number.isFinite(amount)||amount<=0)throw Error('올바른 금액을 입력하세요.');if(!isSandbox(g)&&g.balance<amount)throw Error('구단 잔고가 부족합니다.');recordCash(g,-amount,category,'구단 운영 지출',false);return {...g,balance:isSandbox(g)?g.balance:g.balance-amount,budget:isSandbox(g)?g.budget:Math.min(g.budget,Math.max(0,g.balance-amount))};}
export function investCapital(g:Game,amount:number):Game {
 const o=ownerOf(g);if(!Number.isFinite(amount)||amount<=0)throw Error('투자 금액을 확인하세요.');if(!isSandbox(g)&&amount>o.reserve)throw Error('투자 가능 자금이 부족합니다.');if(!isSandbox(g)&&o.style==='consortium'&&amount>o.reserve*.25)throw Error('컨소시엄은 1회에 잔여 자금의 25%까지만 출자할 수 있습니다.');
 if(g.office)g={...g,office:{...g.office,capitalBasis:(g.office.capitalBasis??g.balance)+amount}};recordCash(g,amount,'capital','구단주 출자',false);return ownerChange({...financialEntry(g,'contributions',amount),balance:g.balance+amount},{...o,reserve:isSandbox(g)?o.reserve:o.reserve-amount,invested:o.invested+amount},`${money(amount)}을 구단에 출자했습니다. 이적 지원 한도는 별도로 배정하세요.`);
}
export function allocateSupport(g:Game,amount:number,wages:number):Game {
 const o=ownerOf(g);if(!Number.isFinite(amount)||!Number.isFinite(wages)||amount<0||wages<0)throw Error('예산과 주급 한도를 확인하세요.');
 if(!isSandbox(g)&&amount>g.balance*(o.style==='socios'?.6:1))throw Error(o.style==='socios'?'회원 구단은 잔고의 60%까지만 이적 지원에 배정할 수 있습니다.':'구단 잔고보다 큰 예산을 배정할 수 없습니다.');
 if(wages<mySquad(g).reduce((s,p)=>s+p.wage,0))throw Error('현재 선수단 주급보다 낮은 한도를 배정할 수 없습니다.');
 return ownerChange({...g,budget:amount,wageLimit:wages},{...o,support:amount},`감독·스카우트진에 이적 지원 ${money(amount)}, 주급 한도 ${money(wages)}를 배정했습니다. 선수 선택과 협상은 지원진이 진행합니다.`);
}
export function hireStaff(g:Game,id:string,roleName:StaffRole):Game{return officeAction(structuredClone(g),{type:'hire',id});}
export function dismissStaff(g:Game,roleName:StaffRole):Game {const o=ownerOf(g),staff=o.staff.find(s=>s.role===roleName);if(!staff)throw Error('해임할 인재가 없습니다.');if(g.match)throw Error('경기 후에 해임하세요.');if(g.office)g={...g,office:{...g.office,staff:g.office.staff.filter(x=>x.id!==staff.id)}};return ownerChange(charge(g,staff.wage*4),{...o,staff:o.staff.filter(s=>s.role!==roleName)},`${staff.name} 해임 · 보상금 ${money(staff.wage*4)}. ${roleName==='manager'?'후임 감독을 채용해야 경기를 진행할 수 있습니다.':''}`);}
export function facilityCost(g:Game,kind:FacilityKind){const o=ownerOf(g),def=FACILITIES.find(f=>f.id===kind)!;return Math.round(def.base*(o.facilities[kind]+1)*(o.style==='property'&&kind==='stadium'?.75:o.style==='empire'&&kind==='scouting'?.7:1));}
export function buildFacility(g:Game,kind:FacilityKind):Game {
 const o=ownerOf(g);if(o.facilities[kind]>=5)throw Error('시설은 최대 5레벨입니다.');if(o.projects.some(p=>p.kind===kind))throw Error('이미 건설 중입니다.');const cost=facilityCost(g,kind);
 return ownerChange(charge(useFacilityFund(g,kind,cost),cost,'facilities'),{...o,projects:[...o.projects,{kind,finishRound:g.round+3,cost}]},`${FACILITIES.find(f=>f.id===kind)!.name} ${o.facilities[kind]?'확충':'설립'} 착공 · 3라운드 후 완공 · ${money(cost)}.`);
}
export function ownerRecruit(g:Game):Game {
 const o=ownerOf(g),manager=o.staff.find(s=>s.role==='manager'),scout=o.staff.find(s=>s.role==='scout');if(!manager||!scout)throw Error('감독과 스카우트를 먼저 채용하세요.');if(o.lastRecruitRound===g.round)throw Error('이번 라운드 영입 검토를 이미 진행했습니다.');if(!inWindow(g))throw Error('이적 시장이 열릴 때 영입을 지시할 수 있습니다.');if(g.match)throw Error('경기 후에 영입 검토를 진행하세요.');
 if(g.teamId===ARMY){const candidate=g.players.filter(p=>p.teamId!==ARMY&&['KOR','KORS'].includes(p.nation)&&p.age>=18&&p.age<=27&&!g.recruitment?.military[p.id]?.served&&!g.recruitment?.military[p.id]?.active).sort((a,b)=>b.rating-a.rating).find(p=>!recruitmentIssue(g,p,ARMY,true)&&g.players.filter(q=>q.teamId===p.teamId).length>16);if(!candidate)return ownerChange(g,{...o,lastRecruitRound:g.round},'입대 심사: 복무 가능한 후보가 없습니다.');try{const next=enlistPlayer({...g,career:{...careerOf(g),mode:'manager'}},candidate.id);return ownerChange({...next,career:g.career},{...o,lastRecruitRound:g.round},'감독이 '+candidate.name+'의 두 시즌 복무 임대를 진행했습니다.');}catch(e){return ownerChange(g,{...o,lastRecruitRound:g.round},(e as Error).message);}}
 const roster=mySquad(g),counts=new Map<string,number>();for(const p of g.players)counts.set(p.teamId,(counts.get(p.teamId)||0)+1);
 const needs=['GK','DF','MF','FW'].sort((a,b)=>roster.filter(p=>role(p.pos)===a).length-({GK:3,DF:8,MF:8,FW:5}[a]||0)-(roster.filter(p=>role(p.pos)===b).length-({GK:3,DF:8,MF:8,FW:5}[b]||0)));
 const headroom=isSandbox(g)?Number.MAX_SAFE_INTEGER:g.wageLimit-roster.reduce((s,p)=>s+p.wage,0),budget=isSandbox(g)?Number.MAX_SAFE_INTEGER:Math.min(g.budget,g.balance,o.support);
 const pool=g.players.filter(p=>p.teamId!==g.teamId&&p.teamId!=='INT-POOL'&&!p.teamId.startsWith('NT:')&&(p.teamId==='FREE'||(counts.get(p.teamId)||0)>16)&&(p.teamId==='FREE'?0:p.value*1.2)+p.wage*12<=budget&&p.wage*1.15<=headroom&&(selectionHealthy(g,p)));
 const limit=100+o.facilities.scouting*100+scout.rating*3+(o.style==='empire'?300:0);
 const coaching=coachProfile(g.office?.staff.find(p=>p.role==='manager')?.name||manager.name,g.office?.staff.find(p=>p.role==='manager')?.style);
 const score=(p:Player)=>coachFit(coaching,p)+(o.priority==='youth'?p.potential+(p.age<24?12:-15):o.priority==='immediate'?p.rating*1.25:p.rating+p.potential*.15)+(role(p.pos)===needs[0]?15:0)+hash(p.id+scout.id)%Math.max(1,100-scout.rating);
 const candidate=pool.sort((a,b)=>hash(a.id+g.round)-hash(b.id+g.round)).slice(0,limit).sort((a,b)=>score(b)-score(a)).find(p=>isSandbox(g)||!recruitmentIssue(g,p));
 if(!candidate)return ownerChange(g,{...o,lastRecruitRound:g.round},'지원진 보고: 예산·주급·선수단 조건을 충족하는 후보가 없습니다. 예산 또는 주급 한도를 조정하세요.');
 const rivals=rivalBids(g,candidate),fee=candidate.teamId==='FREE'?0:Math.ceil(Math.max(candidate.value*1.1,...rivals.map(b=>b.fee))),wage=Math.ceil(Math.max(candidate.wage*1.15,...rivals.map(b=>b.wage)));if(fee*1.05+wage*52*.05+candidate.wage*8>budget||wage>headroom)return ownerChange(g,{...o,lastRecruitRound:g.round},'지원진 보고: 경쟁 구단의 제안으로 현재 지원 예산을 초과했습니다. 다음 검토를 위해 예산을 확대하거나 영입 방향을 조정하세요.');
 let delegated:Game;try{delegated=negotiateTransfer({...g,career:{...careerOf(g),mode:'manager'}},candidate.id,{...defaultDeal(candidate),fee,wage});}catch(e){return ownerChange(g,{...o,lastRecruitRound:g.round},'지원진 보고: '+(e as Error).message);}
 return ownerChange({...delegated,career:g.career},{...o,lastRecruitRound:g.round,support:Math.max(0,o.support-(g.budget-delegated.budget))},`${manager.name} 감독과 ${scout.name} 스카우트가 ${candidate.name}을 선택해 ${money(fee)}에 영입했습니다.`);
}
export function prepareOwnerMatch(g:Game):Game {
 if(!isOwner(g)||g.match)return g;const o=ownerOf(g),manager=o.staff.find(s=>s.role==='manager');if(!manager)throw Error('감독을 채용해야 경기를 진행할 수 있습니다.');g=prepareOwnerRegistration(g);
 const current=g.office?.staff.find(p=>p.role==='manager'),profile=coachProfile(current?.name||manager.name,current?.style),style=profile.style;
 const choices=[...new Set([profile.formation||manager.formation,manager.formation,'4-3-3','4-2-3-1','4-4-2','3-5-2'])].filter(f=>FORMATIONS[f]);
 const byId=new Map(mySquad(g).map(p=>[p.id,p]));
 const plans=choices.map((formation,i)=>{let candidate={...g,tactics:{formation,mentality:'균형',press:'보통',passing:'혼합',lineup:[] as string[]}};candidate={...candidate,registrations:{...candidate.registrations,[g.teamId]:autoRegistration(candidate)}};const lineup=eligibleXI(candidate,formation),roles=FORMATIONS[formation];const score=lineup.reduce((n,id,j)=>n+selectionScore(byId.get(id)!,roles[j]),0)+(i===0?12:0)+(lineup.length===11?10000:0);return {candidate,lineup,formation,score};}).sort((a,b)=>b.score-a.score);
 const chosen=plans[0],fitness=chosen.lineup.reduce((n,id)=>n+(byId.get(id)?.fitness||0),0)/Math.max(1,chosen.lineup.length),press=style==='press'&&fitness>=66;
 return {...chosen.candidate,tactics:{team:{width:style==='counter'?'wide':'standard',tempo:press?'fast':fitness<60?'slow':'normal',line:press?'high':style==='counter'?'deep':'standard',transition:press?'counterpress':style==='counter'?'counter':'hold',focus:style==='possession'?'central':'mixed'},formation:chosen.formation,mentality:profile.risk>.7&&fitness>=66?'공격':profile.risk<.35?'수비':'균형',press:press?'강하게':'보통',passing:style==='possession'?'짧게':style==='counter'?'길게':'혼합',lineup:chosen.lineup}};
}
export function ownerAfterRound(before:Game,after:Game):Game {
 if(!isOwner(after)){
 const f=after.office?.board?.facilities;if(!f)return after;
 const coach=after.office?.staff.filter(s=>['coach','assistant'].includes(s.role)).reduce((n,s)=>Math.max(n,s.rating),0)||0;
 const players=after.players.map(p=>{if(p.teamId!==after.teamId)return p;const xp=p.xp+Math.floor((f.training||0)/2)+(p.age<23?f.academy||0:0)+(coach>=80?1:0);return {...p,xp:xp%8,rating:Math.min(p.potential,p.rating+Math.floor(xp/8)),fitness:Math.min(100,p.fitness+(f.medical||0)),injury:p.injury};});
 const income=before.match?.home===after.teamId?(f.stadium||0)*120000:0;recordCash(after,income,'hospitality','경기장 시설 수입',false);return {...financialEntry(after,'revenue',income),players,balance:after.balance+income};
 }let o=ownerOf(after);const completed=o.projects.filter(p=>p.finishRound<=after.round),facilities={...o.facilities};let refund=0;for(const p of completed){if(facilities[p.kind]>=5)refund+=p.cost;else facilities[p.kind]++;}if(refund){recordCash(after,refund,'facilities','최고 5레벨 시설 확충비 환급',false);after={...after,balance:after.balance+refund};}
 const income=after.office?0:Math.round((120000+(o.staff.find(s=>s.role==='operations')?.rating||30)*2500)*(o.style==='corporate'?1.4:1));
 const coach=o.staff.find(s=>s.role==='coach')?.rating||0,training=facilities.training;
 const players=after.players.map(p=>{if(p.teamId!==after.teamId)return p;const xp=p.xp+(coach?(coach>=80?2:1)+Math.floor(training/2)+(p.age<23?facilities.academy:0):0);return {...p,xp:xp%8,rating:Math.min(p.potential,p.rating+Math.floor(xp/8)),fitness:Math.min(100,p.fitness+facilities.medical),injury:p.injury};});
 const m=before.match,diff=m?(m.home===before.teamId?m.hg-m.ag:m.ag-m.hg):0;const approval=Math.max(0,Math.min(100,o.approval+(diff>0?2:diff<0?(o.style==='royal'?-5:-3):0)));
 recordCash(after,income,'affiliate','구단 사업 수입',false);recordCash(after,m?.home===after.teamId?facilities.stadium*120000:0,'hospitality','경기장 시설 수입',false);let out={...financialEntry(after,'revenue',income+(m?.home===after.teamId?facilities.stadium*120000:0)),players,balance:after.balance+income+(m?.home===after.teamId?facilities.stadium*120000:0),career:{...careerOf(after),owner:{...o,approval,facilities,projects:o.projects.filter(p=>p.finishRound>after.round)}}};
 for(const p of completed)out=notify(out,'시설 완공',`${FACILITIES.find(f=>f.id===p.kind)!.name} ${facilities[p.kind]}레벨 운영을 시작합니다.`) as typeof out;
 return out;
}
export function sandboxRecruit(g:Game,pid:string):Game {
 if(!isSandbox(g))throw Error('샌드박스 커리어에서 사용할 수 있습니다.');if(isOwner(g)||!hasClub(g))throw Error('프로팀 감독직을 맡은 샌드박스에서 직접 영입할 수 있습니다.');if(g.match)throw Error('경기 후에 영입하세요.');
 const p=g.players.find(p=>p.id===pid);if(!p||p.teamId===g.teamId)throw Error('다른 구단의 선수를 선택하세요.');
 return notify({...g,players:g.players.map(x=>x.id===pid?{...x,teamId:g.teamId,fitness:100,morale:100}:x),transfers:[{player:p.name,from:p.teamId,to:g.teamId,fee:0,day:g.day},...g.transfers]},'샌드박스 자유 영입',`${p.name} 영입을 완료했습니다. 이적 기간·금액·주급·상대 구단 제한이 적용되지 않습니다.`);
}
export function generateOffers(g:Game):Game {
 if(isOwner(g)||g.round===0||g.round%6)return g;const c=careerOf(g);let out={...g,career:{...c,offers:c.offers.filter(o=>o.expires>=g.day)}};
 const squad=new Map<string,number>();for(const p of g.players)squad.set(p.teamId,(squad.get(p.teamId)||0)+1);
 const clubs=g.teams.filter(t=>!t.inactive&&!['international','external'].includes(t.league)&&t.id!==c.clubJob&&t.id!==barredClub(g)&&(squad.get(t.id)||0)>=11),nations=availableNations(g.players).filter(n=>n.code!==c.nationalJob);
 if(clubs.length)out=requestOffer(out,'club',clubs[hash(g.id+g.round+'club')%clubs.length].id) as typeof out;
 if(nations.length)out=requestOffer(out,'national',nations[hash(g.id+g.round+'nation')%nations.length].code) as typeof out;
 return out;
}
export function completeClubRound(g:Game):Game {const review=g.match?.finished?buildMatchReview(g,g.match):undefined;const out=settleBoardTrust(generateOffers(ownerAfterRound(g,finishRound(g))));return {...(review?{...afterMatch(out),matchReview:review}:out),rules:MATCH_RULES};}
export function simulateUnemployedRound(g:Game):Game {if(hasClub(g))throw Error('프로팀 경기를 진행하세요.');if(nationalDue(g))throw Error('국가대표 경기를 먼저 진행하세요.');return generateOffers(finishRound(g));}
export function renewNationalSeason(g:Game):Game {
 const c=careerOf(g),national=c.national?{...makeNational(g,c.national.country),results:c.national.results,confidence:c.national.confidence}:null;
 const owner=c.owner?{...c.owner,lastRecruitRound:-1,projects:c.owner.projects.map(p=>({...p,finishRound:Math.max(1,p.finishRound-Math.max(...Object.values(g.schedules).map(r=>r.length)))}))}:null;
 return {...g,career:{...c,national,owner,offers:[]}};
}
