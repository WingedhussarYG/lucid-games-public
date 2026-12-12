import {facilityFund,useFacilityFund} from './parent-support';
import {periodShare} from './league-payouts';
import {clubPayout} from './club-payout';
import {recordCash,openAccounts} from './accounting';
import {z} from 'zod';
import type {GameState} from './types';
import {club} from './catalog';

export const CATEGORIES={buyout:'선수 바이아웃',loans:'선수 임대료',signing:'선수 계약금',severance:'잔여 보장액 정산',playerSales:'선수 매각 수입',league:'리그 배분금',digital:'디지털 상품 배분금',sponsor:'스폰서 수입',content:'팀 채널 수입',merchandise:'굿즈 판매',membership:'멤버십 수입',events:'팬 행사 수입',match:'경기 콘텐츠 수입',prize:'대회 상금',players:'선수 급여',staff:'스태프 급여',operations:'합숙·원정 운영비',facilities:'시설 유지비',levy:'균형지출 부담금',advertising:'광고·홍보비',stock:'굿즈 제작·배송비',production:'콘텐츠 제작비',fanEvent:'팬 행사 운영비',investment:'시설 투자',playerContract:'선수 계약 정산',staffContract:'스태프 계약 정산',termination:'후원 해지 정산',support:'모기업 자금 지원',dividend:'모기업 배당',legacy:'기존 거래',other:'기타 거래'} as const;
export type Category=keyof typeof CATEGORIES;
export const SPONSOR_KINDS={main:'메인·유니폼 후원',equipment:'PC·주변기기 후원',connectivity:'통신·부트캠프 후원',content:'방송·콘텐츠 후원',academy:'아카데미 후원'} as const;
export type SponsorKind=keyof typeof SPONSOR_KINDS;
export const SPONSOR_OFFERS=[
 {id:'orbit',brand:'ORBIT GEAR',kind:'main',weekly:85000,weeks:52,brandMin:0,content:0},
 {id:'vela',brand:'VELA MOBILE',kind:'main',weekly:85000,weeks:26,brandMin:0,content:0},
 {id:'northcore',brand:'NORTHCORE',kind:'main',weekly:105000,weeks:52,brandMin:65,content:0},
 {id:'forge',brand:'FORGE SYSTEMS',kind:'equipment',weekly:18000,weeks:26,brandMin:0,content:0},
 {id:'prism',brand:'PRISM INPUT',kind:'equipment',weekly:26000,weeks:52,brandMin:65,content:0},
 {id:'link',brand:'LINKWAVE',kind:'connectivity',weekly:14000,weeks:26,brandMin:0,content:0},
 {id:'nova',brand:'NOVA FIBRE',kind:'connectivity',weekly:22000,weeks:52,brandMin:65,content:0},
 {id:'pulse',brand:'PULSE STREAM',kind:'content',weekly:22000,weeks:26,brandMin:0,content:10000},
 {id:'frame',brand:'FRAME LIVE',kind:'content',weekly:34000,weeks:52,brandMin:65,content:20000},
 {id:'seed',brand:'SEED LAB',kind:'academy',weekly:12000,weeks:26,brandMin:0,content:0},
 {id:'next',brand:'NEXTGEN CAMPUS',kind:'academy',weekly:18000,weeks:52,brandMin:65,content:0},
] as const;
export type Marketing={advertising:number;merchandise:number;content:number;events:number;membershipPrice:number;reach:'domestic'|'global'};
export type SponsorContract={id:string;brand:string;kind:SponsorKind;weekly:number;start:number;end:number;plannedEnd:number;startDate:string;endDate:string;status:'active'|'expired'|'cancelled';content:number;legacy?:boolean};
export type FinanceEntry={date:string;category:Category;label:string;amount:number};
export type FinanceMonth={month:string;opening:number;closing:number;categories:Partial<Record<Category,number>>};
export type WeeklyReport={id:number;from:string;to:string;opening:number;closing:number;categories:Partial<Record<Category,number>>;fansBefore:number;fansAfter:number;brand:number;matches:number;wins:number;paused:boolean;sponsorShortfall:number;members:number;units:number};
export type ClubFinance={version:1;brand:number;marketing:Marketing;contracts:SponsorContract[];entries:FinanceEntry[];months:FinanceMonth[];reports:WeeklyReport[];notices:{date:string;text:string}[];lastProcessed:number;lastSettlement:number;periodFrom:string;periodOpening:number;periodCategories:Partial<Record<Category,number>>;periodFans:number;lastBoardMonth:string;started:string};
const finite=z.number().finite(),amount=finite.min(0).max(1e12),short=z.string().max(300),date=z.string().regex(/^\d{4}-\d{2}-\d{2}$/);
const category=z.enum(Object.keys(CATEGORIES) as [Category,...Category[]]);
const categories=z.record(category,finite);
export const marketingSchema=z.object({advertising:finite.int().min(0).max(100000),merchandise:finite.int().min(0).max(150000),content:finite.int().min(0).max(100000),events:finite.int().min(0).max(75000),membershipPrice:finite.int().min(2).max(30),reach:z.enum(['domestic','global'])});
const contractSchema=z.object({id:short,brand:short,kind:z.enum(['main','equipment','connectivity','content','academy']),weekly:amount,start:finite,end:finite,plannedEnd:finite,startDate:date,endDate:date,status:z.enum(['active','expired','cancelled']),content:amount,legacy:z.boolean().optional()});
export const financeSchema=z.object({version:z.literal(1),brand:finite.min(0).max(100),marketing:marketingSchema,contracts:z.array(contractSchema).max(200),entries:z.array(z.object({date,category,label:short,amount:finite})).max(2400),months:z.array(z.object({month:z.string().regex(/^\d{4}-\d{2}$/),opening:finite,closing:finite,categories})).max(60),reports:z.array(z.object({id:finite,from:date,to:date,opening:finite,closing:finite,categories,fansBefore:amount,fansAfter:amount,brand:finite,matches:amount,wins:amount,paused:z.boolean(),sponsorShortfall:amount,members:amount,units:amount})).max(104),notices:z.array(z.object({date,text:short})).max(100),lastProcessed:finite,lastSettlement:finite,periodFrom:date,periodOpening:finite,periodCategories:categories,periodFans:amount,lastBoardMonth:short,started:date});
const bounded=(n:number,min:number,max:number)=>Math.max(min,Math.min(max,n));
export const financeDay=(s:GameState)=>(s.year-2026)*365+s.day;
export const financeDate=(s:Pick<GameState,'year'|'day'>)=>new Date(Date.UTC(s.year,0,1+s.day)).toISOString().slice(0,10);
function endDate(s:GameState,days:number){return new Date(Date.UTC(s.year,0,1+s.day+days)).toISOString().slice(0,10);}
function addCategory(t:Partial<Record<Category,number>>,cat:Category,n:number){t[cat]=(t[cat]||0)+n;}
export function ensureFinance(s:GameState):ClubFinance{
 if(s.finance)return s.finance;
 const tick=financeDay(s),today=financeDate(s);
 const f:ClubFinance={version:1,brand:bounded(s.fame,0,100),marketing:{advertising:0,merchandise:0,content:0,events:0,membershipPrice:8,reach:'domestic'},contracts:[],entries:[],months:[],reports:[],notices:[],lastProcessed:tick-1,lastSettlement:tick,periodFrom:today,periodOpening:s.cash,periodCategories:{},periodFans:s.fans,lastBoardMonth:'',started:today};
 s.finance=f;
 // Copy the surviving legacy ledger without applying any historical cash twice.
 f.entries=s.transactions.map(t=>({date:financeDate({year:t.year??s.year,day:t.day}),category:'legacy' as const,label:t.label,amount:t.amount}));
 if(s.sponsor){const remaining=Math.max(1,365-s.day);f.contracts.push({id:'legacy:'+s.sponsor,brand:s.sponsor,kind:'main',weekly:85000,start:tick,end:tick+remaining,plannedEnd:tick+remaining,startDate:today,endDate:endDate(s,remaining),status:'active',content:0,legacy:true});f.notices.push({date:today,text:'기존 후원은 주당 $85,000 조건으로 시즌 말까지 유지됩니다.'});}
 return f;
}
export function financeNotice(s:GameState,text:string){const f=ensureFinance(s);f.notices.unshift({date:financeDate(s),text});f.notices=f.notices.slice(0,100);}
export function postMoney(s:GameState,value:number,label:string,category:Category='other'){
 if(!Number.isFinite(value))throw Error('유효한 금액을 입력하세요.');
 const f=ensureFinance(s),n=Math.round(value);if(!n)return;const map:Record<string,string>={buyout:'playerPurchases',league:'central',investment:'facilities',support:'capital',levy:'tax',facilities:'maintenance',operations:'travel',advertising:'marketing',match:'content',staffContract:/해임|해지/.test(label)?'severance':'signing',playerContract:'playerPurchases',termination:'contracts',fanEvent:'events'};recordCash(s,n,map[category]||category,label,false);
 const opening=s.cash;if(!s.sandbox)s.cash+=n;
 s.transactions.unshift({day:s.day,year:s.year,amount:n,label,category});s.transactions=s.transactions.slice(0,150);
 const date=financeDate(s);f.entries.unshift({date,category,label,amount:n});f.entries=f.entries.slice(0,2400);addCategory(f.periodCategories,category,n);
 let month=f.months.find(m=>m.month===date.slice(0,7));if(!month){month={month:date.slice(0,7),opening,closing:s.cash,categories:{}};f.months.unshift(month);f.months=f.months.slice(0,60);}addCategory(month.categories,category,n);month.closing=s.cash;
}
const owner=(s:GameState)=>{if(s.mode!=='owner')throw Error('경영 방침은 구단주만 변경합니다.');};
export function sponsorFee(s:GameState,c:SponsorContract){return c.status==='active'?Math.round(c.weekly*Math.max(0,c.end-financeDay(s))/7*.12):0;}
export function sponsorQuote(s:GameState,id:string){const f=ensureFinance(s),offer=SPONSOR_OFFERS.find(o=>o.id===id);if(!offer)throw Error('후원 제안을 다시 선택하세요.');const current=f.contracts.find(c=>c.kind===offer.kind&&c.status==='active'&&c.end>financeDay(s));return {offer,current,fee:current?sponsorFee(s,current):0,weekly:Math.round(offer.weekly*(s.staff.some(p=>p.team===s.club&&p.job==='단장')?1.05:1))};}
export function signSponsor(s:GameState,id:string,board=false){
 if(!board)owner(s);const q=sponsorQuote(s,id),f=ensureFinance(s),tick=financeDay(s);
 if(f.brand<q.offer.brandMin)throw Error('이 제안은 브랜드 인지도 65 이상이 필요합니다.');
 if(q.current?.brand===q.offer.brand)throw Error('이미 계약 중인 후원사입니다.');
 if(!s.sandbox&&s.cash<q.fee)throw Error('기존 후원 해지 정산금이 부족합니다.');
 if(q.current){postMoney(s,-q.fee,q.current.brand+' · 후원 해지 정산','termination');q.current.end=tick;q.current.endDate=financeDate(s);q.current.status='cancelled';}
 const days=q.offer.weeks*7;f.contracts.push({id:`${id}:${tick}:${f.contracts.length}`,brand:q.offer.brand,kind:q.offer.kind,weekly:q.weekly,start:tick,end:tick+days,plannedEnd:tick+days,startDate:financeDate(s),endDate:endDate(s,days),status:'active',content:q.offer.content});
 f.contracts=f.contracts.filter(c=>c.status==='active'||c.end>f.lastSettlement||c.end>tick-365).slice(-200);
 if(q.offer.kind==='main')s.sponsor=q.offer.brand;
 financeNotice(s,`${q.offer.brand} · ${SPONSOR_KINDS[q.offer.kind]} 계약 체결`);
}
export function cancelSponsor(s:GameState,id:string){owner(s);const f=ensureFinance(s),c=f.contracts.find(x=>x.id===id&&x.status==='active');if(!c)throw Error('유효한 후원 계약을 선택하세요.');const fee=sponsorFee(s,c);if(!s.sandbox&&s.cash<fee)throw Error('기존 후원 해지 정산금이 부족합니다.');postMoney(s,-fee,c.brand+' · 후원 해지 정산','termination');c.end=financeDay(s);c.endDate=financeDate(s);c.status='cancelled';if(c.kind==='main')s.sponsor=null;financeNotice(s,c.brand+' · 후원 계약 해지');}
export function setMarketing(s:GameState,plan:Marketing){owner(s);const parsed=marketingSchema.safeParse(plan);if(!parsed.success)throw Error('마케팅 예산과 멤버십 가격의 범위를 확인하세요.');ensureFinance(s).marketing=parsed.data;financeNotice(s,'마케팅 계획을 저장했습니다. 다음 주간 정산부터 적용됩니다.');}
export const marketingCost=(m:Marketing)=>m.advertising+m.merchandise+m.content+m.events;
export function weeklyForecast(s:GameState,plan=ensureFinance(s).marketing){
 const f=ensureFinance(s),has=(job:string)=>s.staff.some(p=>p.team===s.club&&p.job===job);
 const players=Math.round(s.players.filter(p=>p.team===s.club).reduce((a,p)=>a+p.salary,0)/52),staff=Math.round(s.staff.filter(p=>p.team===s.club).reduce((a,p)=>a+p.salary,0)/52);
 const annual=(players+staff)*52,limit=club(s.club)?.league==='LXK'?4500000:3000000;
 const operations=has('운영 책임자')?28000:has('팀 매니저')?30000:35000,facilities=Object.values(s.facilities).reduce((a,b)=>a+b,0)*1500,levy=Math.round(Math.max(0,annual-limit)*.2/52);
 const spend=marketingCost(plan),reach=plan.reach==='global'?(f.brand>=65?1.3:.75):1,quality=has('마케팅·콘텐츠')?1.15:1;
 const members=Math.floor(s.fans*.008*Math.max(.35,1-(plan.membershipPrice-8)*.025)),units=Math.floor(Math.min(plan.merchandise/12,s.fans*.018*(.65+f.brand/100)*reach*quality));
 const sponsor=f.contracts.filter(c=>c.status==='active'&&c.end>financeDay(s)).reduce((a,c)=>a+c.weekly*(plan.content<c.content?.75:1),0);
 const distribution=clubPayout(s),week=Math.floor(financeDay(s)/7)%52;
 const income={league:periodShare(distribution.annualMedia,week,52),digital:periodShare(distribution.annualDigital,week,52),sponsor:Math.round(sponsor),content:Math.round(Math.min(plan.content*.9,s.fans*.5)*reach*quality),merchandise:Math.round(s.fans*.5+units*22),membership:Math.round(members*plan.membershipPrice*12/52),events:Math.round(Math.min(plan.events/12,s.fans*.007)*18*quality)};
 const expenses={players,staff,operations,facilities,levy,advertising:plan.advertising,stock:plan.merchandise,production:plan.content,fanEvent:plan.events};
 const revenue=Object.values(income).reduce((a,b)=>a+b,0),cost=Object.values(expenses).reduce((a,b)=>a+b,0);
 return {income,expenses,revenue,cost,profit:revenue-cost,essential:players+staff+operations+facilities+levy,spend,members,units};
}
export function financeTotals(categories:Partial<Record<Category,number>>){
 let revenue=0,expense=0,investment=0,capital=0,net=0,trading=0;
 for(const [key,n] of Object.entries(categories)){net+=n||0;if(key==='support'||key==='dividend'){capital+=n||0;continue;}if(key==='investment'){investment-=n||0;continue;}if(['buyout','loans','playerSales','playerContract'].includes(key)){trading+=n||0;continue;}if(key==='legacy')continue;if((n||0)>0)revenue+=n||0;else expense-=n||0;}
 return {revenue,expense,profit:revenue-expense,investment,capital,trading,net};
}
function boardReview(s:GameState){const f=ensureFinance(s),month=financeDate(s).slice(0,7);if(s.mode!=='manager'||f.lastBoardMonth===month)return;f.lastBoardMonth=month;
 for(const id of ['orbit','forge','link','pulse','seed']){const offer=SPONSOR_OFFERS.find(o=>o.id===id)!;if(!f.contracts.some(c=>c.kind===offer.kind&&c.status==='active'&&c.end>financeDay(s)))signSponsor(s,id,true);}
 const affordable=s.sandbox||s.cash>weeklyForecast(s).essential*4;
 f.marketing={advertising:affordable?5000:0,merchandise:affordable?15000:0,content:affordable?10000:0,events:affordable?3000:0,membershipPrice:8,reach:f.brand>=65?'global':'domestic'};
 financeNotice(s,'AI 구단주가 후원 계약과 마케팅 예산을 검토했습니다.');
}
export function dailyFinance(s:GameState){
 const f=ensureFinance(s),tick=financeDay(s);if(f.lastProcessed>=tick)return;f.lastProcessed=tick;boardReview(s);
 if(tick+1-f.lastSettlement<7)return;
 const expected=weeklyForecast(s),paused=!s.sandbox&&s.cash<expected.essential+expected.spend;
 const plan=paused?{...f.marketing,advertising:0,merchandise:0,content:0,events:0}:f.marketing;
 const q=weeklyForecast(s,plan);let sponsor=0,shortfall=0;
 for(const c of f.contracts){const overlap=Math.max(0,Math.min(c.end,tick+1)-Math.max(c.start,f.lastSettlement));if(!overlap)continue;const due=c.weekly*overlap/7,cut=plan.content<c.content?due*.25:0;sponsor+=due-cut;shortfall+=cut;}
 q.income.sponsor=Math.round(sponsor);
 for(const [k,n] of Object.entries(q.income))postMoney(s,n,CATEGORIES[k as Category],k as Category);
 for(const [k,n] of Object.entries(q.expenses))postMoney(s,-n,CATEGORIES[k as Category],k as Category);
 const quality=s.staff.some(p=>p.team===s.club&&p.job==='마케팅·콘텐츠')?1.15:1;
 const gain=Math.round((Math.sqrt(plan.advertising)*1.5+Math.sqrt(plan.content)+Math.sqrt(plan.events)*2)*quality);
 s.fans=Math.max(1000,s.fans+gain);f.brand=bounded(f.brand+(plan.advertising+plan.content+plan.events>0?Math.min(.75,(plan.advertising+plan.content+plan.events)/60000)*quality:-.08),0,100);
 const matches=s.fixtures.filter(x=>x.result&&[x.home,x.away].includes(s.club)&&(s.year-2026)*365+x.day>=f.lastSettlement&&(s.year-2026)*365+x.day<=tick);
 f.reports.unshift({id:tick+1,from:f.periodFrom,to:financeDate(s),opening:f.periodOpening,closing:s.cash,categories:{...f.periodCategories},fansBefore:f.periodFans,fansAfter:s.fans,brand:f.brand,matches:matches.length,wins:matches.filter(x=>x.result?.winner===s.club).length,paused,sponsorShortfall:Math.round(shortfall),members:q.members,units:q.units});f.reports=f.reports.slice(0,104);
 f.lastSettlement=tick+1;f.periodFrom=endDate(s,1);f.periodOpening=s.cash;f.periodCategories={};f.periodFans=s.fans;
 for(const c of f.contracts)if(c.status==='active'&&c.end<=tick+1){c.status='expired';financeNotice(s,c.brand+' · 후원 계약 만료');}
 s.sponsor=f.contracts.find(c=>c.kind==='main'&&c.status==='active')?.brand||null;
 if(paused)financeNotice(s,'운영 예산이 부족해 이번 주 마케팅 집행을 중단했습니다.');
}
export function upgradeFacility(s:GameState,key:keyof GameState['facilities']){if(!Object.hasOwn(s.facilities,key))throw Error('시설을 선택하세요.');const level=s.facilities[key],cost=350000*level;if(level>=5)throw Error('이미 최대 레벨입니다.');if(!s.sandbox&&s.cash+facilityFund(s,key)<cost)throw Error('투자 예산이 부족합니다.');useFacilityFund(s,key,cost);postMoney(s,-cost,'시설 확장','investment');s.facilities[key]++;financeNotice(s,'시설 확장을 완료했습니다.');}
