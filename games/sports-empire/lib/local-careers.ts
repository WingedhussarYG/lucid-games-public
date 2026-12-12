// Owner careers of the other manager games, read from their saves on this device or from a unified save file.
// Input is always unified-save data: {<game id>:{saves:[slot envelopes]}}, the shape of the "games" field of a
// .lpsave.json file. Everything here only reads that data; Sports Empire never writes another game's saves.
import {GAMES,type ClubSnapshot,type TeamDesign} from './empire-protocol';
import {readReceipts,readDividends} from './support-coupons';
const receipts=(raw:unknown)=>{const r=readReceipts(raw),d=readDividends(raw);return {...(r?{supportReceipts:r}:{}),...(d?{supportDividends:d}:{})};};
import type {State,Link} from './empire-game';

export const FILE_FORMAT='lucid-public-save',SLOT_FORMAT='lucid-public-slot',MAX_LINKS=20;
export type CareerMode='player'|'sandbox';
export type LinkOrigin='device'|'file'|'online';
export type Candidate={id:string;game:string;mode:CareerMode;snapshot:ClubSnapshot};
export type UnifiedGames=Record<string,{saves?:unknown[]}|undefined>;
type Obj=Record<string,any>;
const isObj=(v:unknown):v is Obj=>!!v&&typeof v==='object'&&!Array.isArray(v);
const GAME_IDS=new Set<string>(GAMES.map(g=>g.id));
const text=(v:unknown,max=120)=>typeof v==='string'?v.slice(0,max):'';
const num=(v:unknown)=>typeof v==='number'&&Number.isFinite(v)?v:0;
const colour=(v:unknown)=>typeof v==='string'&&/^#[0-9a-fA-F]{6}$/.test(v)?v:'';
export const linkId=(game:string,mode:CareerMode,slot:number)=>game+':local-'+mode+':'+slot;

// The same checks as the home page import of a unified file: format, version 1, edition 'public', games object.
export function unifiedGames(data:unknown):UnifiedGames{
 if(!isObj(data)||data.format!==FILE_FORMAT||data.version!==1||data.edition!=='public'||!isObj(data.games))throw Error('공개판 통합 세이브 파일(.lpsave.json)이 아닙니다.');
 return data.games as UnifiedGames;
}
async function sha256(value:string){return Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',new TextEncoder().encode(value))),b=>b.toString(16).padStart(2,'0')).join('');}
// Slot envelopes from a file chosen by the player: only intact envelopes of the linkable games are kept.
export async function verifiedGames(games:UnifiedGames):Promise<UnifiedGames>{
 const out:UnifiedGames={};
 for(const id of GAME_IDS){const saves=games[id]?.saves;if(!Array.isArray(saves))continue;const kept=[];
  for(const e of saves.slice(0,10)){if(isObj(e)&&e.format===SLOT_FORMAT&&e.version===1&&isObj(e.payload)&&e.payload.game===id&&typeof e.checksum==='string'&&await sha256(JSON.stringify(e.payload))===e.checksum)kept.push(e);}
  if(kept.length)out[id]={saves:kept};
 }
 return out;
}
// The crest of a team the player created, as its game stores it (team.foundation.design): pit-manager adds a wordmark
// crest (shape 'text', drawn from logoText in one of three fonts). Kept field by field so it is drawn as it was made.
export type CrestDesign=TeamDesign&{logoText?:string;font?:'sport'|'classic'|'mono'};
function design(raw:unknown):CrestDesign|undefined{
 if(!isObj(raw))return;const d:CrestDesign={name:text(raw.name,40),short:text(raw.short,8),primary:colour(raw.primary)||'#2463eb',secondary:colour(raw.secondary)||'#ffffff',accent:colour(raw.accent)||'#f5be41',shape:['shield','circle','diamond','text'].includes(raw.shape)?raw.shape:'shield',mark:['none','star','bar'].includes(raw.mark)?raw.mark:'none'};
 if(typeof raw.logo==='string'&&raw.logo.length<=100000&&/^data:image\/png;base64,[A-Za-z0-9+/=]+$/.test(raw.logo))d.logo=raw.logo;
 if(d.shape==='text'){const t=text(raw.logoText,24).trim();if(t)d.logoText=t;const f=raw.font??raw.wordmarkFont;d.font=['classic','mono'].includes(f)?f:'sport';}
 return d.name?d:undefined;
}
function affiliates(g:Obj):ClubSnapshot['affiliates']{
 const teams:Obj[]=Array.isArray(g.teams)?g.teams:[],rows=[...(g.business?.links||[]),...(g.world?.affiliations||[]),...(g.management?.affiliations||[]),...(g.business?.contracts||[])],out:NonNullable<ClubSnapshot['affiliates']>=[];
 for(const r of rows){if(!isObj(r)||!['board','ownership','sharedBoard'].includes(r.kind)||r.status&&r.status!=='active'||r.suspended||r.start>g.day||r.end<g.day)continue;const left=r.a||r.from||r.club||g.teamId,right=r.b||r.to||r.partner;if(left!==g.teamId&&right!==g.teamId)continue;const id=left===g.teamId?right:left;if(!id||out.some(p=>p.teamId===id))continue;const other=teams.find(t=>t?.id===id)||g.business?.partners?.find((t:Obj)=>t?.id===id);out.push({teamId:String(id),name:text(other?.name||id),league:text(other?.league||other?.series||''),ownership:['holding','subsidiary','consortium'].includes(r.ownership)?r.ownership:'holding',share:100});}
 return out.slice(0,30);
}
const facilities=(v:unknown)=>Object.fromEntries(Object.entries(isObj(v)?v:{}).filter(([,n])=>typeof n==='number'&&Number.isFinite(n)).slice(0,20)) as Record<string,number>;
// One slot payload -> the owner club it runs, or null for manager careers, unemployed owners and unreadable data.
export function snapshotFromSlot(game:string,payload:unknown,checksum='',nameOf?:(game:string,teamId:string)=>string|undefined):ClubSnapshot|null{
 if(!GAME_IDS.has(game)||!isObj(payload)||!['player','sandbox'].includes(payload.mode)||!Number.isInteger(payload.slot)||payload.slot<1||payload.slot>5||!isObj(payload.state))return null;
 // The revision is the save time, as in the private edition: the envelope checksum covers exportedAt, which changes on
 // every read, so it made every scan rewrite the profile (and every later 'link' fail with 409).
 const mode=payload.mode as CareerMode,base={sourceOwner:'local-'+mode,slot:payload.slot as number,revision:text(payload.savedAt,40)||checksum.slice(0,16),savedAt:text(payload.savedAt,40),sandbox:mode==='sandbox',mode:'owner' as const};
 if(game==='e-champion-manager'){
  const s=payload.state;if(s.mode!=='owner'||typeof s.club!=='string')return null;
  const day=Number.isFinite(s.year)&&Number.isFinite(s.day)?new Date(Date.UTC(s.year,0,1)+s.day*86400000).toISOString().slice(0,10):'';
  const aff=(s.managerFeatures?.affiliations||[]).filter((a:Obj)=>isObj(a)&&a.team===s.club&&a.kind==='board'&&(!day||a.start<=day&&a.end>=day)).slice(0,30).map((a:Obj)=>({teamId:text(a.partner),name:text(a.name),league:text(a.league),ownership:'holding' as const,share:100}));
  return {...base,name:text(nameOf?.(game,s.club)||payload.title||s.club),teamId:s.club,day,league:text(nameOf?.(game+':league',s.club)||''),budget:num(s.cash),currency:'USD',facilities:facilities(s.facilities),affiliates:aff,...receipts(s.parentSupport)};
 }
 const g=payload.state.format==='touchline-columns-1'?payload.state.game:payload.state,summary=isObj(payload.summary)?payload.summary:{};
 // The same owner checks as the private edition's link endpoints: an owner career that runs a club. touchline and dugout
 // mark that with career.clubJob, gridiron with career.job; pit-manager owners always run their team.
 const job=game==='pit-manager'?true:game==='gridiron-manager'?g?.career?.job:g?.career?.clubJob;
 if(!isObj(g)||g.career?.mode!=='owner'||!job||typeof g.teamId!=='string')return null;
 const t=(Array.isArray(g.teams)?g.teams:[]).find((x:Obj)=>x?.id===g.teamId),touchline=game==='touchline-manager';if(!isObj(t))return null;
 // A team the player created (team.foundation, or a founded-<hash> id given to one whose original slot club is not in
 // the public data) is its own club: its own name and crest, never a dataset club's, even when it sits in one's slot or
 // shares one's name. As in the private edition the name is the save's team name (its summary, built from the team's current name); for a
 // created team the team's own name is read first, so a stale summary can never put a dataset club's name on it.
 const founded=!!t.foundation||/^founded-/.test(g.teamId),own=founded?design(t.foundation?.design):undefined;
 return {...base,name:text(founded?t.name||own?.name||summary.teamName:summary.teamName||t.name),teamId:g.teamId,day:text(String(summary.day||g.day||''),40),league:text(summary.leagueName||t.league||''),budget:num(touchline?g.balance:t.budget),currency:touchline?'EUR':'USD',facilities:facilities(touchline?g.career?.owner?.facilities:t.facilities),founded,...(own?{design:own}:{}),affiliates:affiliates(g),...receipts(g.parentSupport)};
}
// Linkable careers for a Sports Empire profile: normal play lists normal-mode careers; the sandbox lists both.
export function careerCandidates(games:UnifiedGames|null|undefined,sandbox:boolean,nameOf?:(game:string,teamId:string)=>string|undefined):Candidate[]{
 const out:Candidate[]=[];if(!isObj(games))return out;
 for(const g of GAMES){const saves=games[g.id]?.saves;if(!Array.isArray(saves))continue;
  for(const e of saves){if(!isObj(e)||!isObj(e.payload))continue;const p=e.payload;if(p.mode==='sandbox'&&!sandbox)continue;
   const snapshot=snapshotFromSlot(g.id,p,typeof e.checksum==='string'?e.checksum:'',nameOf);if(!snapshot)continue;
   const id=linkId(g.id,p.mode,snapshot.slot);if(!out.some(c=>c.id===id))out.push({id,game:g.id,mode:p.mode,snapshot});}
 }
 return out;
}
// A snapshot sent by the page (from a file it parsed) is rebuilt field by field before it is stored.
export function cleanCandidate(raw:unknown,sandbox:boolean):Candidate|null{
 if(!isObj(raw)||!GAME_IDS.has(raw.game)||!['player','sandbox'].includes(raw.mode)||!isObj(raw.snapshot))return null;const s=raw.snapshot,mode=raw.mode as CareerMode;
 if(mode==='sandbox'&&!sandbox||!Number.isInteger(s.slot)||s.slot<1||s.slot>5||typeof s.teamId!=='string'||!s.teamId||typeof s.name!=='string'||!s.name)return null;
 const own=s.founded?design(s.design):undefined,snapshot:ClubSnapshot={sourceOwner:'local-'+mode,slot:s.slot,revision:text(s.revision,40),name:text(s.name),teamId:text(s.teamId,160),day:text(s.day,40),league:text(s.league),budget:num(s.budget),currency:s.currency==='EUR'?'EUR':'USD',facilities:facilities(s.facilities),sandbox:mode==='sandbox',mode:'owner',savedAt:text(s.savedAt,40),founded:!!s.founded,...receipts({receipts:s.supportReceipts,dividends:s.supportDividends}),...(own?{design:own}:{}),affiliates:(Array.isArray(s.affiliates)?s.affiliates:[]).filter(isObj).slice(0,30).map((a:Obj)=>({teamId:text(a.teamId,160),name:text(a.name),league:text(a.league),ownership:['holding','subsidiary','consortium'].includes(a.ownership)?a.ownership:'holding',share:100}))};
 return {id:linkId(raw.game,mode,s.slot),game:raw.game,mode,snapshot};
}
export const linkOrigin=(l:Link):LinkOrigin=>l.origin??'online';
// Adds or replaces links with the chosen careers. Returns the number linked.
export function addLinks(s:State,chosen:Candidate[],origin:'device'|'file',now:string){
 let n=0;
 for(const c of chosen){const link:Link={id:c.id,game:c.game,snapshot:c.snapshot,syncedAt:now,origin};const prior=s.links.findIndex(l=>l.id===c.id);
  if(prior>=0){if(s.links[prior].snapshot.teamId!==c.snapshot.teamId&&s.support?.links)delete s.support.links[c.id];s.links[prior]=link;}else{if(s.links.length>=MAX_LINKS)throw Error('연결은 최대 20개입니다.');s.links.push(link);}n++;}
 if(n)s.reports.unshift({week:s.week,text:`구단주 커리어 ${n}개를 연결했습니다.`});s.reports=s.reports.slice(0,100);
 return n;
}
// Brings device links up to date with the saves on this device. A slot whose club changed, or that is gone, keeps its
// last snapshot and is flagged; nothing is unlinked automatically. Returns true when the state changed.
// A link with a support commitment in 'check needed' (support-coupons.ts) is also marked as read now, even when its save
// did not change: reading the club's current save is the check that releases or closes that commitment.
const awaitsCheck=(s:State,l:Link)=>(s.coupons?.list||[]).some(c=>c.status==='pending'&&c.se?.hold&&c.se.linkId===l.id&&(c.se.heldAt||'')>=(l.syncedAt||''));
export function syncLinks(s:State,found:Candidate[],now:string){
 let changed=false;
 for(const l of s.links){if(linkOrigin(l)!=='device')continue;const c=found.find(x=>x.id===l.id);
  const status:Link['status']=!c?'missing':c.snapshot.teamId!==l.snapshot.teamId?'changed':undefined;
  if(!status&&c&&(c.snapshot.revision!==l.snapshot.revision||c.snapshot.savedAt!==l.snapshot.savedAt||l.status||awaitsCheck(s,l))){l.snapshot=c.snapshot;l.syncedAt=now;delete l.status;changed=true;}
  else if(status&&l.status!==status){l.status=status;changed=true;}
 }
 return changed;
}
