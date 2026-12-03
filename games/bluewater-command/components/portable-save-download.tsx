'use client';
import { useEffect, useState } from 'react';

export type PortableSaveProps = {
  activeSlot?: number;
  mode?: 'player' | 'sandbox';
  beforeExport?: () => Promise<void>;
  blocked?: boolean;
};

const labels: Record<string, string> = {
  "ko": "홈페이지에서 세이브 다운로드",
  "en": "Download saves on the homepage",
  "es": "Descargar partidas en la página principal",
  "ja": "ホームページでセーブをダウンロード",
  "zh": "前往主页下载存档",
  "de": "Spielstände auf der Startseite herunterladen",
  "fr": "Télécharger les sauvegardes sur la page d’accueil"
};

export function PortableSaveDownload({ beforeExport, blocked }: PortableSaveProps) {
  const [locale, setLocale] = useState('ko');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  useEffect(() => {
    const update = () => setLocale((document.documentElement.lang || navigator.language).split('-')[0]);
    const observer = new MutationObserver(update);
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] });
    update();
    return () => observer.disconnect();
  }, []);
  async function visitHome() {
    if (blocked || busy) return;
    setBusy(true);
    setError('');
    const tab = window.open('about:blank', '_blank');
    if (tab) tab.opener = null;
    try {
      await beforeExport?.();
      if (tab) tab.location.replace(new URL('/downloads', window.location.origin).href);
      else window.location.assign('/downloads');
    } catch (cause) {
      tab?.close();
      setError(cause instanceof Error ? cause.message : String(cause));
    } finally { setBusy(false); }
  }
  return <><button type="button" disabled={blocked || busy} onClick={visitHome}>{labels[locale] || labels.en}</button>
    {error && <p role="alert">{error}</p>}</>;
}
