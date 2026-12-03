'use client';
import {PortableSaveDownload, type PortableSaveProps} from './portable-save-download';
import {isPortable} from '@/lib/portable-mode';

export function PortableDownload({enabled, ...saveProps}: {enabled: boolean} & PortableSaveProps) {
  return enabled && !isPortable() ? <PortableSaveDownload {...saveProps}/> : null;
}
