import {z} from 'zod';
const SPORT:string='racing';
export const ACCOUNT_KEYS=['broadcast','central','tickets','hospitality','merchandise','sponsor','prize','content','digital','membership','events','affiliate','players','staff','signing','agents','severance','travel','maintenance','academy','scouting','marketing','stock','production','research','manufacturing','repairs','tax','interest','contracts','playerSales','playerPurchases','loans','facilities','capital','dividend','debt','legacy','reconciliation','other'] as const;
export type Account=typeof ACCOUNT_KEYS[number];
export type CashEntry={id:number;date:string;category:Account;label:string;amount:number};
export type CashMonth={month:string;income:Partial<Record<Account,number>>;expenses:Partial<Record<Account,number>>};
export type CashBook={version:1;team:string;currency:string;sport:string;from:string;opening:number;current:number;sequence:number;entries:CashEntry[];months:CashMonth[];sandbox:boolean};
const n=z.number().finite(),str=z.string().max(500),category=z.enum(ACCOUNT_KEYS),sums=z.record(n.nonnegative());
export const accountsSchema=z.object({version:z.literal(1),team:str,currency:str,sport:str,from:str,opening:n,current:n,sequence:n.int().nonnegative(),sandbox:z.boolean(),entries:z.array(z.object({id:n.int(),date:str,category,label:str,amount:n})).max(1600),months:z.array(z.object({month:str,income:sums,expenses:sums})).max(60)});
export function accountGroup(k:string){return ['capital','dividend','debt'].includes(k)?'funding':['playerSales','playerPurchases','loans'].includes(k)?'trading':k==='facilities'?'investment':['legacy','reconciliation'].includes(k)?'unclassified':'operating';}
/** Old combined postings are retained, never back-filled with invented ratios. */
export function classifyAccount(category:string,label='',amount=0):Account{
 if((ACCOUNT_KEYS as readonly string[]).includes(category))return category as Account;
 const text=category+' '+label;if(/시즌 성과 배당/.test(text))return 'central';if(/엔진.*교체|부품.*제작/.test(text))return 'manufacturing';if(/계약 종료 합의/.test(text))return 'severance';
 if(/모기업.*자본|자본 지원|자본 투입|출자|구단주 투자/.test(text))return 'capital';
 if(/배당/.test(text))return 'dividend';
 if(/차입|대출/.test(text))return 'debt';
 if(/급여·시설|급여\/지원·시설|드라이버·책임자|중계·스폰서|스폰서·운영|사업 수입·제휴 지원/.test(text))return 'legacy';
 if(/상금/.test(text))return 'prize';
 if(/중앙 배분|리그 배분|상업권 배분/.test(text))return 'central';
 if(/중계/.test(text))return SPORT==='racing'||SPORT==='football-us'?'central':'broadcast';
 if(/스폰서|후원/.test(text))return amount>0?'sponsor':'contracts';
 if(/호스피탈리티|시즌권|기업 접대/.test(text))return 'hospitality';
 if(/티켓|입장|관중|경기장 수익/.test(text))return 'tickets';
 if(/상품 원가|제작·유통|굿즈 제작/.test(text))return 'stock';
 if(/상품 판매|유니폼·용품|굿즈 판매/.test(text))return 'merchandise';
 if(/시설 투자|시설 확|시설·브랜드/.test(text))return 'facilities';
 if(/해임|잔여 보장|해지 보상/.test(text))return 'severance';
 if(/에이전트|재판매 배분/.test(text))return 'agents';
 if(/선수 급여|선수 주급|드라이버 급여|연봉 선지급/.test(text))return 'players';
 if(/직원 급여|지도자·의료|스태프 급여|책임자 급여/.test(text))return 'staff';
 if(/직원 채용|계약금|신인 보너스/.test(text))return 'signing';
 if(/포스팅|매각|이적료|완전 영입|드라이버 계약 해지/.test(text))return amount>0?'playerSales':'playerPurchases';
 if(/임대/.test(text))return 'loans';
 if(/사치세|경쟁균형세|세금|부담금/.test(text))return 'tax';
 if(/광고|홍보|브랜드 디자인/.test(text))return 'marketing';
 if(/시설 유지|시설 운영|공장 운영/.test(text))return 'maintenance';
 if(/원정|운송|경기 운영/.test(text))return 'travel';
 if(/육성|아카데미/.test(text))return 'academy';
 if(/스카우트/.test(text))return 'scouting';
 if(/연구|개발/.test(text))return 'research';
 if(/차량 제작|부품 제작|파워유닛/.test(text))return 'manufacturing';
 if(/정비|수리/.test(text))return 'repairs';
 if(/제휴/.test(text))return 'affiliate';
 if(/콘텐츠/.test(text))return amount>0?'content':'production';
 return 'legacy';
}
export function cashContext(g:any){const team=g.club||g.career?.clubJob||g.teamId,day=typeof g.day==='string'?g.day:new Date(Date.UTC(g.year,0,g.day+1)).toISOString().slice(0,10);return {team,day,balance:SPORT==='football'?g.balance:SPORT==='esports'?g.cash:g.teams.find((t:any)=>t.id===team)?.budget||0,currency:SPORT==='football'?'EUR':'USD',sandbox:!!(g.sandbox||g.career?.sandbox)};}
function append(b:CashBook,date:string,category:Account,label:string,amount:number){
 if(!Number.isFinite(amount)||!amount)return;
 b.entries.unshift({id:++b.sequence,date,category,label:label.slice(0,500),amount:Math.round(amount*100)/100});b.entries=b.entries.slice(0,1600);
 let m=b.months.find(m=>m.month===date.slice(0,7));if(!m){m={month:date.slice(0,7),income:{},expenses:{}};b.months.push(m);b.months.sort((a,b)=>b.month.localeCompare(a.month));b.months=b.months.slice(0,60);}
 const sums=amount>0?m.income:m.expenses;sums[category]=Math.round(((sums[category]||0)+Math.abs(amount))*100)/100;b.current+=amount;
}
export function openAccounts(g:any,balance=cashContext(g).balance):CashBook{
 const c=cashContext(g),f=g.managerFeatures??={version:1,captains:{},leadership:{},national:{},form:{},affiliations:[]};
 if(f.accounts?.team===c.team)return f.accounts;
 const b:CashBook={version:1,team:c.team,currency:c.currency,sport:SPORT,from:c.day,opening:balance,current:balance,sequence:0,entries:[],months:[],sandbox:c.sandbox};f.accounts=b;
 const old=SPORT==='esports'?(g.finance?.entries||[]).map((e:any)=>({...e,date:e.date})):(g.office?.teamId===c.team?g.office.entries:[])?.map((e:any)=>({...e,date:e.day}))||[];
 // Only the surviving log is imported; the unknown opening cash is not revenue.
 for(const e of [...old].reverse())append(b,e.date,'legacy',e.label,e.amount);
 b.opening-=b.current-balance;b.current=balance;return b;
}
export function recordCash(g:any,amount:number,category:string,label:string,applied=true,team?:string,date?:string){
 const c=cashContext(g);if(team&&team!==c.team||!Number.isFinite(amount)||!amount)return;
 const b=openAccounts(g,c.balance-(applied&&!c.sandbox?amount:0));append(b,date||c.day,classifyAccount(category,label,amount),label,amount);
}
export function syncAccounts(g:any){const c=cashContext(g),b=openAccounts(g);if(!c.sandbox){const gap=c.balance-b.current;if(Math.abs(gap)>.02)append(b,c.day,'reconciliation','',gap);else b.current=c.balance;}return b;}
export function cashTotals(b:CashBook,from:string,to:string){
 const income:Partial<Record<Account,number>>={},expenses:Partial<Record<Account,number>>={};
 for(const m of b.months.filter(m=>m.month>=from.slice(0,7)&&m.month<=to.slice(0,7)))for(const key of ACCOUNT_KEYS){income[key]=(income[key]||0)+(m.income[key]||0);expenses[key]=(expenses[key]||0)+(m.expenses[key]||0);}
 const group=(name:string)=>ACCOUNT_KEYS.filter(k=>accountGroup(k)===name).reduce((n,k)=>n+(income[k]||0)-(expenses[k]||0),0);
 const operating=group('operating'),trading=group('trading'),investment=group('investment'),funding=group('funding'),unclassified=group('unclassified');
 return {income,expenses,operating,trading,investment,funding,unclassified,business:operating+trading+investment,net:operating+trading+investment+funding+unclassified};
}
