'use client';
import { PortableSaveDownload, type PortableSaveProps } from './portable-save-download';
import { isPortable } from '@/lib/portable-mode';

export function PortableDownload({ enabled, ...save }: { enabled: boolean } & PortableSaveProps) {
  if (!enabled || isPortable()) return null;
  return <PortableSaveDownload {...save} />;
}
