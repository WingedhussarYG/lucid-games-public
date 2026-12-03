import {normalizeGenerated} from './people-policy';
import {chargeRedesign} from './office-adapter';
import {recordDisposal} from './financial-fairplay';
import {ARMY} from './recruitment-policy';
import {type Game,type Player,type Team,myTeam,mySquad,notify,role} from './game';
import {checkFounding,shuffled,type TeamDesign} from './team-design';
import {youthPlayer} from './player-lifecycle';
import {autoRegistration,eligibleXI} from './registration';
import {ensureTournamentLists} from './tournament-registration';
import {initializeAfdBudget} from './afd-budget';

function freeTeam(g:Game){if(!g.teams.some(t=>t.id==='FREE'))g.teams.push({id:'FREE',name:'자유 계약',short:'자유 계약',abbr:'FA',color:'#777777',logo:'',league:g.leagues[0].id,inactive:true});}
function reselect(g:Game,founding=false){g.registrations={...g.registrations,[g.teamId]:autoRegistration(g)};if(g.world){if(founding)g.world.tournamentLists={};else for(const list of Object.values(g.world.tournamentLists||{})){const allowed=new Set(g.players.filter(p=>p.teamId===list.team).map(p=>p.id));list.listA=list.listA.filter(id=>allowed.has(id));list.listB=list.listB.filter(id=>allowed.has(id));}ensureTournamentLists(g);}g.tactics.lineup=eligibleXI(g);if(g.tactics.lineup.length!==11)throw Error('방출 후에도 등록 규정을 충족하는 출전 가능 선수 11명을 유지해야 합니다.');}
export function foundClub(g:Game,raw:TeamDesign):Game{
 g=structuredClone(g);const design=checkFounding(g.career?.mode??'',raw),t=myTeam(g),slotName=t.name;
 const local=mySquad(g).filter(p=>!p.generated),nation=local.map(p=>p.nation).sort((a,b)=>local.filter(p=>p.nation===b).length-local.filter(p=>p.nation===a).length)[0]||'ENG';
 const rnd=()=>{g.seed=(Math.imul(g.seed,1664525)+1013904223)>>>0;return g.seed/4294967296;};
 const pool=shuffled(g.players.filter(p=>!p.generated&&!p.teamId.startsWith('NT:')&&p.teamId!=='INT-POOL'&&p.teamId!=='FREE'),rnd);
 const leaguePool=pool.filter(p=>g.teams.find(t=>t.id===p.teamId)?.league===t.league);const candidates=[...leaguePool,...pool.filter(p=>!leaguePool.includes(p))];
 const positions=['GK','CB','CB','LB','RB','DM','CM','AM','LW','RW','ST','GK','ST'];
 const real:Player[]=[];for(const pos of positions){const p=candidates.find(p=>!real.includes(p)&&role(p.pos)===role(pos));if(!p)throw Error('창단에 필요한 현역 선수 자료가 부족합니다.');real.push(p);}
 const generated=positions.map((pos,i)=>{const p=youthPlayer(g,t.id,g.year,50000+i);return normalizeGenerated({...p,id:`found:${g.id}:${i}`,pos,positions:[pos],nation,age:20+i%6,dob:`${g.year-(20+i%6)}-01-01`,name:p.name,number:i+14,rating:58+Math.floor(rnd()*18),potential:80+Math.floor(rnd()*16),wage:1500+Math.floor(rnd()*2500),sharpness:85},'football',g.year);});
 const moved=new Set(real.map(p=>p.id));freeTeam(g);
 const additions:Player[]=[];for(const [i,p]of real.entries()){const from=p.teamId;if(from!==t.id){const q=youthPlayer(g,from,g.year,51000+i);additions.push(normalizeGenerated({...q,id:`found-replace:${g.id}:${i}`,pos:p.pos,positions:p.positions,nation:p.nation,rating:Math.max(50,p.rating-8),potential:Math.max(75,p.rating),age:21,dob:`${g.year-21}-01-01`},'football',g.year));}}
 for(const p of g.players){if(p.teamId===t.id&&!moved.has(p.id)){p.teamId='FREE';p.wage=0;}if(moved.has(p.id)){p.teamId=t.id;p.injury=0;p.fitness=100;p.sharpness=85;p.goals=0;p.apps=0;}}
 g.players.push(...generated,...additions);t.foundation={design,year:g.year,slotName,real:13,generated:13};t.name=design.name;t.short=design.name;t.abbr=design.short;t.color=design.primary;t.logo='';
 g.leagues=g.leagues.map(l=>({...l,teams:l.teams.map(x=>x.id===t.id?{...t}:x)}));
 if(g.finance)g.finance.contracts=g.finance.contracts.filter(c=>c.club!==t.id&&!moved.has(c.player));
 if(g.business)g.business.links=g.business.links.filter(a=>a.a!==t.id&&a.b!==t.id);
 if(g.records)delete g.records.teams[t.id];g.wageLimit=Math.max(g.wageLimit,mySquad(g).reduce((n,p)=>n+p.wage,0)*1.5);
 g=initializeAfdBudget({...g,afdBudget:undefined});reselect(g,true);
 return notify(g,'새 구단 창단',`${design.name} 창단 · 현역 13명 / 생성 13명. ${slotName}의 리그 참가 자리에서 시작합니다.`);
}
export function redesignClub(g:Game,raw:TeamDesign):Game{g=structuredClone(g);if(g.match||g.career?.national?.match)throw Error('경기를 확정한 뒤 변경하세요.');const design=checkFounding(g.career?.mode??'',raw);const t=myTeam(g);if(!t.foundation)throw Error('직접 창단한 팀만 디자인할 수 있습니다.');chargeRedesign(g);t.foundation.design=design;t.name=design.name;t.short=design.name;t.abbr=design.short;t.color=design.primary;g.leagues=g.leagues.map(l=>({...l,teams:l.teams.map(x=>x.id===t.id?{...t}:x)}));return g;}
export function releasePlayer(g:Game,id:string):Game{g=structuredClone(g);
 if(g.match||g.career?.national?.match)throw Error('진행 중인 경기를 확정하세요.');if(g.career?.clubJob===null)throw Error('소속 구단이 없습니다.');
 const p=mySquad(g).find(p=>p.id===id);if(!p)throw Error('내 구단 선수를 선택하세요.');
 if(g.teamId===ARMY||g.recruitment?.military[id]?.active)throw Error('군 복무 선수는 판매·방출할 수 없습니다. 전역 시 자동 복귀합니다.');
 if(g.finance?.contracts.some(c=>c.player===id&&c.loan))throw Error('임대 선수는 원소속 구단 소유이므로 방출할 수 없습니다.');
 const remaining=mySquad(g).filter(p=>p.id!==id);if(remaining.length<16||!remaining.some(p=>role(p.pos)==='GK'&&!p.injury))throw Error('최소 16명과 출전 가능한 골키퍼 1명을 유지하세요.');
 g=recordDisposal(g,p,0);freeTeam(g);p.teamId='FREE';p.wage=0;p.individualTraining=undefined;
 if(g.finance)g.finance.contracts=g.finance.contracts.filter(c=>c.player!==id);
 if(g.afdBudget)g.afdBudget.designated[g.teamId]=(g.afdBudget.designated[g.teamId]||[]).filter(x=>x!==id);
 g.tactics.instructions&&delete g.tactics.instructions[id];g.transfers.unshift({player:p.name,from:g.teamId,to:'FREE',fee:0,day:g.day});reselect(g);
 return notify(g,'무보상 방출',`${p.name}의 계약을 종료했습니다. 보상 선수·이적료·해지 보상금은 없습니다.`);
}
