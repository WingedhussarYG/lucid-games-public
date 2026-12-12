'use client';
import { launchMode, acceptsSlotMode, assureSlotMode } from '@/lib/portable-mode';

import {syncMedia} from './media-adapter';
import {HttpError,requestJson} from './http-json';
import { useCallback, useEffect, useRef, useState, type SetStateAction } from 'react';
import {advanceRealtime,type MatchCommand} from './match-clock';
import type { Database, Game } from './game';
import type { CloudSlot, SaveStatus } from './cloud-types';
import { encodeGame, validateGame } from './saves';
import {applyGameDelta,type GameDelta} from './game-delta';
import {modGame,modDatabase} from './mod-hooks';

class CloudError extends HttpError {}
async function api<T>(path='',init:RequestInit={}):Promise<T>{
 try{
  const safe=!init.method||init.method==='GET'||init.method==='PUT'||init.method==='POST'&&/^\/[1-5]\/match$/.test(path);
  const body=await requestJson<any>('/api/saves'+path,{...init,headers:{'X-Gridiron-Save':'1',...init.headers}},safe?3:0);

  return body as T;
 }catch(error){if(error instanceof HttpError)throw new CloudError(error.message,error.status,error.retryable);throw error;}
}
type Account = { displayName: string; isDeveloper: boolean };
export function useCloudCareers() {
  const [db, setDb] = useState<Database | null>(null), [g, stateGame] = useState<Game | null>(null);
  const [slots, setSlots] = useState<CloudSlot[]>([]), [active, setActive] = useState<CloudSlot | null>(null);
  const [account, setAccount] = useState<Account | null>(null), [ready, setReady] = useState(false);
  const [error, setError] = useState(''), [authRequired, setAuthRequired] = useState(false);
  const [status, stateStatus] = useState<SaveStatus>('saved'), [problem, setProblem] = useState(''), [busy, setBusy] = useState(false);
  const clockDerived=useRef(false);
  const simulating=useRef(false);
  const retryWrite=useRef<{game:Game;slot:CloudSlot;operation:string}|null>(null);
  useEffect(()=>{const changed=(e:Event)=>{const d=(e as CustomEvent).detail;if(d?.slot===activeRef.current?.slot)simulating.current=!!d.active;};window.addEventListener('suite:simulation',changed);return()=>window.removeEventListener('suite:simulation',changed);},[]);
  const gameRef = useRef<Game | null>(null), savedRef = useRef<Game | null>(null), activeRef = useRef<CloudSlot | null>(null);
  const statusRef = useRef<SaveStatus>('saved'), busyRef = useRef(false), writes = useRef<Promise<void>>(Promise.resolve()), inFlight = useRef(0);
  const setStatus = useCallback((next: SaveStatus) => { statusRef.current = next; stateStatus(next); }, []);
  const remember = useCallback((slot: CloudSlot) => setSlots(old => [...old.filter(s => s.slot !== slot.slot), slot].sort((a, b) => a.slot - b.slot)), []);
  const activate = useCallback((game: Game, slot: CloudSlot) => {
    assureSlotMode(slot);game=modGame(game);
    syncMedia(game);
    retryWrite.current=null;clockDerived.current=false;gameRef.current = savedRef.current = game; activeRef.current = slot;
    stateGame(game); setActive(slot); setStatus('saved'); setProblem(''); remember(slot);
  }, [remember, setStatus]);
  const setG = useCallback((value: SetStateAction<Game | null>) => {
    if (busyRef.current) return;
    const next = typeof value === 'function' ? value(gameRef.current) : value;
    if(next)syncMedia(next);
    clockDerived.current=false;gameRef.current = next; stateGame(next);
    if (next !== savedRef.current && statusRef.current !== 'conflict') setStatus('dirty');
  }, [setStatus]);
  useEffect(()=>{const tick=()=>{if(busyRef.current||statusRef.current==='conflict'||!gameRef.current)return;const old=gameRef.current,next=advanceRealtime(old);if(next!==old){clockDerived.current=statusRef.current==='saved'||clockDerived.current;gameRef.current=next;stateGame(next);}};const timer=setInterval(tick,120);document.addEventListener('visibilitychange',tick);return()=>{clearInterval(timer);document.removeEventListener('visibilitychange',tick);};},[]);
  const refresh = useCallback(async () => {
    const result = await api<{ slots: CloudSlot[]; account: Account }>();
    setSlots(result.slots); setAccount(result.account); return result.slots;
  }, []);
  useEffect(() => {
    let cancelled = false;
    async function boot() {
      try {
        const [data, result] = await Promise.all([
          fetch('/data/football.json').then(r => { if (!r.ok) throw Error('선수단 데이터를 불러오지 못했습니다.'); return r.json() as Promise<Database>; }),
          api<{ slots: CloudSlot[]; account: Account }>().catch(e => { if (e instanceof CloudError && e.status === 401) return null; throw e; }),
        ]);
        if (cancelled) return;
        setDb(modDatabase(data));
        if (!result) { setAuthRequired(true); setReady(true); return; }
        setSlots(result.slots); setAccount(result.account);
        const requestedSlot=Number(new URLSearchParams(window.location.search).get('empireSlot'));
const eligible=result.slots.filter(acceptsSlotMode);
        const latest = (requestedSlot ? eligible.find(s=>s.slot===requestedSlot&&s.mode==='owner') : undefined) ?? [...eligible].sort((a, b) => b.savedAt.localeCompare(a.savedAt))[0];
        if (latest) {
          const loaded = await api<{ game: Game; slot: CloudSlot }>(`/${latest.slot}`);
          if (cancelled) return;
          activate(validateGame(loaded.game), loaded.slot);
        }
        setReady(true);
      } catch (e) { if (!cancelled) setError((e as Error).message); }
    }
    void boot(); return () => { cancelled = true; };
  }, [activate]);
  // Serialize writes so a slower save cannot overwrite a newer snapshot.
  const save = useCallback((): Promise<void> => {
    inFlight.current++;
    const work = writes.current.catch(() => {}).then(async () => {
      // Retain the operation ID across long disconnections, including a lost success response.
      const attempts=retryWrite.current?2:1;
      for(let i=0;i<attempts;i++){
       const pending=retryWrite.current,game=pending?.game||gameRef.current,slot=pending?.slot||activeRef.current;
       if(!game||!slot||game===savedRef.current||clockDerived.current&&statusRef.current==='saved')return;
       if(statusRef.current==='conflict')throw Error('다른 기기의 저장과 충돌했습니다. 아래 복구 방법을 선택하세요.');
       const operation=pending?.operation||crypto.randomUUID();retryWrite.current={game,slot,operation};
       setStatus('saving');setProblem('');
       try{

        const result=await api<{slot:CloudSlot}>(`/${slot.slot}`,{method:'PUT',headers:{'Content-Type':'application/json','If-Match':slot.revision,'X-Gridiron-Operation':operation},body:encodeGame(game)});
        retryWrite.current=null;
        if(activeRef.current?.slot===slot.slot){activeRef.current=result.slot;setActive(result.slot);savedRef.current=game;setStatus(gameRef.current===game?'saved':'dirty');}
        remember(result.slot);
       }catch(e){const conflict=e instanceof CloudError&&(e.status===409||e.status===404);setStatus(conflict?'conflict':'error');setProblem((e as Error).message);throw e;}
      }
    }).finally(() => { inFlight.current--; });
    writes.current = work; return work;
  }, [remember, setStatus]);
  useEffect(() => {
    if (!g || !active || status !== 'dirty') return;
    const timer = setTimeout(() => { if (!simulating.current && !busyRef.current && !inFlight.current) void save().catch(() => {}); }, 1500);
    return () => clearTimeout(timer);
  }, [g, active, status, save]);
  useEffect(() => {
    const checkpoint = () => { if (!simulating.current && !busyRef.current && !inFlight.current && ['dirty','error'].includes(statusRef.current)) void save().catch(() => {}); };
    const timer = setInterval(checkpoint, 15_000);
    const online = () => { if (!simulating.current && !busyRef.current && !inFlight.current && statusRef.current === 'error') void save().catch(() => {}); };
    const warn = (e: BeforeUnloadEvent) => { if (gameRef.current !== savedRef.current && !clockDerived.current || busyRef.current) { e.preventDefault(); e.returnValue = ''; } };
    const hidden = () => { if (document.hidden) checkpoint(); };
    window.addEventListener('online', online); window.addEventListener('beforeunload', warn); document.addEventListener('visibilitychange', hidden);
    return () => { clearInterval(timer); window.removeEventListener('online', online); window.removeEventListener('beforeunload', warn); document.removeEventListener('visibilitychange', hidden); };
  }, [save]);
  const exclusive = useCallback(async <T,>(fn: () => Promise<T>) => {
    if (busyRef.current) throw Error('저장 작업이 끝날 때까지 기다려 주세요.');
    busyRef.current = true; setBusy(true);
    try { return await fn(); } finally { busyRef.current = false; setBusy(false); }
  }, []);
  const switchSlot = useCallback((slot: number, discard = false) => exclusive(async () => {
    if (!discard) await save(); else await writes.current.catch(() => {});
    const loaded = await api<{ game: Game; slot: CloudSlot }>(`/${slot}`);
    activate(validateGame(loaded.game), loaded.slot);
  }), [activate, exclusive, save]);
  const create = useCallback((game: Game, preserveCurrent = true, preferredSlot?: number) => exclusive(async () => {
    if (preserveCurrent) await save(); else await writes.current.catch(() => {});
    try {
      game=modGame(game);
      const result = await api<{ slot: CloudSlot }>(preferredSlot ? `?slot=${preferredSlot}` : '', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: encodeGame(game) });
      activate(game, result.slot); return result.slot;
    } catch (e) { await refresh().catch(() => {}); throw e; }
  }), [activate, exclusive, refresh, save]);
  const remove = useCallback((slot: CloudSlot) => exclusive(async () => {
    assureSlotMode(slot);
    // Stop pending saves before deleting the active slot. Revision comparison protects other devices.
    await writes.current.catch(() => {});
    const revision = activeRef.current?.slot === slot.slot ? activeRef.current.revision : slot.revision;
    await api(`/${slot.slot}`, { method: 'DELETE', headers: { 'If-Match': revision } });
    if (activeRef.current?.slot === slot.slot) {
      gameRef.current = savedRef.current = null; activeRef.current = null;
      stateGame(null); setActive(null); setStatus('saved'); setProblem('');
    }
    setSlots(old => old.filter(s => s.slot !== slot.slot));
  }), [exclusive, setStatus]);
  const recruitSandbox = useCallback((playerId: string) => exclusive(async () => {
    await save();
    const slot=activeRef.current;if(!slot)throw Error('활성 슬롯이 없습니다.');
    const result=await api<{game:Game;slot:CloudSlot}>(`/${slot.slot}/sandbox`, {method:'POST',headers:{'Content-Type':'application/json','If-Match':slot.revision},body:JSON.stringify({playerId})});
    activate(validateGame(result.game),result.slot);
  }), [exclusive, save, activate]);
  const supportCoupons=useCallback(async()=>{const slot=activeRef.current;if(!slot)return null;try{return await api<{available:boolean;issuer?:{company:string;week:number};coupons:import('./parent-support').CouponView[]}>(`/${slot.slot}/support`);}catch{return null;}},[]);
  const decideSupport=useCallback((id:string,decision:'claim'|'decline')=>exclusive(async()=>{
    await save();const slot=activeRef.current;if(!slot)throw Error('활성 슬롯이 없습니다.');
    try{const result=await api<{game:Game;slot:CloudSlot}>(`/${slot.slot}/support`,{method:'POST',headers:{'Content-Type':'application/json','If-Match':slot.revision},body:JSON.stringify({id,decision})});activate(validateGame(result.game),result.slot);}
    catch(error){if(error instanceof HttpError&&error.status===409){const latest=await api<{game:Game;slot:CloudSlot}>(`/${slot.slot}`);activate(validateGame(latest.game),latest.slot);}throw error;}
  }),[exclusive,save,activate]);
  const runMatch=useCallback((command:MatchCommand)=>exclusive(async()=>{
    await save();const slot=activeRef.current,base=savedRef.current;if(!slot||!base)throw Error('활성 슬롯이 없습니다.');
    try{
      const result=await api<{game?:Game;delta?:GameDelta;slot:CloudSlot}>(`/${slot.slot}/match`,{method:'POST',headers:{'Content-Type':'application/json','If-Match':slot.revision,'X-Gridiron-Delta':'1'},body:JSON.stringify(command)});
      if(result.delta){
        let next:Game;
        try{next=applyGameDelta(base,slot.revision,result.delta);}
        catch{
          // The command has already committed. Recover the authoritative save
          // without running the match command a second time.
          const latest=await api<{game:Game;slot:CloudSlot}>(`/${slot.slot}`);activate(validateGame(latest.game),latest.slot);return;
        }
        activate(next,result.slot);
      }else activate(validateGame(result.game),result.slot);
    }catch(error){if(error instanceof HttpError&&error.status===409){const latest=await api<{game:Game;slot:CloudSlot}>(`/${slot.slot}`);activate(validateGame(latest.game),latest.slot);}throw error;}
  }),[exclusive,save,activate]);
  return { runMatch, db, g, setG, slots, active, account, ready, error, authRequired, status, problem, busy, save, switchSlot, create, remove, refresh, recruitSandbox, supportCoupons, decideSupport };
}
export type Careers = ReturnType<typeof useCloudCareers>;
