'use client';
import {useEffect, useId, useRef, useState, useSyncExternalStore} from 'react';
import {Volume2, VolumeX} from 'lucide-react';
import {defaults, soundtrack} from '@/lib/soundtrack';
import './sound-control.css';

const WORDS: Record<string, [sound: string, on: string, music: string, voice: string, fx: string, captions: string]> = {
 ko: ['소리', '소리 켜기', '음악', '대사', '효과음', '대사 자막'],
 en: ['Sound', 'Sound on', 'Music', 'Voices', 'Effects', 'Subtitles'],
 de: ['Ton', 'Ton an', 'Musik', 'Stimmen', 'Effekte', 'Untertitel'],
 fr: ['Son', 'Activer le son', 'Musique', 'Voix', 'Effets', 'Sous-titres'],
 es: ['Sonido', 'Activar sonido', 'Música', 'Voces', 'Efectos', 'Subtítulos'],
 ja: ['サウンド', 'サウンドを有効にする', '音楽', 'ボイス', '効果音', '字幕'],
 zh: ['声音', '开启声音', '音乐', '语音', '音效', '字幕'],
};
const words = (locale: string) => WORDS[locale.toLowerCase().split('-')[0]] ?? WORDS.en;
const useVolume = () => useSyncExternalStore(soundtrack.watch, () => soundtrack.volume, () => defaults);

/** Header button with the three volume faders. `fx` is false in a game that has no effects of its own. */
export function SoundControl({locale, fx = true, className = ''}: {locale: string; fx?: boolean; className?: string}) {
 const v = useVolume(), w = words(locale), id = useId(), box = useRef<HTMLDivElement>(null), [open, setOpen] = useState(false);
 useEffect(() => {
  if (!open) return;
  const away = (e: PointerEvent) => { if (!box.current?.contains(e.target as Node)) setOpen(false); };
  const esc = (e: KeyboardEvent) => { if (e.key === 'Escape') setOpen(false); };
  addEventListener('pointerdown', away); addEventListener('keydown', esc);
  return () => { removeEventListener('pointerdown', away); removeEventListener('keydown', esc); };
 }, [open]);
 const fader = (key: 'music' | 'voice' | 'fx', label: string) => <label key={key}><span>{label}</span><input type="range" min={0} max={100} step={5} value={Math.round(v[key] * 100)} disabled={!v.on} onChange={e => soundtrack.set({[key]: Number(e.target.value) / 100})}/><output>{Math.round(v[key] * 100)}</output></label>;
 return <div ref={box} className={`sound-control ${className}`} data-no-translate>
  <button type="button" aria-expanded={open} aria-controls={id} aria-label={w[0]} title={w[0]} onClick={() => setOpen(o => !o)}>{v.on ? <Volume2 size={18}/> : <VolumeX size={18}/>}</button>
  {open && <div id={id} className="sound-panel" role="group" aria-label={w[0]}>
   <label className="sound-switch"><input type="checkbox" checked={v.on} onChange={e => soundtrack.set({on: e.target.checked})}/><span>{w[1]}</span></label>
   {fader('music', w[2])}{fader('voice', w[3])}{fx && fader('fx', w[4])}
   <label className="sound-switch"><input type="checkbox" checked={v.captions} onChange={e => soundtrack.set({captions: e.target.checked})}/><span>{w[5]}</span></label>
  </div>}
 </div>;
}

/** The spoken line, in writing. It never takes a click away from the game underneath. */
export function SoundCaption({locale}: {locale: string}) {
 const v = useVolume(), c = useSyncExternalStore(soundtrack.watch, () => soundtrack.subtitle, () => null);
 return <div className="sound-caption" aria-live="off" lang={locale} data-no-translate>{c && v.on && v.captions && v.voice > 0 && <p>{c.who && <b>{c.who}</b>}{c.text}</p>}</div>;
}
