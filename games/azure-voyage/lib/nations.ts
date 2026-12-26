import {strategyOf} from './grand-strategy-state.ts';
import {strategicSovereign,strategicController,strategyEntryRestriction,strategyTariffModifier} from './grand-strategy-effects.ts';
import {operatingInvestment,operatingInvestmentScale} from './economy-progress.ts';
import {occupationAt,occupationEntryBlock} from './occupation-control.ts';
import {investmentLeader} from './national-investment.ts';
import {nationalCapitals} from './court-data.ts';
import {investmentLevel} from './investment-rules.ts';
import {isExecutionPort} from './special-ports.ts';
import {colonialHubs} from './territory-data.ts';
import {investmentTariffDiscount} from './investment-rules.ts';
import {aboardPeople,fleetLeader} from './personnel.ts';
import {z} from 'zod';
import {ports} from './world.ts';
import type {Game} from './game.ts';
import {nationBonus} from './national-bonuses.ts';
export {nationBonus,nationalBonuses,nationalEffectText,nationalMasteryUnlocked} from './national-bonuses.ts';

export const nationIds=['독립','베네치아','프랑스','스페인','포르투갈','잉글랜드','네덜란드','오스만','중국','일본','한국','해적'] as const;
export type PlayableNation=typeof nationIds[number];
export const diplomaticNationIds=[...nationIds,'집행 전단'] as const;
export type Nation=typeof diplomaticNationIds[number];
export const sovereigns=nationIds.filter(n=>n!=='독립');
export const reputationNations=[...nationIds.filter(n=>n!=='독립'),'집행 전단'] as const;
export const competitors=nationIds.filter(n=>n!=='독립'&&n!=='해적');
export const WEEK_MS=7*86400000,PROTECTION_MS=86400000,PROTECTION_CHARGES=10;
export const repTiers=[{name:'주적',min:-10000},{name:'매우적대적',min:-9000},{name:'적대적',min:-6000},{name:'약간적대적',min:-3000},{name:'중립적',min:-999},{name:'약간우호적',min:1000},{name:'우호적',min:3000},{name:'매우우호적',min:6000},{name:'동맹',min:9000}];
// Neutral spans -999..999. A homeland's protected floor is 0.
export function reputationTier(value:number){return Math.max(0,repTiers.findLastIndex(t=>value>=t.min));}
export const reputation=(s:Pick<Game,'reputations'>,n:Nation)=>n==='독립'?0:s.reputations[n]??0;
export const tierFor=(s:Pick<Game,'reputations'>,n:Nation)=>reputationTier(reputation(s,n));
// An early-modern game snapshot centred on c.1700, with Nassau's 1706–18 pirate era.
// Modern names identify locations, not modern sovereignty. Unlisted places are free ports.
const territoryNames:Partial<Record<Nation,string>>={
 '베네치아':'베네치아,코르푸,자다르',
 '프랑스':'파리,보르도,마르세유,몽펠리에·세트,낭트,생말로,칼레,퀘벡,포르토프랭스,카옌,푸두체리,생드니',
 '스페인':'마드리드,세비야,라스팔마스,카디스,말라가,발렌시아,바르셀로나,히혼,라코루냐,빌바오,팔마,세우타,나폴리,시라쿠사,팔레르모,칼리아리,사사리·포르토토레스,앤트워프,베라크루스,메리다·프로그레소,아카풀코,마사틀란,아바나,산티아고데쿠바,산토도밍고,산후안,카라카스·라과이라,마라카이보,포를라마르,카르타헤나,포르토벨로,파나마시티,콜론,부에노스아이레스,발파라이소,코피아포·칼데라,리마·카야오,툼베스,과야킬,트루히요,푸에르토케찰,마닐라,세부,하갓냐',
 '포르투갈':'리스본,푼샬,포르투,파루,폰타델가다,프라이아,상투메,루안다,벵겔라,소팔라,모잠비크섬,켈리마느,비사우,디우,고아,마카오,벨렝,페르남부쿠·헤시피,바이아·사우바도르,리우데자네이루,산투스',
 '잉글랜드':'런던,플리머스,브리스틀,도버,더블린,보스턴,뉴욕,찰스턴,코하셋,세인트존스,킹스턴,포트로열,뭄바이,첸나이,콜카타',
 '네덜란드':'암스테르담,흐로닝언,덴헬더,케이프타운,상조르즈다미나,콜롬보,갈레,코치,말라카,자카르타,암본,테르나테,마카사르,반다네이라,쿠팡,윌렘스타트,파라마리보',
 '오스만':'이스탄불,트라브존,안탈리아,아테네·피레아스,테살로니키,이라클리오,로도스,파마구스타,알렉산드리아,카이로,수에즈,포트사이드,알제,튀니스,트리폴리,벵가지,베이루트,야파,지다,바스라,바그다드,바르나,오데사',
 '집행 전단':'집행 전단 임시 주둔 기지',
 '중국':'난징,우한,광저우,취안저우,장저우,푸저우,닝보,항저우,상하이,덩저우·펑라이,톈진,베이징,롄윈강,시안,충칭,단수이,안핑',
 '일본':'나가사키,사카이,도쿄·에도,가고시마,하카타,시모노세키,다테·센다이,하코다테',
 '한국':'제주,동래·부산,서울·한양,인천·제물포,목포,여수,포항,원산',
 '해적':'나소,해랑도',
};
export {colonialHubs} from './territory-data.ts';

export const europeanPowers:Nation[]=['베네치아','프랑스','스페인','포르투갈','잉글랜드','네덜란드'];
const territories=new Map<string,Nation>();
for(const [nation,names] of Object.entries(territoryNames))for(const name of names.split(',')){
 const p=ports.find(p=>p.name===name&&!p.retired);if(!p)continue;
 if(!europeanPowers.includes(nation as Nation)||p.region==='유럽')territories.set(name,nation as Nation);
}
for(const [nation,names] of Object.entries(colonialHubs))for(const name of names)territories.set(name,nation as Nation);
// Explicit balance overrides take precedence over the historical snapshot.
territories.set('앤트워프','네덜란드');
for(const name of ['칼리아리','팔레르모','시라쿠사','수에즈','지다','하코다테'])territories.delete(name);
export const portNation=(id:number,s?:Pick<Game,'sandbox'|'occupations'> & Partial<Pick<Game,'grandStrategy'>>,now=Date.now()):Nation=>{const g=s?strategyOf(s):null,owner=s?strategicSovereign(s,id):undefined;if(g&&owner)return (g.nations.find(n=>n.id===owner)?.legacy??'독립') as Nation;return (s?occupationAt(s,id,now)?.nation as Nation:undefined)??(ports[id]?.retired?'독립':territories.get(ports[id]?.name)??'독립');};
export const nationColors:Record<Nation,string>={'집행 전단':'#00e4c8','독립':'#ffffff','베네치아':'#d2ab46','네덜란드':'#ff901c','프랑스':'#1739a0','포르투갈':'#b46de3','중국':'#ffe24a','스페인':'#ec414b','일본':'#72ccff','해적':'#111111','한국':'#414750','잉글랜드':'#ff8fc6','오스만':'#135e36'};
export const portLabelColor=(id:number,s?:Pick<Game,'sandbox'|'occupations'> & Partial<Pick<Game,'grandStrategy'>>)=>nationColors[portNation(id,s)];
export const portLabelOutline=(id:number,s?:Pick<Game,'sandbox'|'occupations'> & Partial<Pick<Game,'grandStrategy'>>)=>['프랑스','해적','한국','오스만'].includes(portNation(id,s))?'#eaf0e3':'#122832';
export const territoryLabel=(id:number,s?:Pick<Game,'sandbox'|'occupations'> & Partial<Pick<Game,'grandStrategy'>>)=>s&&strategicSovereign(s,id)?`${strategicSovereign(s,id)} 영지`:portNation(id,s)==='독립'?'중립 자유항':`${portNation(id,s)} 영지`;
export function controllingNation(s:Game,id=s.port,now=Date.now()):Nation{const g=strategyOf(s);if(g)return (g.nations.find(n=>n.id===strategicController(s,id))?.legacy??'독립') as Nation;const n=portNation(id,s,now);return n!=='독립'?n:investmentLeader(s,id,now)?.nation??'독립';}
export const facilitiesBlocked=(s:Game,id=s.port)=>!!strategyEntryRestriction(s,id)||!!occupationAt(s,id)?.rebellionAt||controllingNation(s,id)!=='독립'&&tierFor(s,controllingNation(s,id))<=3;
export function entryRestriction(s:Game,id:number,now=Date.now()){const strategic=strategyEntryRestriction(s,id);if(strategic)return strategic;const cooldown=occupationEntryBlock(s,id,now);if(cooldown)return cooldown;const n=controllingNation(s,id,now);return n!=='독립'&&tierFor(s,n)<=1?`${n} 평판이 매우적대적 이하라 입항할 수 없습니다.`:'';}
export function facilityRestriction(s:Game,facility:string,id=s.port,now=Date.now()){const strategic=strategyEntryRestriction(s,id);if(strategic)return strategic;if(occupationAt(s,id,now)?.rebellionAt)return '반란으로 시설 이용이 중단되었습니다. 해안 공격으로 진압하세요.';if(occupationEntryBlock(s,id,now))return occupationEntryBlock(s,id,now);const n=controllingNation(s,id,now),t=tierFor(s,n);if(n==='독립'||t>=4)return '';if(facility==='office'&&ports[id].name===nationalCapitals[n]&&t>=2)return '';if(facility==='dock'&&t===3)return '';return `${n} ${repTiers[t].name} 평판: ${t===3?'출항소 보급과 해당 국가 중심도시 공관만':'해당 국가 중심도시 공관만'} 이용할 수 있습니다.`;}

export function changeReputation(s:Game,n:Nation,delta:number,reason:string,ownAttack=false){
 if(n==='독립'||!delta)return 0;if(n==='집행 전단'&&!/의뢰|행정|일손|영지 항만 투자|강적 토벌 협력/.test(reason))return 0;
 const before=reputation(s,n);let after=Math.max(-10000,Math.min(10000,before+Math.trunc(delta)));
 if(delta<0&&s.nationality===n&&!ownAttack)after=Math.max(Math.min(0,before),after);
 s.reputations[n]=after;const actual=after-before;
 if(actual){s.repLog=[{nation:n,amount:actual,reason,day:s.day},...s.repLog].slice(0,30);}
 return actual;
}
export function changeNationality(s:Game,n:PlayableNation,now:number){
 if(!nationIds.includes(n))throw Error('선단 국적을 선택하세요.');
 if(n===s.nationality)throw Error('현재 선단 국적입니다.');
 if(!s.sandbox&&s.nationalityChangedAt!==null&&now<s.nationalityChangedAt+WEEK_MS)throw Error('국적 변경 후 현실 시간 7일이 지나야 다시 변경할 수 있습니다.');
 if(s.sandbox){s.nationality=n;s.nationalityChangedAt=null;return;}
 const old=s.nationality;
 // A pre-existing betrayal penalty is preserved; leaving never heals it.
 changeReputation(s,old,-Math.min(1500,Math.max(0,reputation(s,old))),'국적 포기');
 s.nationality=n;s.nationalityChangedAt=now;
 changeReputation(s,n,Math.max(0,Math.min(Math.max(1500,-reputation(s,n)),8999-reputation(s,n))),'국적 선택');
}
export function tariffs(s:Game,id=s.port){
 const n=portNation(id,s),tier=tierFor(s,n),home=n!=='독립'&&n===s.nationality,scale=operatingInvestmentScale(operatingInvestment(s,id)),friendly=Math.max(0,Math.min(4,tier-4))/4;
 const base=home?.10:.30,rep=n==='독립'?0:(home?.05:.20)*friendly;
 const investment=isExecutionPort(id)?0:n==='독립'?.20*scale:home?(base-rep)*scale:.05*scale;
 const hostile=tier<4&&n!=='독립'?(4-tier)*.05:0;
 const bonus=strategyTariffModifier(s,id),rate=Math.max(0,Math.min(.8,Math.round((base-rep-investment+hostile+bonus)*10000)/10000));
 return {nation:n,home,base,rep,investment,bonus,rate};
}
export const serviceCost=(s:Game,amount:number,id=s.port)=>Math.ceil(amount*(1+tariffs(s,id).rate));
// Per 1,000 points. The deeper the enmity, the dearer the way back; the last step stays affordable early on.
export const REPARATION_RATES=[10_000_000,3_000_000,1_500_000,200_000] as const;
export function reparationQuote(s:Game,n:Nation){
 const tier=tierFor(s,n),points=s.sandbox?1:1000,rate=tier>=4?0:s.sandbox?1:REPARATION_RATES[tier],balance=s.reparationFunds[n]?.balance||0;
 // Saved installments retain their full value; old inflation-adjusted rates
 // never override the new fixed tariff.
 return {tier,points,rate,balance,needed:Math.max(0,rate-balance)};
}
export function reparationLocation(s:Game,n:Nation){if(!n||!diplomaticNationIds.includes(n)||n==='독립'||n==='집행 전단')return '이 국가는 배상 협상 대상이 아닙니다.';const t=tierFor(s,n);if(t>=4)return '중립적 이상은 배상금으로 평판을 올릴 수 없습니다.';const own=ports[s.port].name===nationalCapitals[s.nationality],local=ports[s.port].name===nationalCapitals[n];return t<=1?own?'':'자국 중심도시 공관에서 관계 회복을 중재하세요.':local?'':'상대 국가 중심도시 공관에서 배상금을 납부하세요.';}
export function payReparation(s:Game,n:Nation,amount:number){const reason=reparationLocation(s,n);if(reason)throw Error(reason);if(!Number.isSafeInteger(amount)||amount<1||amount>s.gold)throw Error('납부 금액과 보유금을 확인하세요.');s.gold-=amount;const target=tierFor(s,n)<=1?2:4;let money=(s.reparationFunds[n]?.balance||0)+amount,points=0,q=reparationQuote(s,n);while(tierFor(s,n)<target&&money>=q.rate){money-=q.rate;points+=changeReputation(s,n,q.points,'외교 배상금');delete s.reparationFunds[n];q=reparationQuote(s,n);}if(tierFor(s,n)>=target){s.gold+=money;delete s.reparationFunds[n];}else s.reparationFunds[n]={balance:money,rate:q.rate};return `${n} 배상금 ${amount.toLocaleString()} D 납부 · 평판 +${points} · 배당·투자 혜택 없음.`;}
export const admiralLevel=(s:Pick<Game,'admiralXp'>,id:number|null)=>id===null?1:Math.min(50,1+Math.floor(Math.sqrt((s.admiralXp[id]||0)/180)));
export const averageAdmiralLevel=(s:Game)=>s.ownedAdmirals.length?s.ownedAdmirals.reduce((n,id)=>n+admiralLevel(s,id),0)/s.ownedAdmirals.length:1;
export function admiralExperience(s:Game,amount:number,fleetId=s.activeFleet){const f=s.fleets.find(f=>f.id===fleetId);if(!f)return;const leader=fleetLeader(s,fleetId);const total=amount*(100+Math.round(nationBonus(s).xp*100))/100;for(const ref of aboardPeople(s,f.ships)){if(!ref.startsWith('admiral-'))continue;const id=Number(ref.split('-')[1]);s.admiralXp[id]=Math.min(1e9,(s.admiralXp[id]||0)+Math.floor(total*(ref===leader?1:.5)));}}
export function gainExperience(s:Game,amount:number,fleetId=s.activeFleet){s.xp=Math.min(1e9,s.xp+amount);admiralExperience(s,amount,fleetId);}
export const constructionCredit=(s:Game,price:number)=>Math.min(s.scrapCreditDucats,Math.floor(serviceCost(s,price*(1-nationBonus(s).build))*.2));
export const buildPrice=(s:Game,price:number)=>serviceCost(s,price*(1-nationBonus(s).build))-constructionCredit(s,price);
export const protectionRemaining=(s:Game,now:number)=>now>=s.protectionResetAt?PROTECTION_CHARGES:Math.max(0,PROTECTION_CHARGES-s.protectionUsed);
export function refreshDiplomacy(s:Game,now:number){if(!s.diplomacyStartedAt)s.diplomacyStartedAt=now;if(now>=s.protectionResetAt){s.protectionUsed=0;s.protectionResetAt=(Math.floor(now/PROTECTION_MS)+1)*PROTECTION_MS;}}
const money=z.number().int().nonnegative().max(1e9);
export const diplomacyFields={
 nationality:z.enum(nationIds).default('독립'),nationalityChangedAt:z.number().int().nonnegative().nullable().default(null),
 reparationsVersion:z.literal(1).default(1),reparationFunds:z.record(z.object({balance:z.number().int().nonnegative(),rate:z.number().int().nonnegative()})).default({}),
 reputations:z.record(z.enum(diplomaticNationIds.slice(1) as [string,...string[]]),z.number().int().min(-10000).max(10000)).default({}),
 repLog:z.array(z.object({nation:z.enum(diplomaticNationIds),amount:z.number().int(),reason:z.string().max(80),day:money})).max(30).default([]),
 admiralXp:z.record(money).default({}),nationalInvestments:z.record(z.record(z.number().int().min(0).max(Number.MAX_SAFE_INTEGER))).default({}),diplomacyStartedAt:z.number().nonnegative().default(0),
 protectionEnabled:z.boolean().default(false),protectionUsed:z.number().int().min(0).max(PROTECTION_CHARGES).default(0),protectionResetAt:z.number().nonnegative().default(0),
 refusalBlocks:z.record(z.string().max(250),z.number().nonnegative()).default({}),
 lastAmbushAt:z.number().nonnegative().default(0),defeatedContacts:z.array(z.string().max(100)).max(60).default([]),
 questContracts:z.record(z.object({port:z.number().int().nonnegative(),status:z.enum(['accepted','cancelled'])})).default({}),
 guildJob:z.object({port:z.number().int(),kind:z.enum(['trade','sail','hunt']),start:money,goal:money,reward:money}).nullable().default(null),
 tradeVolume:money.default(0),lastGuildAt:z.number().nonnegative().default(0),workRepDay:z.record(money).default({}),
};
