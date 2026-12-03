import type {Tactics} from './game';

// Lengthwise pitch coordinates: our goal is at x=0, attack toward x=100.
const layouts: Record<string, [number, string[]][]> = {
 '4-3-3': [[25,['LB','CB','CB','RB']],[43,['CM','DM','CM']],[76,['LW','ST','RW']]],
 '4-3-3 홀딩': [[25,['LB','CB','CB','RB']],[39,['DM']],[55,['CM','CM']],[78,['LW','ST','RW']]],
 '4-3-3 공격': [[25,['LB','CB','CB','RB']],[44,['CM','CM']],[61,['AM']],[79,['LW','ST','RW']]],
 '4-2-3-1': [[25,['LB','CB','CB','RB']],[42,['DM','DM']],[64,['LW','AM','RW']],[82,['ST']]],
 '4-2-3-1 좁게': [[25,['LB','CB','CB','RB']],[42,['DM','DM']],[63,['AM','AM','AM']],[82,['ST']]],
 '4-4-2': [[25,['LB','CB','CB','RB']],[50,['LM','CM','CM','RM']],[79,['ST','ST']]],
 '4-4-2 다이아몬드': [[25,['LB','CB','CB','RB']],[40,['DM']],[52,['CM','CM']],[66,['AM']],[82,['ST','ST']]],
 '4-1-2-1-2 넓게': [[25,['LB','CB','CB','RB']],[40,['DM']],[55,['LM','RM']],[67,['AM']],[82,['ST','ST']]],
 '4-4-1-1': [[25,['LB','CB','CB','RB']],[48,['LM','CM','CM','RM']],[65,['SS']],[83,['ST']]],
 '4-1-4-1': [[25,['LB','CB','CB','RB']],[39,['DM']],[59,['LM','CM','CM','RM']],[82,['ST']]],
 '4-5-1': [[25,['LB','CB','CB','RB']],[51,['LM','CM','CM','CM','RM']],[81,['ST']]],
 '4-2-2-2': [[25,['LB','CB','CB','RB']],[42,['DM','DM']],[62,['AM','AM']],[82,['ST','ST']]],
 '4-3-1-2': [[25,['LB','CB','CB','RB']],[47,['CM','DM','CM']],[65,['AM']],[82,['ST','ST']]],
 '4-3-2-1': [[25,['LB','CB','CB','RB']],[47,['CM','DM','CM']],[65,['AM','AM']],[83,['ST']]],
 '4-1-3-2': [[25,['LB','CB','CB','RB']],[39,['DM']],[59,['LM','CM','RM']],[81,['ST','ST']]],
 '4-2-4': [[25,['LB','CB','CB','RB']],[47,['CM','CM']],[78,['LW','ST','ST','RW']]],
 '3-5-2': [[25,['CB','CB','CB']],[48,['LWB','CM','DM','CM','RWB']],[80,['ST','ST']]],
 '3-4-3': [[25,['CB','CB','CB']],[48,['LWB','CM','CM','RWB']],[79,['LW','ST','RW']]],
 '3-4-2-1': [[25,['CB','CB','CB']],[46,['LWB','CM','CM','RWB']],[66,['AM','AM']],[84,['ST']]],
 '3-4-1-2': [[25,['CB','CB','CB']],[46,['LWB','CM','CM','RWB']],[64,['AM']],[82,['ST','ST']]],
 '3-1-4-2': [[25,['CB','CB','CB']],[38,['DM']],[57,['LM','CM','CM','RM']],[81,['ST','ST']]],
 '3-3-3-1': [[24,['CB','CB','CB']],[41,['LWB','DM','RWB']],[62,['LW','AM','RW']],[83,['ST']]],
 '3-2-4-1': [[24,['CB','CB','CB']],[40,['DM','DM']],[63,['LW','AM','AM','RW']],[84,['ST']]],
 '3-2-2-3 WM': [[23,['CB','CB','CB']],[39,['DM','DM']],[59,['AM','AM']],[80,['LW','ST','RW']]],
 '5-3-2': [[25,['LWB','CB','CB','CB','RWB']],[51,['CM','DM','CM']],[80,['ST','ST']]],
 '5-4-1': [[25,['LWB','CB','CB','CB','RWB']],[53,['LM','CM','CM','RM']],[82,['ST']]],
 '5-2-3': [[25,['LWB','CB','CB','CB','RWB']],[48,['CM','CM']],[80,['LW','ST','RW']]],
 '5-2-1-2': [[25,['LWB','CB','CB','CB','RWB']],[46,['CM','CM']],[64,['AM']],[82,['ST','ST']]],
 '5-1-3-1': [[25,['LWB','CB','CB','CB','RWB']],[40,['DM']],[61,['LM','AM','RM']],[83,['ST']]],
 '2-3-5 피라미드': [[24,['CB','CB']],[45,['CM','DM','CM']],[78,['LW','SS','ST','SS','RW']]],
};
export const FORMATIONS:Record<string,string[]> = {};
export const POSITIONS:Record<string,number[][]> = {};
for(const [name,rows] of Object.entries(layouts)){
 FORMATIONS[name]=['GK',...rows.flatMap(([,roles])=>roles)];
 POSITIONS[name]=[[8,50],...rows.flatMap(([x,roles])=>roles.map((role,i)=>{
  const wide=roles.some(r=>['LB','RB','LWB','RWB','LM','RM','LW','RW'].includes(r));
  const width=wide?72:roles.length===3?46:34;
  return [x,roles.length===1?50:50-width/2+i*width/(roles.length-1)];
 }))];
}
export const POSITION_CODES=['GK','CB','LB','RB','LWB','RWB','DM','CM','LM','RM','AM','LW','RW','SS','ST'] as const;
export function canonicalPosition(pos:string):string {
 return ({G:'GK',D:'CB',DF:'CB',CD:'CB',LCB:'CB',RCB:'CB',M:'CM',MF:'CM',F:'ST',FW:'ST',CF:'ST',LF:'LW',RF:'RW',CAM:'AM',CDM:'DM'} as Record<string,string>)[pos]||pos;
}
export const ADJACENT:Record<string,string[]>={GK:[],CB:['DM','LB','RB'],LB:['LWB','CB','LM'],RB:['RWB','CB','RM'],LWB:['LB','LM','LW'],RWB:['RB','RM','RW'],DM:['CB','CM','AM'],CM:['DM','AM','LM'],LM:['LW','CM','LWB'],RM:['RW','CM','RWB'],AM:['CM','SS','ST'],LW:['LM','SS','ST'],RW:['RM','SS','ST'],SS:['AM','ST','LW'],ST:['SS','LW','RW']};
export const tacticPositions=(t:Tactics)=>{
 const fallback=POSITIONS[t.formation]||POSITIONS['4-3-3'];
 return fallback.map((point,i)=>[0,1].map(axis=>Number.isFinite(t.positions?.[i]?.[axis])?Math.max(4,Math.min(96,t.positions![i][axis])):point[axis]));
};
export const tacticRoles=(t:Tactics)=>{const fallback=FORMATIONS[t.formation]||FORMATIONS['4-3-3'];return fallback.map((role,i)=>POSITION_CODES.includes(t.roles?.[i] as any)?t.roles![i]:role);};
export function moveTactic(t:Tactics,index:number,x:number,y:number):Tactics {
 if(!Number.isInteger(index)||index<0||index>10||!Number.isFinite(x)||!Number.isFinite(y))throw Error('선수 위치를 확인하세요.');
 const positions=tacticPositions(t).map(p=>[...p]);
 positions[index]=[Math.round(Math.max(5,Math.min(index===0?18:92,x))),Math.round(Math.max(index===0?30:7,Math.min(index===0?70:93,y)))];
 return {...t,positions};
}
