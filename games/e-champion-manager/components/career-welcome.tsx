"use client";
import {ArrowRight,Check,FolderOpen,LoaderCircle,LogIn,Plus,RefreshCw,ShieldCheck} from 'lucide-react';
import {Button} from './ui/button';
import {recentSlots,signInLink,type CareerSlot} from '@/lib/career-flow';
import {useLanguage,localiseText,ProtectedText} from './language-provider';

type Props={user:{name:string}|null;slots:CareerSlot[];loading:boolean;busy:boolean;error:string;requestedSlot:string|null;onLoad:(slot:number)=>void;onRetry:()=>void;onNew:()=>void};
export function careerLabel(name:string){
 // Only generated career names have this suffix; custom names remain literal.
 // The club part is a catalogue identity, so the whole label goes through the '{0} 커리어' phrase.
 return name.endsWith(' 커리어')?localiseText(name):name;
}
export default function CareerWelcome({user,slots,loading,busy,error,requestedSlot,onLoad,onRetry,onNew}:Props){
 const locale=useLanguage(),ordered=recentSlots(slots),latest=ordered[0];
 return <section className="career-welcome" aria-busy={loading||busy}>
  <div className="welcome-copy">
   <span className="eyebrow">e-챔피언 매니저</span>
   <h1>당신의 팀.<br/><span>계속되는 시즌.</span></h1>
   <p>이 기기에 저장한 커리어를 이어서 플레이하세요.</p>
   <div className="welcome-benefits"><ShieldCheck size={18}/><span>저장 슬롯 5개 · 자동 저장</span></div>
  </div>
  <div className="welcome-account panel">
   {loading?<div className="welcome-loading" role="status"><LoaderCircle className="spin" size={32}/><h2>{user&&latest?'저장된 커리어를 불러오는 중…':'저장 슬롯 확인 중…'}</h2><p>저장된 게임이 있으면 최근 커리어부터 이어집니다.</p></div>:error?<div role="alert"><h2>커리어를 불러오지 못했습니다.</h2><p>{error}</p><Button onClick={onRetry} disabled={busy}><RefreshCw size={18}/> 다시 시도</Button><a className="welcome-login welcome-retry-login" href={signInLink(locale,requestedSlot)} target="_top">다시 연결</a></div>:!user?<>
    <div className="welcome-account-icon"><LogIn size={30}/></div><h2>저장 프로필</h2><p>기존 저장 게임을 먼저 불러옵니다.</p>
    <a className="welcome-login" href={signInLink(locale,requestedSlot)} target="_top"><LogIn size={20}/> 저장 프로필 <ArrowRight size={20}/></a>
    <Button variant="ghost" className="welcome-secondary" onClick={onNew}>새 커리어 시작</Button>
   </>:<>
    <div className="welcome-signed"><Check size={18}/><ProtectedText value={user.name}/><span>이 기기에 저장 중</span></div>
    <h2>{latest?'이어서 플레이':'첫 커리어를 시작하세요'}</h2><p>{latest?'최근 저장한 게임부터 불러옵니다. 다른 슬롯도 선택할 수 있습니다.':'아직 저장된 게임이 없습니다. 구단을 선택해 시즌을 시작하세요.'}</p>
    {latest&&<Button size="lg" className="welcome-resume" disabled={busy} onClick={()=>onLoad(latest.slot)}>{busy?<LoaderCircle className="spin" size={18}/>:<FolderOpen size={18}/>} 최근 커리어 불러오기 <ArrowRight size={18}/></Button>}
    <Button variant={latest?'outline':'default'} size="lg" onClick={onNew} disabled={busy}><Plus size={18}/> 새 커리어</Button>
   </>}
   {!loading&&user&&ordered.length>0&&<div className="welcome-slots" aria-label="저장된 커리어">{ordered.map((slot,i)=><button key={slot.slot} className="welcome-slot" disabled={busy} onClick={()=>onLoad(slot.slot)}><FolderOpen size={20}/><span><small>슬롯 {slot.slot}{i===0?' · 최근 저장':''}</small><strong><ProtectedText value={careerLabel(slot.name)}/></strong><time dateTime={slot.updated_at}>{new Date(slot.updated_at).toLocaleString(locale)}</time></span><ArrowRight size={18}/></button>)}</div>}
  </div>
 </section>;
}
