import {type Game,type Player,autoXI,notify} from './game';
import {registrationOf,registrationRules,foreignPlayer,turkishYouth,EU} from './registration';
import {windowOpen} from './competition-rules';
export const ARMY='kd-351474c4';
// Former academy players who keep regional eligibility.
const BASQUE_ALUMNI=new Set(["Samuel Álvarez", "Ariel Luna"]);
export type RecruitmentPolicy={basque:string[];mexican:string[];military:Record<string,{parent:string;until:string;served:boolean;active:boolean}>;imports:{club:string;player:string;season:number}[]};
const nextService=(day:string)=>{const d=new Date(day+'T12:00:00Z');d.setUTCFullYear(d.getUTCFullYear()+2);return d.toISOString().slice(0,10);};
export const transferSeason=(day:string)=>Number(day.slice(0,4))-(day.slice(5,7)<'07'?1:0);
export function ensureRecruitment(g:Game):Game{
 if(g.recruitment)return g;
 return {...g,recruitment:{basque:g.players.filter(p=>p.teamId==='93'||BASQUE_ALUMNI.has(p.name)).map(p=>p.id),mexican:g.players.filter(p=>p.teamId==='219').map(p=>p.id),imports:[],military:Object.fromEntries(g.players.filter(p=>p.teamId===ARMY).map(p=>[p.id,{parent:'FREE',until:nextService(g.day),served:false,active:true}]))}};
}
export function recruitmentIssue(game:Game,p:Player,buyer=game.teamId,military=false):string|null{
 const g=ensureRecruitment(game),t=g.teams.find(t=>t.id===buyer);if(!t)return '영입 구단이 없습니다.';
 const policy=g.recruitment!;
 if(t.foundation)return null;
 if(p.teamId===ARMY||policy.military[p.id]?.active)return '군 복무 중에는 이적·판매·재임대가 불가능합니다. 복무 만료 시 원소속 구단으로 복귀합니다.';
 if(buyer===ARMY){if(!military)return '김천 터빈은 매매 대신 군 입대 메뉴로 두 시즌 복무 임대를 진행합니다.';if(!['KOR','KORS'].includes(p.nation))return '김천 터빈은 대한민국 선수만 입대할 수 있습니다.';if(p.age<18||p.age>27)return '게임의 입대 대상은 18~27세입니다.';if(policy.military[p.id]?.served)return '이미 복무한 선수는 다시 입대할 수 없습니다.';return null;}
 if(buyer==='93'&&!policy.basque.includes(p.id)&&!BASQUE_ALUMNI.has(p.name)&&!(p.generated&&p.id.startsWith('gen:93:')))return '빌바오 통장이: 바스크 출생·육성 자격이 확인되지 않았습니다. 국적만으로는 판정하지 않습니다.';
 if(buyer==='219'&&p.nation!=='MEX'&&!policy.mexican.includes(p.id))return '과달라하라 때까치: 멕시코 선수 영입 정책에 맞지 않습니다.';
 const projected={...g,teamId:buyer},r=registrationRules(t.league),reg=registrationOf(projected);
 if(foreignPlayer(projected,p,reg)&&r.foreign<99&&g.players.filter(x=>x.id!==p.id&&x.teamId===buyer&&reg.players.includes(x.id)&&foreignPlayer(projected,x,reg)).length>=r.foreign)return `외국인 등록 ${r.foreign}명 한도입니다. 등록 명단의 외국인 슬롯을 먼저 비우세요.`;
 if(r.code==='tur'&&foreignPlayer(projected,p,reg)&&!turkishYouth(g,p)&&g.players.filter(x=>x.teamId===buyer&&reg.players.includes(x.id)&&foreignPlayer(projected,x,reg)&&!turkishYouth(g,x)).length>=10)return '튀르키예 성인 외국인 10명 슬롯이 찼습니다. 나머지 슬롯은 23세 이하용입니다.';
 if(r.code==='ita'&&!EU.has(p.nation)&&!['ENG','SCO','WAL','NIR','SUI'].includes(p.nation)&&!g.teams.find(t=>t.id===p.teamId)?.league.startsWith('ita.')){if(t.league==='ita.2')return '이탈리아 2부는 해외 비EU 선수의 직접 신규 등록을 제한합니다.';if(policy.imports.filter(x=>x.club===buyer&&x.season===transferSeason(g.day)).length>=2)return '이탈리아의 시즌당 해외 비EU 신규 영입 슬롯 2개를 사용했습니다.';}
 return null;
}
export function checkRecruitment(g:Game,p:Player,buyer=g.teamId){if(g.career?.sandbox&&buyer===g.teamId)return;const issue=recruitmentIssue(g,p,buyer);if(issue)throw Error(issue);}
export function recordRecruitment(game:Game,p:Player,buyer=game.teamId):Game{const g=ensureRecruitment(game),t=g.teams.find(t=>t.id===buyer);if(t?.league==='ita.1'&&!EU.has(p.nation)&&!['ENG','SCO','WAL','NIR','SUI'].includes(p.nation)&&!g.teams.find(t=>t.id===p.teamId)?.league.startsWith('ita.'))return {...g,recruitment:{...g.recruitment!,imports:[...g.recruitment!.imports.filter(x=>x.season>=transferSeason(g.day)-1),{club:buyer,player:p.id,season:transferSeason(g.day)}]}};return g;}
export function enlistPlayer(game:Game,id:string):Game{
 let g=ensureRecruitment(game);if(g.career?.mode==='owner')throw Error('선수 입대 선발은 감독에게 위임하세요.');if(g.match||g.career?.national?.match)throw Error('경기 종료 후 입대하세요.');
 const p=g.players.find(p=>p.id===id);if(!p)throw Error('선수를 찾을 수 없습니다.');
 if(g.teamId!==ARMY&&p.teamId!==g.teamId)throw Error('소속 선수만 입대를 보낼 수 있습니다.');
 const issue=recruitmentIssue(g,p,ARMY,true);if(issue)throw Error(issue);
 if(!windowOpen(g.day,'kor.1'))throw Error('입대 임대는 K디비전 이적 기간에 접수합니다.');
 if(g.finance?.contracts.some(c=>c.player===id&&c.loan))throw Error('다른 임대 계약 중에는 입대할 수 없습니다.');
 if(p.teamId!=='FREE'&&g.players.filter(x=>x.teamId===p.teamId).length<=16)throw Error('원소속 구단은 최소 16명을 유지해야 합니다.');
 if(g.players.filter(x=>x.teamId===ARMY).length>=50)throw Error('김천 게임상 복무 선수 정원 50명이 찼습니다.');
 const until=nextService(g.day),state={parent:p.teamId,until,served:false,active:true};
 g={...g,recruitment:{...g.recruitment!,military:{...g.recruitment!.military,[id]:state}},players:g.players.map(x=>x.id===id?{...x,teamId:ARMY}:x)};
 g.tactics={...g.tactics,lineup:autoXI(g.players.filter(p=>p.teamId===g.teamId),g.tactics.formation)};
 if(g.registrations){g.registrations={...g.registrations};delete g.registrations[g.teamId];}
 return notify(g,'군 복무 임대',`${p.name} · 이적료 없이 ${until}까지 김천에서 복무합니다. 원소속 구단으로 자동 복귀하며 재입대할 수 없습니다.`);
}
export function settleMilitary(game:Game):Game{
 let g=ensureRecruitment(game),military={...g.recruitment!.military},returns=new Map<string,string>();
 for(const [id,m]of Object.entries(military))if(m.active&&m.until<=g.day){returns.set(id,g.teams.some(t=>t.id===m.parent)?m.parent:'FREE');military[id]={...m,active:false,served:true};}
 if(!returns.size)return g;
 if(!g.teams.some(t=>t.id==='FREE'))g={...g,teams:[...g.teams,{id:'FREE',name:'자유 계약',short:'자유 계약',abbr:'FA',color:'#777777',logo:'',league:g.leagues[0].id,inactive:true}]};
 g={...g,recruitment:{...g.recruitment!,military},players:g.players.map(p=>returns.has(p.id)?{...p,teamId:returns.get(p.id)!}:p)};
 // AI-controlled Sangmu replenishes its inventory by the same one-service rule.
 {const counts=new Map<string,number>();for(const p of g.players)counts.set(p.teamId,(counts.get(p.teamId)||0)+1);const needed=Math.max(0,(g.teamId===ARMY?16:25)-(counts.get(ARMY)||0));let n=0;const candidates=g.players.filter(p=>p.teamId!==g.teamId&&p.teamId!==ARMY&&!p.teamId.startsWith('NT:')&&p.teamId!=='INT-POOL'&&!recruitmentIssue(g,p,ARMY,true)&&!g.finance?.contracts.some(c=>c.player===p.id&&c.loan)).sort((a,b)=>Number(b.pos==='GK')-Number(a.pos==='GK')||b.rating-a.rating);
 let keepers=g.players.filter(p=>p.teamId===ARMY&&p.pos==='GK').length;for(const p of candidates){if(n>=needed)break;if(p.pos==='GK'&&keepers>=2)continue;if((counts.get(p.teamId)||0)<=17)continue;const parent=p.teamId;military[p.id]={parent,until:nextService(g.day),active:true,served:false};g.players=g.players.map(x=>x.id===p.id?{...x,teamId:ARMY}:x);counts.set(parent,counts.get(parent)!-1);if(p.pos==='GK')keepers++;n++;}}
 g={...g,recruitment:{...g.recruitment!,military},registrations:undefined};g.tactics={...g.tactics,lineup:autoXI(g.players.filter(p=>p.teamId===g.teamId),g.tactics.formation)};
 return notify(g,'군 복무 만료',`${returns.size}명이 전역하여 원소속 구단으로 복귀했습니다. 최초 명단에서 원소속이 확인되지 않은 선수는 자유 계약으로 전환됩니다.`);
}
