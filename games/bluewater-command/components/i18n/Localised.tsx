'use client';
import {cloneElement,isValidElement,type ReactNode,type ReactElement} from 'react';
import {useLanguage} from './LanguageProvider';
import {translate} from '@/lib/i18n/translate';
import type {Locale} from '@/lib/i18n/locales';
const displayProps=['aria-label','aria-description','alt','title','placeholder','label','description'];
// Translate rendered presentation only. IDs, values, handlers, refs, numeric
// state and saved battle snapshots never pass through the language catalogue.
export function localiseTree(node:ReactNode,locale:Locale):ReactNode{
 if(typeof node==='string')return translate(node,locale);
 if(Array.isArray(node)){
  // Keep every child position and key stable across language changes. Adjacent
  // text slots form one sentence, without remounting stateful controls or combat.
  const result:ReactNode[]=Array(node.length).fill(null);let start=-1,text='';
  const flush=()=>{if(start<0)return;result[start]=translate(text,locale);start=-1;text='';};
  node.forEach((child,index)=>{
   if(typeof child==='string'||typeof child==='number'){if(start<0)start=index;text+=child;}
   else{flush();const next=localiseTree(child,locale);result[index]=isValidElement(next)&&next.key==null?cloneElement(next,{key:`slot-${index}`}):next;}
  });flush();return result;
 }
 if(!isValidElement(node))return node;
 const element=node as ReactElement<Record<string,any>>,p=element.props;
 if(p.translate==='no'||element.type===Localised)return node;
 const next:Record<string,unknown>={};
 for(const key of displayProps)if(typeof p[key]==='string')next[key]=translate(p[key],locale);
 if(p.children!==undefined)next.children=localiseTree(p.children,locale);
 return Object.keys(next).length?cloneElement(element,next):node;
}
export default function Localised({children}:{children:ReactNode}){const {locale}=useLanguage();return localiseTree(children,locale);}
