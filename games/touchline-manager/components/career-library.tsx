'use client';
import { useRef, useState } from 'react';
import { Cloud, CloudCheck, CloudOff, FolderOpen, Loader2, Plus, RefreshCw, Trash2, Upload } from 'lucide-react';
import { toast } from 'sonner';
import { currentLocale } from './language-provider';
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle } from '@/components/ui/alert-dialog';
import { deserializeSave, readSlots, validateGame, type Slot } from '@/lib/saves';
import type { Careers } from '@/lib/use-cloud-careers';
import type { CloudSlot } from '@/lib/cloud-types';
import { careerOf, nationName } from '@/lib/career';

export function SaveIndicator({ careers: c, onSave }: { careers: Careers; onSave: () => void }) {
  const label = { saved: '웹 저장 완료', dirty: '저장 대기 중', saving: '웹에 저장 중', error: '저장 재시도', conflict: '저장 충돌 확인' }[c.status];
  const Icon = c.status === 'saving' ? Loader2 : c.status === 'saved' ? CloudCheck : c.status === 'error' || c.status === 'conflict' ? CloudOff : Cloud;
  return <button className={'cloud-status ' + c.status} onClick={onSave} disabled={c.busy || c.status === 'saving'} title={c.active ? `슬롯 ${c.active.slot} · 마지막 저장 ${new Date(c.active.savedAt).toLocaleString(currentLocale())}` : '기기 저장'}><Icon size={15} className={c.status === 'saving' ? 'animate-spin' : ''}/><span aria-live="polite">{label}</span></button>;
}

export function SaveProblem({ careers: c }: { careers: Careers }) {
  const [confirm, setConfirm] = useState(false);
  if (!c.problem) return null;
  return <><div className="save-problem" role="alert"><CloudOff size={20}/><div><b>{c.status === 'conflict' ? '다른 기기의 저장이 발견되었습니다' : '아직 웹에 저장되지 않았습니다'}</b><p>{c.problem} 현재 진행상황은 이 화면에 유지됩니다.</p></div>{c.status === 'conflict' ? <div className="save-recovery"><button className="secondary" disabled={c.busy || c.slots.length >= 5} onClick={() => { if (c.g) void c.create({ ...c.g, title: c.g.title + ' (복구 사본)' }, false).then(() => toast.success('현재 진행을 새 슬롯에 저장했습니다.')).catch(e => toast.error(e.message)); }}>현재 진행을 새 슬롯에 저장</button><button className="secondary" disabled={c.busy} onClick={() => setConfirm(true)}>웹의 최신 저장 불러오기</button></div> : <button className="secondary" disabled={c.busy} onClick={() => void c.save().catch(e => toast.error(e.message))}>다시 저장</button>}</div><AlertDialog open={confirm} onOpenChange={setConfirm}><AlertDialogContent><AlertDialogHeader><AlertDialogTitle>웹의 최신 저장으로 돌아갈까요?</AlertDialogTitle><AlertDialogDescription>이 화면의 미저장 진행은 사라지고 웹에 저장된 최신 진행으로 바뀝니다. 현재 진행을 보관하려면 빈 슬롯에 먼저 저장하세요.</AlertDialogDescription></AlertDialogHeader><AlertDialogFooter><AlertDialogCancel>취소</AlertDialogCancel><AlertDialogAction onClick={() => { if (c.active) void c.switchSlot(c.active.slot, true).catch(e => toast.error(e.message)); }}>최신 저장 불러오기</AlertDialogAction></AlertDialogFooter></AlertDialogContent></AlertDialog></>;
}

export function CareerLibrary({ careers: c, onNew, onLoaded, onPause }: { careers: Careers; onNew: (slot?: number) => void; onLoaded: () => void; onPause: () => void }) {
  const input = useRef<HTMLInputElement>(null);
  const [deleting, setDeleting] = useState<CloudSlot | null>(null), [legacy, setLegacy] = useState<Slot[] | null>(null), [importing, setImporting] = useState(false);
  const disabled = c.busy || importing, full = c.slots.length >= 5;
  async function importFiles(files: FileList | null) {
    if (!files) return;
    onPause(); setImporting(true); let remaining = 5 - c.slots.length, count = 0;
    for (const file of Array.from(files)) {
      if (!remaining) { toast.warning('5개 슬롯이 모두 찼습니다. 남은 파일은 가져오지 않았습니다.'); break; }
      try {
        if (file.size > 100_000_000) throw Error('100MB 이하의 저장 파일만 지원합니다.');
        await c.create(await deserializeSave(await file.text())); remaining--; count++;
      } catch (e) { toast.error(`${file.name}: ${(e as Error).message}`); }
    }
    if (count) toast.success(`${count}개 커리어를 웹 슬롯에 저장했습니다.`);
    setImporting(false); if (input.current) input.current.value = '';
  }
  return <><input ref={input} className="sr-only" type="file" multiple accept=".json,.touchline.json,application/json" aria-label="기존 저장 파일 가져오기" onChange={e => void importFiles(e.target.files)}/>
    {c.startWarning&&<div className="save-problem" role="alert"><CloudOff size={20}/><p>{c.startWarning}</p></div>}
    <div className="save-info"><Cloud size={24}/><div><b>당신의 커리어, 언제든 이어서</b><p>이 기기에 최대 5개의 커리어를 저장해 이어갈 수 있습니다. 전술·이적·시즌·경기 중간 진행까지 자동 저장됩니다.</p></div><span className="slot-total">{c.slots.length}<small> / 5</small></span></div>
    <div className="cloud-account"><span><CloudCheck size={15}/>{c.account?.displayName}</span><div><button className="text-link" disabled={disabled} onClick={() => void c.refresh().then(() => toast.success('저장 목록을 새로고침했습니다.')).catch(e => toast.error(e.message))}><RefreshCw size={14}/>목록 새로고침</button><button className="secondary" disabled={disabled || full} onClick={() => input.current?.click()}><Upload size={15}/>기존 파일 가져오기</button></div></div>
    <div className="slots-grid">{Array.from({ length: 5 }, (_, i) => i + 1).map(number => {
      const slot = c.slots.find(s => s.slot === number);
      if (!slot) return <button key={number} className="new-slot" disabled={disabled} onClick={() => onNew(number)}><span className="small-label">SLOT {String(number).padStart(2, '0')}</span><Plus size={28}/><b>새로운 커리어</b><span>빈 슬롯에 새로운 여정을 시작하세요.</span></button>;
      const current = c.active?.slot === number, game = current ? c.g : null;
      const liveMatch=game?.match||game?.career?.national?.match;
      const currentCareer=game?careerOf(game):null;const clubJob=currentCareer?currentCareer.clubJob:slot.clubJob;const nationalName=currentCareer?.nationalJob?nationName(currentCareer.nationalJob):game?null:slot.nationalName;
      const team = clubJob===null?undefined:(game?.teams || c.db?.leagues.flatMap(l => l.teams))?.find(t => t.id === slot.teamId);
      return <section className={'save-card panel ' + (current ? 'active' : '')} key={number}><div className="save-card-top"><span className="small-label">SLOT {String(number).padStart(2, '0')}</span><div className="save-slot-top-actions">{current && <span className="active-pill">플레이 중</span>}<button className="icon-button" disabled={disabled} aria-label={`슬롯 ${number} 삭제`} onClick={() => { onPause(); setDeleting(slot); }}><Trash2 size={16}/></button></div></div><div className="saved-club"><span className="slot-emblem">{team?.abbr || slot.teamName.slice(0, 3)}</span><div><h2>{game?.title || slot.title}</h2><p>{game ? (careerOf(game).clubJob ? team?.name : careerOf(game).nationalJob ? nationName(careerOf(game).nationalJob!)+' 국가대표' : '미취임') : slot.teamName} · {game?.manager || slot.manager}</p><small className="career-save-mode">{(currentCareer?.mode||slot.mode)==='owner'?'구단주':'감독'}{nationalName&&clubJob?' · '+nationalName+' 겸임':''}{(currentCareer?.sandbox??slot.sandbox)?' · 개발자 샌드박스':''}</small></div></div><dl><div><dt>시즌</dt><dd>{game?.year || slot.year}/{String((game?.year || slot.year) + 1).slice(-2)}</dd></div><div><dt>진행 날짜</dt><dd>{game?.day || slot.day}</dd></div><div><dt>진행</dt><dd>{(game?.round ?? slot.round) + 1}R{(game ? liveMatch?.minute != null : slot.matchMinute != null) ? ` · 경기 ${game ? liveMatch!.minute : slot.matchMinute}분` : ''}</dd></div><div><dt>마지막 웹 저장</dt><dd>{new Date(slot.savedAt).toLocaleString(currentLocale(), { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })}</dd></div></dl><div className="save-card-actions">{current ? <><SaveIndicator careers={c} onSave={() => { onPause(); void c.save().then(() => toast.success('웹 저장을 완료했습니다.')).catch(e => toast.error(e.message)); }}/><button className="primary" disabled={disabled} onClick={onLoaded}>계속 플레이</button></> : <button className="primary full" disabled={disabled} onClick={() => { onPause(); void c.switchSlot(number).then(() => { onLoaded(); toast.success('커리어를 불러왔습니다.'); }).catch(e => toast.error(e.message)); }}><FolderOpen size={15}/>불러오기</button>}</div></section>;
    })}</div>
    <p className="data-note">{full ? '슬롯 5개를 모두 사용 중입니다. 새 커리어를 만들거나 파일을 가져오려면 슬롯 하나를 삭제하세요. ' : ''}경기 중에는 15초마다, 진행을 멈추면 곧바로 자동 저장합니다. 종료 전 ‘웹 저장 완료’를 확인하세요.</p>
    <div className="legacy-saves"><button className="text-link" disabled={disabled} onClick={() => void readSlots().then(setLegacy).catch(() => toast.error('이 기기의 이전 저장을 읽을 수 없습니다. 파일 가져오기를 사용하세요.'))}>이 기기의 이전 저장 확인<FolderOpen size={14}/></button>{legacy && <div>{legacy.length ? legacy.map(s => <div className="legacy-row" key={s.id}><span><b>{s.game.title}</b><small>{s.game.day} · {s.game.manager}</small></span><button className="secondary" disabled={disabled || full} onClick={() => { onPause(); void c.create(validateGame(s.game)).then(() => { setLegacy(old => old?.filter(x => x.id !== s.id) || []); toast.success('이전 진행을 웹 슬롯으로 가져왔습니다.'); }).catch(e => toast.error(e.message)); }}>웹 슬롯으로 가져오기</button></div>) : <p className="data-note">이 기기에 가져올 이전 저장이 없습니다.</p>}</div>}</div>
    <AlertDialog open={!!deleting} onOpenChange={open => { if (!open) setDeleting(null); }}><AlertDialogContent><AlertDialogHeader><AlertDialogTitle>슬롯 {deleting?.slot}을 삭제할까요?</AlertDialogTitle><AlertDialogDescription>‘{deleting?.title}’ 커리어를 삭제합니다. 삭제 후에는 복구할 수 없으며, 빈 슬롯에 새 커리어를 저장할 수 있습니다.</AlertDialogDescription></AlertDialogHeader><AlertDialogFooter><AlertDialogCancel>취소</AlertDialogCancel><AlertDialogAction onClick={() => { if (deleting) void c.remove(deleting).then(() => toast.success('슬롯을 삭제했습니다.')).catch(e => toast.error(e.message)); }}>슬롯 삭제</AlertDialogAction></AlertDialogFooter></AlertDialogContent></AlertDialog>
  </>;
}
