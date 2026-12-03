'use client';
import {useEffect,useState} from 'react';
import {Crown} from 'lucide-react';
import type {Emblem} from '@/lib/empire-brand';
export function BrandMark({emblem,name,size=60}:{emblem?:Emblem;name:string;size?:number}){
 const [failed,setFailed]=useState(false),url=emblem?.kind==='image'?emblem.url:'';useEffect(()=>setFailed(false),[url]);
 if(emblem?.kind==='image'&&!failed)return <img className="club-emblem" src={emblem.url} width={size} height={size} alt={name+' 엠블럼'} onError={()=>setFailed(true)}/>;
 const custom=emblem?.kind==='monogram'?emblem:null;
 return <span role="img" aria-label={name+' 엠블럼'} className="brand-monogram" style={{width:size,height:size,color:custom?.foreground||'#e7ca87',background:custom?.background||'#203338',borderRadius:custom?.shape==='circle'?'50%':9,clipPath:custom?.shape==='shield'?'polygon(0 0,100% 0,100% 68%,50% 100%,0 68%)':undefined,fontSize:size*.3}}>{custom?.text||<Crown size={size*.55}/>}</span>;
}
