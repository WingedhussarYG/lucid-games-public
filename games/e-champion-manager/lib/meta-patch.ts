// Backlog AI-02 (virtual patches, meta and scrim reports), e-Champion.
// The game runs its own fictional balance patches: five a season (days 0, 75, 150, 225, 300), each strengthening three
// champions and weakening three by a fixed amount. A patch is written into the save the first time it is used, so its
// rule version never changes afterwards. A series takes the patch of the day it starts and keeps it for every set
// (fixture.patch, battle.patch): a result already recorded, or a series in progress, is never re-read with a later
// patch. Saves from before the system play on the base rules (no changes). The patch affects the draft AI's choices and
// the strength of the champions in the set, the same for both sides.
// The meta report counts picks, wins and (for the user's series) bans by patch from recorded sets and always shows the
// sample size. Scrims are practice series against another club on the current patch: they are simulated with the
// match engine but never recorded as results; the report keeps the patch, the sets and the champions used.
import {practicePair,clone,simulateSeries,lineupFor,log} from './engine';
import {nameOf} from './catalog';
import type {Battle,Fixture,GameState} from './types';

export const PATCH_DAYS=[0,75,150,225,300],KEEP_PATCHES=8,KEEP_SCRIMS=8,SCRIM_GAP=3,SMALL_SAMPLE=5;
export type Patch={id:string;year:number;n:number;from:number;shifts:Record<string,number>};
export type Scrim={training?:number;pair?:ReturnType<typeof practicePair>;id:string;y:number;d:number;patch:string;opp:string;sets:number;wins:number;ours:string[];theirs:string[]};
export type MetaBook={v:1;patches:Patch[];scrims:Scrim[]};
export const BASE_PATCH='base';
function draw(token:string){let h=2166136261;for(let i=0;i<token.length;i++){h^=token.charCodeAt(i);h=Math.imul(h,16777619);}h^=h>>>16;h=Math.imul(h,0x85ebca6b);return ((h^(h>>>13))>>>0)/4294967296;}
export function metaBook(s:GameState):MetaBook{const m=s.meta;if(m&&m.v===1&&Array.isArray(m.patches)&&Array.isArray(m.scrims))return m;return (s.meta={v:1,patches:[],scrims:[]});}
export function validMeta(v:unknown){if(v===undefined)return true;const m=v as MetaBook;return !!m&&m.v===1&&Array.isArray(m.patches)&&m.patches.length<=KEEP_PATCHES+2&&m.patches.every(p=>typeof p.id==='string'&&p.shifts&&typeof p.shifts==='object'&&Object.values(p.shifts).every(Number.isFinite))&&Array.isArray(m.scrims)&&m.scrims.length<=KEEP_SCRIMS+2;}
export const patchNumber=(day:number)=>PATCH_DAYS.filter(d=>d<=day).length;
export const patchId=(year:number,n:number)=>`${String(year).slice(-2)}.${n}`;
/** The patch of today, created (and fixed in the save) on first use. `pool` = the champions the draft uses. */
export function ensurePatch(s:GameState,pool:string[]):Patch{
 const book=metaBook(s),n=patchNumber(s.day),id=patchId(s.year,n);
 const hit=book.patches.find(p=>p.id===id);if(hit)return hit;
 const ids=[...pool].sort().map(h=>({h,k:draw(s.id+':patch:'+id+':'+h)})).sort((a,b)=>a.k-b.k).map(x=>x.h);
 const shifts:Record<string,number>={};
 ids.slice(0,3).forEach((h,i)=>shifts[h]=Math.round((1.5+draw(s.id+id+'+'+i)*1.5)*10)/10);
 ids.slice(3,6).forEach((h,i)=>shifts[h]=-Math.round((1.5+draw(s.id+id+'-'+i)*1.5)*10)/10);
 const p:Patch={id,year:s.year,n,from:PATCH_DAYS[n-1]??0,shifts};
 book.patches=[...book.patches.filter(x=>x.id!==id),p].slice(-KEEP_PATCHES);
 return p;
}
export function patchById(s:Pick<GameState,'meta'>,id?:string){return id&&id!==BASE_PATCH?s.meta?.patches?.find(p=>p.id===id)||null:null;}
/** Rule version of a series: the one it already has, else today's patch. */
export function seriesPatch(s:GameState,f:Fixture,pool:string[]){return f.patch||ensurePatch(s,pool).id;}
/** Champion changes of a battle's patch (empty for base rules or a patch no longer kept). */
export const shiftsOf=(s:Pick<GameState,'meta'>,b:Pick<Battle,'patch'>)=>patchById(s,b.patch)?.shifts||{};
/** Strength edge of one side from the patch: the mean change of its five champions, doubled. */
export function metaEdge(s:Pick<GameState,'meta'>,b:Battle,heroes:string[]){const sh=shiftsOf(s,b);return heroes.reduce((a,h)=>a+(sh[h]||0),0)/5*2;}

/* ---------- meta report ---------- */
export type MetaRow={hero:string;picks:number;wins:number;bans:number;shift:number};
export function metaReport(s:GameState,patch:string){
 const rows=new Map<string,MetaRow>(),shifts=patchById(s,patch)?.shifts||{};let sets=0;
 const row=(h:string)=>{let r=rows.get(h);if(!r){r={hero:h,picks:0,wins:0,bans:0,shift:shifts[h]||0};rows.set(h,r);}return r;};
 for(const f of s.fixtures){if(!f.result||(f.patch||BASE_PATCH)!==patch)continue;
  for(const g of f.result.games){sets++;g.heroes.forEach((h,i)=>{const r=row(h);r.picks++;if((i<5?0:1)===g.winner)r.wins++;});for(const h of g.bans||[])row(h).bans++;}}
 for(const [h,v] of Object.entries(shifts))row(h).shift=v;
 return {patch,sets,rows:[...rows.values()].sort((a,b)=>b.picks+b.bans-(a.picks+a.bans)||a.hero.localeCompare(b.hero))};
}
/** Patches with recorded sets this season (newest first). */
export function seasonPatches(s:GameState){const ids=new Set(s.fixtures.filter(f=>f.result).map(f=>f.patch||BASE_PATCH));for(const p of metaBook(s).patches)if(p.year===s.year)ids.add(p.id);return [...ids].sort().reverse();}

/* ---------- scrims ---------- */
export function canScrim(s:GameState){const last=metaBook(s).scrims[0];return !last||last.y!==s.year||s.day-last.d>=SCRIM_GAP;}
export function runScrim(s:GameState,opp:string,pool:string[],key:'tempo'|'vision'='tempo'){
 if(s.mode!=='manager')throw Error('스크림은 감독이 잡습니다.');
 if(opp===s.club||!nameOf(opp))throw Error('상대 구단을 선택하세요.');
 if(!canScrim(s))throw Error(`스크림은 ${SCRIM_GAP}일에 한 번 잡을 수 있습니다.`);
 const lineup=lineupFor(s,s.club);if(lineup.length<5)throw Error('선발 5명이 있어야 스크림을 할 수 있습니다.');
 const patch=ensurePatch(s,pool).id;
 const t=clone(s);delete t.matchUndo;const f:Fixture={id:`scrim-${s.year}-${s.day}-${opp}`,comp:'scrim',day:s.day,home:s.club,away:opp,bo:3,fearless:false,round:'스크림',patch};
 t.fixtures.push(f);const seed=1+Math.floor(draw(s.id+f.id)*4294967294);
 const pair=practicePair(t,f,seed,key);
 const r=simulateSeries(t,f,seed);
 const ours=r.games.flatMap(g=>g.heroes.slice(0,5)),theirs=r.games.flatMap(g=>g.heroes.slice(5));
 const sc:Scrim={pair,training:2,id:f.id,y:s.year,d:s.day,patch,opp,sets:r.games.length,wins:r.games.filter(g=>g.winner===0).length,ours,theirs};
 const book=metaBook(s);book.scrims=[sc,...book.scrims].slice(0,KEEP_SCRIMS);
 for(const p of lineup)p.fitness=Math.max(0,p.fitness-2);
 log(s,`${nameOf(opp)} 상대 스크림 · ${sc.wins}승 ${sc.sets-sc.wins}패 (패치 ${patch})`);
 return sc;
}
/** Scrim totals on one patch: sets and wins, so the report can show its sample size. */
export function scrimTotals(s:GameState,patch:string){const list=(s.meta?.scrims||[]).filter(x=>x.patch===patch);return {count:list.length,sets:list.reduce((a,x)=>a+x.sets,0),wins:list.reduce((a,x)=>a+x.wins,0)};}
