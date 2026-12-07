import {z} from 'zod';

export const REQUEST_KINDS={affiliation:'제휴 구단 물색',transfer:'이적 예산 확충',wages:'급여 예산 확충',facility:'시설 설립·확충',stadium:'구장명 변경',staff:'운영진 영입 요청'} as const;
export type RequestKind=keyof typeof REQUEST_KINDS;
export type BoardRequest={id:string;kind:RequestKind;day:string;amount:number;key:string;name:string;status:'pending'|'approved'|'rejected';reason:string;from:'manager'|'owner'};
export type BoardState={ownerName:string;managerName:string;allocation:number;wageLimit:number;spent:number;earned:number;funding:number;facilities:Record<string,number>;requests:BoardRequest[];lastReview:string;honoured:string[]};
export type FacilityView={id:string;label:string;level:number;cost:number;pending?:boolean};
export type BoardOverview={cash:number;available:number;allocated:number;spent:number;earned:number;funding:number;payroll:number;wageLimit:number;legalLimit:number|null;facilities:FacilityView[];ownerName:string;managerName:string};
export type BoardPort={overview:()=>BoardOverview;apply:(request:BoardRequest)=>void|string;rename:(who:'owner'|'manager',name:string)=>void;championshipYears:()=>number[];staffCandidate?:()=>{id:string;name:string;salary:number}|undefined;suggestStadiumName?:()=>string};
export type BoardAction={type:'boardRequest'|'boardDecision'|'renamePerson';kind?:RequestKind;amount?:number;key?:string;name?:string;id?:string;accepted?:boolean;who?:'owner'|'manager'};
// AGL sandbox capital is 1e14; match the career's supported monetary range.
const amount=z.number().finite().min(0).max(1e15),text=z.string().max(500);
export const boardSchema=z.object({ownerName:text,managerName:text,allocation:amount,wageLimit:amount,spent:amount,earned:amount,funding:amount,facilities:z.record(z.string(),z.number().min(0).max(5)),requests:z.array(z.object({id:text,kind:z.enum(['transfer','wages','facility','stadium','staff','affiliation']),day:text,amount,key:text,name:text,status:z.enum(['pending','approved','rejected']),reason:text,from:z.enum(['owner','manager'])})).max(100),lastReview:text,honoured:z.array(text).max(100)});
const hash=(s:string)=>{let h=2166136261;for(const c of s)h=Math.imul(h^c.charCodeAt(0),16777619);return h>>>0;};
export function newBoard(ownerName:string,managerName:string,cash:number,payroll:number):BoardState{return {ownerName,managerName,allocation:Math.max(0,cash*.5),wageLimit:Math.max(0,payroll*1.2),spent:0,earned:0,funding:0,facilities:{stadium:1,training:1,academy:0,medical:0,scouting:1},requests:[],lastReview:'',honoured:[]};}
export function availableBudget(board:BoardState,cash:number){return Math.max(0,Math.min(cash,board.allocation+board.earned-board.spent));}
export function recordMarket(board:BoardState|undefined,cost:number,income=0){if(!board)return;board.spent+=Math.max(0,cost);board.earned+=Math.max(0,income);}
export function checkMarket(board:BoardState|undefined,cash:number,cost:number,sandbox=false){if(!sandbox&&board&&cost>availableBudget(board,cash))throw Error('배정된 영입 예산이 부족합니다. 인사·사업실에서 예산 확충을 요청하세요.');}
export function reviewRequest(b:BoardState,p:BoardPort,r:BoardRequest,sandbox=false){const v=p.overview(),reserve=Math.max(0,v.payroll/4),facility=v.facilities.find(f=>f.id===r.key);
 if(sandbox)return '';
 if(r.kind==='transfer'&&r.amount>Math.max(0,v.cash-reserve-v.available))return '운영 준비금을 제외하면 추가 배정할 현금이 부족합니다.';
 if(r.kind==='wages'&&v.legalLimit!==null&&v.wageLimit+r.amount>v.legalLimit)return '리그 급여·재정 한도를 초과하는 요청입니다.';
 if(r.kind==='wages'&&(v.wageLimit+r.amount-v.payroll)/4>Math.max(0,v.cash-reserve))return '확대된 급여 예산을 지속할 운영 여력이 부족합니다.';
 if(r.kind==='facility'&&(!facility||facility.level>=5||facility.pending))return '이미 완공되었거나 건설 중인 시설입니다.';
 const cost=r.kind==='facility'?facility!.cost:r.kind==='stadium'?r.amount:r.kind==='staff'?r.amount*.25:0;
 if(cost>Math.max(0,v.cash-reserve))return '필수 운영비를 확보한 뒤 요청을 다시 검토합니다.';
 if(r.kind==='staff'&&r.amount/4>Math.max(0,v.cash-reserve-cost))return '운영진의 계약금과 급여를 감당할 여유가 부족합니다.';
 return '';
}
export function decideRequest(b:BoardState,p:BoardPort,r:BoardRequest,accepted:boolean,sandbox=false){if(r.status!=='pending')throw Error('이미 처리된 요청입니다.');if(!accepted){r.status='rejected';r.reason='구단주가 요청을 반려했습니다.';return;}
 const reason=reviewRequest(b,p,r,sandbox);if(reason){r.status='rejected';r.reason=reason;return;}
 try{const result=p.apply(r);r.status='approved';r.reason=result||'재정·리그 규정 검토 후 승인했습니다.';}catch(e){r.status='rejected';r.reason=(e as Error).message;}
}
export function submitRequest(b:BoardState,p:BoardPort,a:BoardAction,day:string,from:'owner'|'manager',sandbox=false){if(!a.kind||!(a.kind in REQUEST_KINDS))throw Error('요청 유형을 선택하세요.');const kind=a.kind,v=p.overview(),name=String(a.name||'').trim(),key=String(a.key||'');let value=kind==='affiliation'?0:Number(a.amount||0);
 if(!Number.isFinite(value)||value<0||value>1e15)throw Error('유효한 요청 금액을 입력하세요.');
 if(['transfer','wages'].includes(kind)&&value<=0)throw Error('추가로 배정할 금액을 입력하세요.');
 if(kind==='stadium'&&(name.length<2||name.length>70))throw Error('구장명은 2~70자입니다.');
 if(kind==='facility'){const f=v.facilities.find(f=>f.id===key);if(!f)throw Error('시설을 선택하세요.');if(facilityMaxed(f))throw Error('최대 단계(Lv.5)에 도달한 시설은 더 확충할 수 없습니다.');if(f.pending)throw Error('이미 건설 중인 시설입니다.');value=f.cost;}
 if(kind==='stadium')value=Math.max(25000,Math.round(Math.max(1,v.payroll)*.002));
 if(b.requests.some(r=>r.kind===kind&&r.key===key&&r.status==='pending'))throw Error('이미 검토 중인 요청입니다.');
 const r:BoardRequest={id:`board:${day}:${hash(kind+key+name+value+b.requests.length)}`,kind,day,amount:value,key,name,status:'pending',reason:'다음 날짜에 구단주가 재정과 규정을 검토합니다.',from};b.requests.unshift(r);b.requests=b.requests.slice(0,100);
 if(from==='owner')decideRequest(b,p,r,true,sandbox);return r;
}
export const MAX_FACILITY_LEVEL=5;
export const facilityMaxed=(f:{level:number})=>f.level>=MAX_FACILITY_LEVEL;
// Older saves may still hold a pending budget request for a facility that has since reached the top level: cancel it (nothing was charged).
export function cancelMaxedFacilityRequests(b:BoardState,p:BoardPort){for(const k of Object.keys(b.facilities||{}))if(b.facilities[k]>MAX_FACILITY_LEVEL)b.facilities[k]=MAX_FACILITY_LEVEL;const pending=b.requests.filter(r=>r.status==='pending'&&r.kind==='facility');if(!pending.length)return;const v=p.overview();for(const r of pending){const f=v.facilities.find(f=>f.id===r.key);if(f&&facilityMaxed(f)){r.status='rejected';r.reason='최대 단계(Lv.5)에 도달한 시설이라 예산 배정을 취소했습니다. 집행된 금액은 없습니다.';}}}
export function settleBoard(b:BoardState,p:BoardPort,day:string,mode:'owner'|'manager',sandbox=false){cancelMaxedFacilityRequests(b,p);if(b.lastReview===day)return;const oldMonth=b.lastReview.slice(0,7);b.lastReview=day;
 if(mode==='manager')for(const r of b.requests.filter(r=>r.status==='pending'&&r.day<day))decideRequest(b,p,r,true,sandbox);
 const v=p.overview();
 if(mode==='owner'&&oldMonth!==day.slice(0,7)&&hash(day.slice(0,7)+b.managerName)%100<38&&!b.requests.some(r=>r.status==='pending')){const facility=v.facilities.filter(f=>f.level<5&&!f.pending).sort((a,b)=>a.level-b.level)[0],candidate=p.staffCandidate?.(),roll=hash(day+b.managerName+'request')%100,kind:RequestKind=v.available<v.cash*.1?'transfer':v.payroll>v.wageLimit*.85?'wages':candidate&&roll<25?'staff':p.suggestStadiumName&&roll>94?'stadium':facility?'facility':'transfer';const r=submitRequest(b,p,{type:'boardRequest',kind,amount:kind==='staff'?candidate!.salary:Math.round(Math.max(50000,v.cash*.12)),key:kind==='facility'?facility?.id:kind==='staff'?candidate!.id:undefined,name:kind==='staff'?candidate!.name:kind==='stadium'?p.suggestStadiumName!():undefined},day,'manager',sandbox);r.reason='감독이 선수단과 시설 현황을 검토해 지원을 요청했습니다.';}
 const years=[...new Set(p.championshipYears())].sort((a,b)=>b-a),streak=years.length>=3&&years[0]-years[2]===2,season=String(years[0]||'');
 if(mode==='manager'&&streak&&!b.honoured.includes(season)&&oldMonth!==day.slice(0,7)){b.honoured.push(season);if(hash(season+b.managerName)%100<5){const r:BoardRequest={id:'honour:'+season,kind:'stadium',day,amount:0,key:'honour',name:b.managerName+' 경기장',status:'pending',reason:'연속 우승을 기념해 감독의 이름을 구장에 헌정합니다.',from:'owner'};try{p.apply(r);r.status='approved';b.requests.unshift(r);b.requests=b.requests.slice(0,100);}catch{}}}
}

export function checkWages(board:BoardState|undefined,payroll:number,additional:number,sandbox=false){if(!sandbox&&board&&additional>0&&payroll+additional>board.wageLimit)throw Error('급여 예산이 부족합니다. 구단주에게 확충을 요청하세요.');}
