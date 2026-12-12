'use client';
// Owner careers of the other manager games: listed from this device's saves (through the runtime, read-only) or from a
// unified save file the player picks. No account, server or internet connection is involved.
import {useCallback,useEffect,useRef,useState} from 'react';
import {FileUp,Link2,RefreshCw,ShieldCheck} from 'lucide-react';
import {toast} from 'sonner';
import {Button} from './ui/button';
import {currentLocale} from './language-provider';
import {GAMES,type ClubSnapshot} from '@/lib/empire-protocol';
import {SANDBOX_CLUBS} from '@/lib/empire-sandbox';
import {careerCandidates,linkOrigin,unifiedGames,verifiedGames,type Candidate,type CrestDesign} from '@/lib/local-careers';
import {money,type State,type Link} from '@/lib/empire-game';
import {supportStatus,supportCap,SUPPORT_RULES} from '@/lib/parent-support';

type Profile={state:State;revision:number;savedAt:string;account?:{name:string;isDeveloper:boolean}};
type Scan={available:boolean;candidates:Candidate[];profile:Profile};
async function post(data:unknown){const r=await fetch('/api/careers',{method:'POST',cache:'no-store',headers:{'Content-Type':'application/json','x-empire':'1'},body:JSON.stringify(data)});const d=await r.json() as Scan&{error?:string};if(!r.ok)throw Object.assign(Error(d.error||'요청을 완료하지 못했습니다.'),{status:r.status});return d;}
const nameOf=(game:string,teamId:string)=>{const c=SANDBOX_CLUBS.find(x=>x.source==='e-champion-manager'&&x.sourceId===teamId);return game.startsWith('e-champion-manager')?game.endsWith(':league')?c?.league:c?.name:undefined;};
const gameOf=(id:string)=>GAMES.find(g=>g.id===id)!,title=(id:string)=>{const label=gameOf(id).name as string;return label;};

// Reads the device's careers when the page opens, when it comes back into view, when the runtime says another game
// saved, and every 30 seconds while visible; linked device careers are brought up to date on each read.
export function useLocalCareers(profile:Profile|null,setProfile:(fn:(old:Profile|null)=>Profile|null)=>void,paused:boolean){
 const [available,setAvailable]=useState<boolean|null>(null),[candidates,setCandidates]=useState<Candidate[]>([]),[reading,setReading]=useState(false);
 const ref=useRef({profile,paused,running:false});ref.current.profile=profile;ref.current.paused=paused;
 const sandbox=profile?!!profile.state.sandbox:null;
 const scan=useCallback(async(manual=false)=>{const now=ref.current;if(!now.profile||now.running||(now.paused&&!manual))return;now.running=true;setReading(true);
  try{const d=await post({action:'scan',mode:now.profile.state.sandbox?'sandbox':'normal'});setAvailable(d.available);setCandidates(d.candidates);if(d.profile.revision!==ref.current.profile?.revision)setProfile(old=>({...d.profile,account:old?.account}));}
  catch(e){if(manual)toast.error((e as Error).message);}finally{now.running=false;setReading(false);}},[setProfile]);
 useEffect(()=>{if(sandbox===null)return;void scan();const again=()=>{if(document.visibilityState==='visible')void scan();};
  const timer=window.setInterval(again,30000);window.addEventListener('focus',again);document.addEventListener('visibilitychange',again);window.addEventListener('lgp:careers-changed',again);
  return()=>{window.clearInterval(timer);window.removeEventListener('focus',again);document.removeEventListener('visibilitychange',again);window.removeEventListener('lgp:careers-changed',again);};},[sandbox,scan]);
 return {available,candidates,reading,scan};
}
// Drawn like the source games' own ClubLogo: pit-manager's wordmark first, then an uploaded logo, then the shape with
// the team's colours, mark and short name. Clubs without a created-team design show the source game's badge.
export function LinkedCrest({game,s,size=41}:{game:string;s:ClubSnapshot;size?:number}){
 const g=gameOf(game),d=s.design as CrestDesign|undefined;
 if(d?.shape==='text'){const word=d.logoText||d.short||'RACING';return <svg className="linked-crest" width={size*1.65} height={size} viewBox="0 0 180 100" role="img" aria-label={s.name} data-crest="wordmark"><text x="90" y="56" textAnchor="middle" fill={d.secondary} fontSize={Math.min(32,158/Math.max(2,Array.from(word).reduce((n,c)=>n+(c.charCodeAt(0)>255?1:.65),0)))} fontWeight="900" fontStyle={d.font==='classic'||d.font==='mono'?'normal':'italic'} fontFamily={d.font==='classic'?'Georgia, serif':d.font==='mono'?'monospace':'Arial, sans-serif'}>{word}</text></svg>;}
 if(d?.logo)return <img className="linked-crest" width={size} height={size} src={d.logo} alt={s.name} style={{objectFit:'contain'}} data-crest="logo"/>;
 if(d)return <svg className="linked-crest" width={size} height={size} viewBox="0 0 100 100" role="img" aria-label={s.name} data-crest="design">
  {d.shape==='circle'?<circle cx="50" cy="50" r="45" fill={d.primary} stroke={d.accent} strokeWidth="4"/>:d.shape==='diamond'?<path d="M50 4 96 50 50 96 4 50Z" fill={d.primary} stroke={d.accent} strokeWidth="4"/>:<path d="M10 9H90V54Q88 78 50 94Q12 78 10 54Z" fill={d.primary} stroke={d.accent} strokeWidth="4"/>}
  {d.mark==='star'&&<path d="m50 17 4 9 10 1-8 7 2 10-8-5-8 5 2-10-8-7 10-1Z" fill={d.accent}/>}{d.mark==='bar'&&<path d="M24 25H76V34H24Z" fill={d.accent}/>}
  <text x="50" y="64" textAnchor="middle" fill={d.secondary} fontSize={d.short.length>5?14:21} fontWeight="800">{d.short||'CLUB'}</text></svg>;
 return <span className="sport-badge" style={{color:g.color,borderColor:g.color+'55',background:g.color+'0b'}}>{g.code}</span>;
}
function Snapshot({s}:{s:ClubSnapshot}){return <><b>{s.name}</b><small>{s.league} · 슬롯 {s.slot} · {s.day}{s.sandbox?' · 샌드박스':''}</small></>}
function Choices({list,linked,picked,toggle}:{list:Candidate[];linked:Set<string>;picked:Set<string>;toggle:(id:string)=>void}){
 return <div className="linked-list">{list.map(c=><label key={c.id} className="career-choice" data-career={c.id}><input type="checkbox" checked={picked.has(c.id)} onChange={()=>toggle(c.id)}/><LinkedCrest game={c.game} s={c.snapshot}/><div className="linked-title"><div><Snapshot s={c.snapshot}/><small>{title(c.game)}</small></div></div>{linked.has(c.id)&&<span className="badge">연결됨</span>}<span className="linked-balance">{c.snapshot.currency==='EUR'?'€':'$'}{(c.snapshot.budget/1e6).toFixed(2)}M</span></label>)}</div>;
}
// Parent-company support (lib/parent-support.ts): status of the trigger and what the group has booked, all inside Sports Empire.
function SupportPanel({s}:{s:State}){const st=supportStatus(s),p=s.support,paid=Object.values(p?.links||{}).reduce((n,r)=>n+(r.paid||0),0),value=s.links.reduce((n,l)=>n+(p?.links?.[l.id]?.value||0),0);
 return <section className="panel mt" data-section="parent-support"><div className="panel-heading"><h2>모기업 재정 지원</h2><span className="badge">{st.eligible?'지원 가능':'조건 미달'}</span></div>
  <p className="career-note">그룹이 2시즌(52주 단위) 연속 흑자이고 현금이 운영비 6개월분 이상(최소 $25M)이면, 시즌(52주)마다 한 번 최근 1년 이익의 20%에서 이번 시즌에 체결한 지원 약정을 뺀 재원을 자동 지원으로 설정된 연동 구단에 나눠 자본 지원 약정으로 체결합니다. 구단별 상한은 시즌당 원본 잔고의 20%이며, 누적 지원이 많을수록 효과가 줄어듭니다.</p>
  <div className="club-numbers support-numbers"><span>연속 흑자 시즌<b>{st.streak} / {SUPPORT_RULES.periods}</b></span><span>최근 1년 손익<b>{money(st.yearProfit)}</b></span><span>필요 현금 보유<b>{s.sandbox?'샌드박스 면제':money(st.reserve)}</b></span><span>이번 시즌 지원 재원<b>{money(st.pool)}</b></span><span>누적 지원<b>{money(paid)}</b></span><span>그룹 평가 자산 반영<b>{money(value)}</b></span><span>모기업 배당 수령 누계<b>{money(s.dividends?.total||0)}</b></span></div>
  <p className="career-note">자동 지원 약정은 직접 체결한 약정과 같이 구단 게임에서 이행을 수령하거나 거절하며, 52주 안에 수령하지 않으면 만료됩니다. 구단주 커리어의 구단은 흑자 시즌을 결산할 때 시즌 순이익의 30%(운영비 3개월분을 남기는 한도)를 모기업 배당으로 지급하고, 스포츠 엠파이어는 연결된 저장을 읽을 때 배당마다 한 번만 그룹 현금에 넣습니다.</p>
 </section>;}
function SupportRow({s,l,off,onSupport}:{s:State;l:Link;off:boolean;onSupport:(id:string,value:'auto'|'off')=>void}){const r=s.support?.links?.[l.id],auto=r?.policy!=='off';
 return <div className="support-row" data-support={l.id}><small>모기업 지원 {auto?'자동':'끔'} · 누적 {money(r?.paid||0)} · 평가가치 반영 {money(r?.value||0)} · 모기업 배당 {money(s.dividends?.byLink?.[l.id]||0)} · 시즌 상한 {money(supportCap(l))}{l.status?' · 연결 확인 전까지 일시 중지':''}</small><Button variant="outline" disabled={off} onClick={()=>onSupport(l.id,auto?'off':'auto')}>{auto?'지원 끄기':'자동 지원 켜기'}</Button></div>;}
export function CareerLinks({profile,setProfile,locked,careers,onUnlink,onSupport}:{profile:Profile;setProfile:(fn:(old:Profile|null)=>Profile|null)=>void;locked:boolean;careers:ReturnType<typeof useLocalCareers>;onUnlink:(id:string)=>void;onSupport:(id:string,value:'auto'|'off')=>void}){
 const s=profile.state,[picked,setPicked]=useState<Set<string>>(new Set()),[file,setFile]=useState<{name:string;list:Candidate[]}|null>(null),[filePicked,setFilePicked]=useState<Set<string>>(new Set()),[busy,setBusy]=useState(false);
 const linked=new Set(s.links.map(l=>l.id)),flip=(set:Set<string>,id:string)=>{const n=new Set(set);if(n.has(id))n.delete(id);else n.add(id);return n;};
 async function link(data:Record<string,unknown>){setBusy(true);try{const d=await post({...data,action:'link',mode:s.sandbox?'sandbox':'normal',revision:profile.revision});setProfile(old=>({...d.profile,account:old?.account}));const n=Number(data.count);toast.success(`구단주 커리어 ${n}개를 연결했습니다.`);return true;}catch(e){toast.error((e as Error).message);if((e as {status?:number}).status===409)void careers.scan(true);return false;}finally{setBusy(false);}}
 async function readFile(f:File|undefined){if(!f)return;try{const games=await verifiedGames(unifiedGames(JSON.parse(await f.text())));const list=careerCandidates(games,!!s.sandbox,nameOf);setFile({name:f.name,list});setFilePicked(new Set());if(!list.length)toast.info('파일에서 구단주 커리어를 찾지 못했습니다.');}catch(e){setFile(null);toast.error(e instanceof SyntaxError?'공개판 통합 세이브 파일(.lpsave.json)이 아닙니다.':(e as Error).message);}}
 const off=locked||busy;
 return <>
  <div className="connection-intro"><ShieldCheck size={21}/><p>구단주 커리어는 이 기기에 있는 다른 매니저 게임의 세이브나 통합 세이브 파일(.lpsave.json)에서 읽어 옵니다. 계정이나 인터넷 연결은 쓰지 않으며, 스포츠 엠파이어는 원본 세이브를 바꾸지 않습니다.</p></div>
  <section className="panel mt" data-section="device"><div className="panel-heading"><h2>이 기기의 구단주 커리어</h2><Button variant="outline" disabled={careers.reading} onClick={()=>void careers.scan(true)}><RefreshCw size={14}/>세이브 다시 읽기</Button></div>
   {careers.available===false?<p className="career-note">이 실행 환경에서는 기기 세이브를 읽을 수 없습니다. 통합 세이브 파일을 선택하세요.</p>:careers.candidates.length?<><Choices list={careers.candidates} linked={linked} picked={picked} toggle={id=>setPicked(p=>flip(p,id))}/><div className="career-actions"><Button disabled={off||!picked.size} onClick={async()=>{const ids=[...picked];if(await link({source:'device',ids,count:ids.length}))setPicked(new Set());}}><Link2 size={15}/>선택한 커리어 연결</Button></div></>:<p className="career-note">{careers.available===null?'세이브를 읽는 중입니다.':'이 기기의 세이브에서 구단주 커리어를 찾지 못했습니다. 다른 매니저 게임에서 구단주 모드로 저장하면 여기에 표시됩니다.'}</p>}
  </section>
  <section className="panel mt" data-section="file"><div className="panel-heading"><h2>통합 세이브 파일에서 가져오기</h2><label className="file-button"><FileUp size={14}/>파일 선택<input type="file" accept=".json,application/json" hidden onChange={e=>{const f=e.target.files?.[0];e.target.value='';void readFile(f);}}/></label></div>
   <p className="career-note">다른 기기의 세이브나 드라이브에 보관한 통합 세이브 파일(.lpsave.json)을 고르세요. 파일의 구단주 커리어를 연결할 수 있으며, 파일 자체는 이 기기의 다른 게임 세이브에 적용되지 않습니다.</p>
   {file&&!!file.list.length&&<><Choices list={file.list} linked={linked} picked={filePicked} toggle={id=>setFilePicked(p=>flip(p,id))}/><div className="career-actions"><Button disabled={off||!filePicked.size} onClick={async()=>{const chosen=file.list.filter(c=>filePicked.has(c.id));if(await link({source:'file',careers:chosen,count:chosen.length}))setFilePicked(new Set());}}><Link2 size={15}/>선택한 커리어 연결</Button></div></>}
  </section>
  <section className="panel mt" data-section="linked"><div className="panel-heading"><h2>연결된 저장</h2><span className="badge">구단주 전용</span></div>{s.links.length?<div className="linked-list">{s.links.map((l:Link)=>{const origin=linkOrigin(l);return <article key={l.id} data-link={l.id}><div className="linked-title"><LinkedCrest game={l.game} s={l.snapshot}/><div><Snapshot s={l.snapshot}/>{!!l.snapshot.affiliates?.length&&<small>그룹 계열 {l.snapshot.affiliates.map(a=>a.name).join(' · ')}</small>}</div><span className="badge">{origin==='device'?'이 기기':origin==='file'?'통합 세이브 파일':'이전 온라인 연결'}</span><span className="linked-balance">{l.snapshot.currency==='EUR'?'€':'$'}{(l.snapshot.budget/1e6).toFixed(2)}M</span></div>
    {l.status==='missing'&&<p className="career-warning">원본 슬롯을 이 기기에서 찾지 못했습니다. 마지막으로 읽은 정보를 표시합니다.</p>}{l.status==='changed'&&<p className="career-warning">원본 슬롯이 다른 구단을 운영 중입니다. 다시 연결하거나 연결을 해제하세요.</p>}{origin==='online'&&<p className="career-warning">이전 온라인 연동으로 만든 연결입니다. 갱신되지 않습니다.</p>}<SupportRow s={s} l={l} off={off} onSupport={onSupport}/>
    <div className="linked-footer"><small>확인 {new Date(l.syncedAt).toLocaleString(currentLocale())} · 원본 잔고</small><div className="row"><Button variant="ghost" disabled={off} onClick={()=>onUnlink(l.id)}>연결 해제</Button></div></div></article>;})}</div>:<p className="career-note">연결된 구단주 세이브가 없습니다.</p>}</section>
  <div className="connect-grid mt">{GAMES.map(g=><article className="panel connect-card" key={g.id} data-game={g.id}><div className="row between"><span className="sport-badge" style={{color:g.color,borderColor:g.color+'55',background:g.color+'0b'}}>{g.code}</span><span className="muted">{g.sport}</span></div><h2>{g.name}</h2><p>{s.links.filter(l=>l.game===g.id).length}개 커리어 연결됨</p></article>)}</div>
  {!!s.links.length&&<SupportPanel s={s}/>}
  <p className="fine-note">모기업 재정 지원은 스포츠 엠파이어 장부에만 기록되며 원본 세이브를 바꾸지 않습니다. 연결을 해제하면 지원이 끝나고, 지급 기록은 남습니다. 이 기기의 세이브에서 연결한 커리어는 원본 게임에서 저장하면 자동으로 갱신되고, 파일에서 연결한 커리어는 새 파일을 가져오면 갱신됩니다. 터치라인은 EUR, 나머지는 USD로 표시합니다.</p>
 </>;
}
