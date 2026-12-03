'use client';
import {useState} from 'react';
import {publicSavePage} from '@/lib/public-downloads';

export type PortableSaveProps = {
  activeSlot?: number;
  mode?: 'player' | 'sandbox';
  beforeExport?: () => Promise<void>;
  blocked?: boolean;
};

export function PortableSaveDownload({beforeExport, blocked = false}: PortableSaveProps) {
  const [busy, setBusy] = useState(false);
  const [prepared, setPrepared] = useState(false);
  const [error, setError] = useState('');
  async function save() {
    if (busy || blocked || !beforeExport) return;
    setBusy(true);
    setError('');
    try {
      await beforeExport();
      setPrepared(true);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : '저장하지 못했습니다.');
    } finally {
      setBusy(false);
    }
  }
  if (!beforeExport || prepared) return <a href={publicSavePage} target="_top">홈페이지에서 세이브 다운로드</a>;
  return <><button type="button" onClick={save} disabled={busy || blocked}>{busy ? '저장 중…' : '세이브 다운로드 준비'}</button>
    {error && <p role="alert">{error}</p>}</>;
}
