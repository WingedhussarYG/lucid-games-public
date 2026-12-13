"use client";
import registry from '../lib/public-bridge.json';
import {TeamName,InsideControl,isTeamIdentity,useTeamIdentity} from './team-links';
import {Fragment, isValidElement, cloneElement, createElement, useEffect, useRef, useState, useSyncExternalStore, type ReactNode, type ElementType} from 'react';
import {localisePersonName,localiseNamedText,personSearchText} from '@/lib/person-localisation';
import {translateWithCatalog, translateIdentity, type Catalog} from '@/lib/i18n-core';
import {modText} from '@/lib/lucid-mods';
export const LANGUAGES=[['ko-KR','한국어'],['en-US','English (US)'],['es-ES','Español (España)'],['ja-JP','日本語'],['zh-CN','简体中文'],['de-DE','Deutsch'],['fr-FR','Français']] as const;
export type Locale=typeof LANGUAGES[number][0];
const key='sports-suite-language-v1',listeners=new Set<()=>void>(),catalogs=new Map<string,Catalog>();
let selected:Locale='ko-KR',version=0,pending=0;
const subscribe=(fn:()=>void)=>{listeners.add(fn);return()=>{listeners.delete(fn);};};
const snapshot=()=>selected+':'+version;
const serverSnapshot=()=> 'ko-KR:0';
export function useLanguage(){useSyncExternalStore(subscribe,snapshot,serverSnapshot);return selected;}
export function currentLocale(){return selected;}
const generatedIdentity=(identity:unknown):boolean=>!!identity&&typeof identity==='object'&&'generated' in identity&&identity.generated===true;
export function searchableText(value:unknown,identity?:unknown){return personSearchText(value,selected,generatedIdentity(identity));}
export function isLocale(value:unknown):value is Locale{return LANGUAGES.some(([id])=>id===value);}
// Preserve English preferences and incoming links from the other manager games.
export function normaliseLocale(value:unknown):Locale|undefined{return value==='en-GB'?'en-US':isLocale(value)?value:undefined;}
export function displayNumberLocale(){return selected==='en-US'?'en-US':undefined;}
export function displaySavedAt(value:string){return new Date(value).toLocaleString(selected);}
export async function setLanguage(value:Locale|'en-GB',persist=true){
 const locale=normaliseLocale(value);if(!locale)throw new Error('Unsupported language');
 const ticket=++pending;
 if(locale!=='ko-KR'&&!catalogs.has(locale)){
  const response=await fetch('/locales/'+locale+'.json',{cache:'no-cache'});
  if(!response.ok)throw new Error('Language file unavailable');
  const catalog=await response.json() as Catalog;
  if(catalog.locale!==locale||!catalog.messages||typeof catalog.messages!=='object'||Array.isArray(catalog.messages)||!Object.values(catalog.messages).every(value=>typeof value==='string'))throw new Error('Invalid language file');
  catalogs.set(locale,catalog);
 }
 if(ticket!==pending)return;
 selected=locale;version++;
 if(typeof document!=='undefined')document.documentElement.lang=locale;
 if(persist)try{localStorage.setItem(key,locale);}catch{/* Private browsing can disable storage. */}
 try{const url=new URL(location.href);if(url.searchParams.has('lang')){url.searchParams.set('lang',locale);history.replaceState(history.state,'',url);}}catch{/* Embedded contexts can restrict history access. */}
 listeners.forEach(fn=>fn());
}
// Translate team identities separately from the matchup, score and league separators.
export function mediaLabel(value:string){
 return value.split(/( vs | · | [0-9]+–[0-9]+ )/u).map((part,i)=>{
  if(!part||i%2)return part;
  const mod=modText(part,selected);if(mod!==undefined)return mod;
  const ids=catalogs.get(selected)?.identities;
  return selected!=='ko-KR'&&ids&&Object.hasOwn(ids,part)?ids[part]:localiseText(part);
 }).join('');
}
export function localiseText(value:unknown):string{
 if(value==='트레이드·드래프트')return ({"en": "Trades & Draft", "es": "Traspasos y draft", "ja": "トレード・ドラフト", "zh": "交易与选秀", "de": "Trades und Draft", "fr": "Échanges et draft"} as Record<string,string>)[selected.slice(0,2)]||value;
 const modded=typeof value==='string'||typeof value==='number'?modText(String(value),selected):undefined;if(modded!==undefined)return modded;
 const text=String(value??''),catalog=catalogs.get(selected),key=text.replace(/\s+/g,' ').trim();const source=selected!=='ko-KR'&&catalog&&Object.hasOwn(catalog.messages,key)?translateWithCatalog(text,catalog):text;const translated=isTeamIdentity(text)?(selected==='ko-KR'?text:translateIdentity(text,catalogs.get(selected))):localiseNamedText(source,selected,value=>selected==='ko-KR'?value:translateWithCatalog(value,catalogs.get(selected)));
 if(selected!=='en-US')return translated;
 // Only display strings change; ISO dates in inputs, saves and game logic stay intact.
 return translated.replace(/\b(\d{4})-(\d{2})-(\d{2})\b/g,(iso,year,month,day)=>{
  const date=new Date(iso+'T12:00:00Z');
  if(!Number.isFinite(date.getTime())||date.getUTCFullYear()!==Number(year)||date.getUTCMonth()+1!==Number(month)||date.getUTCDate()!==Number(day))return iso;
  return date.toLocaleDateString('en-US',{month:'short',day:'numeric',year:'numeric',timeZone:'UTC'});
 });
}
export function ProtectedText({value,person=false,identity}:{value:ReactNode;person?:boolean;identity?:unknown}){useLanguage();const team=useTeamIdentity(value);const display=typeof value==='string'&&modText(value,selected)!==undefined?modText(value,selected)!:typeof value==='string'?!team&&localisePersonName(value,selected,generatedIdentity(identity))!==value?localisePersonName(value,selected,generatedIdentity(identity)):selected!=='ko-KR'?translateIdentity(value,catalogs.get(selected),person):value:value;return <TeamName value={value} display={display}/>;}
export function LocalisedFragment({children}:{children:ReactNode}){useLanguage();return <>{localiseChildren(children)}</>;}
function localiseChildren(children:ReactNode):ReactNode{
 if(typeof children==='string')return localiseText(children);
 if(isValidElement<{children?:ReactNode}>(children)&&children.type===Fragment)return cloneElement(children,{},localiseChildren(children.props.children));
 if(!Array.isArray(children))return children;
 // Preserve identity elements while translating complete phrases across inline markup.
 const nodes:ReactNode[]=[],parts:string[]=[];
 for(const child of children){if(typeof child==='string'||typeof child==='number')parts.push(String(child));else if(child!==null&&child!==undefined&&typeof child!=='boolean'){parts.push('{'+nodes.length+'}');nodes.push(child);}}
 const translated=localiseText(parts.join(''));
 if(!nodes.length)return translated;
 return translated.split(/(\{\d+\})/).map((part,i)=>{const match=/^\{(\d+)\}$/.exec(part);if(!match||Number(match[1])>=nodes.length)return part;const node=nodes[Number(match[1])];return isValidElement(node)?cloneElement(node,{key:node.key??i}):node;});
}
const gameHosts=new Set(Object.values(registry.origins as Record<string,string>).map(origin=>new URL(origin).hostname));
export function localiseGameLink(href:string){
 if(!/^https:\/\//.test(href))return href;
 try{const url=new URL(href);if(gameHosts.has(url.hostname)){url.searchParams.set('lang',selected==='en-US'&&!url.hostname.startsWith('gridiron-manager')?'en-GB':selected);return url.toString();}}catch{}
 return href;
}
export function LocalisedElement({as,children,...rest}:{as:ElementType;children?:ReactNode;[key:string]:unknown}){
 useLanguage();const props={...rest};
 for(const name of ['title','placeholder','aria-label','aria-description','alt','label','description','emptyText','loadingText'])if(typeof props[name]==='string')props[name]=localiseText(props[name]);
 if(typeof props.href==='string')props.href=localiseGameLink(props.href);
 const skip=props.translate==='no'||props['data-no-translate']!==undefined||['script','style','textarea','code','pre'].includes(String(as));
 const content=createElement(as,props,skip?children:localiseChildren(children));return ['button','a','select','option','Button','SelectItem'].includes(typeof as==='string'?as:(as as any)?.displayName||(as as any)?.name)?<InsideControl.Provider value={true}>{content}</InsideControl.Provider>:content;
}
const prompts:Record<Locale,{label:string;loading:string;error:string}>= {
 'ko-KR':{label:'언어',loading:'불러오는 중…',error:'언어 파일을 불러오지 못했습니다. 다시 선택하세요.'},
 'en-US':{label:'Language',loading:'Loading…',error:'Could not load this language. Please select it again.'},
 'es-ES':{label:'Idioma',loading:'Cargando…',error:'No se ha podido cargar el idioma. Vuelve a seleccionarlo.'},
 'ja-JP':{label:'言語',loading:'読み込み中…',error:'言語を読み込めませんでした。もう一度選択してください。'},
 'zh-CN':{label:'语言',loading:'正在加载…',error:'无法加载语言，请重新选择。'},
 'de-DE':{label:'Sprache',loading:'Wird geladen…',error:'Die Sprache konnte nicht geladen werden. Bitte erneut auswählen.'},
 'fr-FR':{label:'Langue',loading:'Chargement…',error:'Impossible de charger cette langue. Veuillez la sélectionner à nouveau.'},
};
export function LanguageSelector(_props:{signedIn?:boolean}){
 const request=useRef(0),toolbar=useRef<HTMLDivElement>(null);
 useEffect(()=>{const element=toolbar.current;if(!element)return;const measure=()=>document.documentElement.style.setProperty("--sports-toolbar-height",element.getBoundingClientRect().height+"px");measure();if(typeof ResizeObserver==='undefined')return;const observer=new ResizeObserver(measure);observer.observe(element);return()=>observer.disconnect();},[]);
 const locale=useLanguage(),[busy,setBusy]=useState(false),[error,setError]=useState(false),[requested,setRequested]=useState<Locale>('ko-KR');
 async function choose(value:Locale,persist=true){const id=++request.current;setRequested(value);setBusy(true);setError(false);try{await setLanguage(value,persist);}catch{if(id===request.current)setError(true);}finally{if(id===request.current)setBusy(false);}}
 useEffect(()=>{
  let saved:string|null=null;try{saved=new URL(location.href).searchParams.get('lang')||localStorage.getItem(key);}catch{}
  const initial=normaliseLocale(saved);if(initial)void choose(initial);
  const changed=(e:StorageEvent)=>{const next=normaliseLocale(e.newValue);if(e.key===key&&next)void choose(next,false);};window.addEventListener('storage',changed);return()=>window.removeEventListener('storage',changed);
 },[]);
 useEffect(()=>{const original=document.title;const title=document.querySelector<HTMLMetaElement>('meta[name="sports-original-title"]')?.content||original;let meta=document.querySelector<HTMLMetaElement>('meta[name="sports-original-title"]');if(!meta){meta=document.createElement('meta');meta.name='sports-original-title';meta.content=original;document.head.appendChild(meta);}document.title=localiseText(title);},[locale]);
 const words=prompts[busy||error?requested:locale];
 return <div ref={toolbar} className="language-toolbar" translate="no"><label htmlFor="sports-language"><span aria-hidden="true">◎</span> Languages</label><select id="sports-language" value={busy?requested:locale} onChange={e=>void choose(e.target.value as Locale)} aria-busy={busy} aria-describedby={error?'language-error':undefined}>{LANGUAGES.map(([id,name])=><option key={id} value={id} lang={id}>{name}</option>)}</select>{busy&&<span role="status">{words.loading}</span>}{error&&<span id="language-error" role="alert">{words.error}</span>}</div>;
}
