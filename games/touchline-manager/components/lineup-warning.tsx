"use client";
import copy from '@/lib/data/health-copy.json';
import {useLanguage} from './language-provider';
export function LineupWarning({lineup}:{lineup:string[]}){const locale=useLanguage(),count=lineup.filter(Boolean).length;if(count===11)return null;const w=(copy as Record<string,Record<string,string>>)[locale]||copy['en-GB'];return <p role="status" className="red-text" style={{padding:'12px 20px',lineHeight:1.6}} translate="no">{w.shortLineup.replace('{count}',String(count))}</p>;}
