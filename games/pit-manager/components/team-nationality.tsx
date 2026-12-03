'use client';
import {useId,useMemo} from 'react';
import {useLanguage} from './language-provider';
import {TEAM_COUNTRIES,countryFlag} from '@/lib/team-nationality';

export function TeamNationality({value,onChange}:{value:string;onChange:(value:string)=>void}){
 const id=useId(),locale=useLanguage();
 const countries=useMemo(()=>{const names=new Intl.DisplayNames([locale],{type:'region'});return TEAM_COUNTRIES.map(code=>({code,name:names.of(code)??code})).sort((a,b)=>a.name.localeCompare(b.name,locale));},[locale]);
 return <div className="space-y-2"><label htmlFor={id} className="small muted">창단 팀 국적</label><select id={id} className="w-full h-10 rounded-md border border-input bg-background px-3 text-sm" value={value} onChange={e=>onChange(e.target.value)}>{countries.map(c=><option key={c.code} value={c.code}>{countryFlag(c.code)} {c.name}</option>)}</select><p className="small muted">새 팀의 국적을 선택하세요. 대체하는 기존 팀과 다른 국적으로 창단할 수 있습니다.</p></div>;
}
