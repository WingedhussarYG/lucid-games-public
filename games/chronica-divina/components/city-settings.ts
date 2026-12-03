'use client';
import {useSyncExternalStore} from 'react';
import type {CityQuality} from '@/lib/city-scene';
let fallback:CityQuality|undefined;
const key='chronica-city-quality',event='chronica-city-quality-change';
function read():CityQuality{try{const stored=localStorage.getItem(key);if(stored==='full'||stored==='economy'||stored==='still')return stored;}catch{}return fallback??(window.innerWidth<780?'economy':'full');}
function subscribe(changed:()=>void){const storage=()=>{fallback=undefined;changed();};window.addEventListener('storage',storage);window.addEventListener(event,changed);return()=>{window.removeEventListener('storage',storage);window.removeEventListener(event,changed);};}
const server=():CityQuality=>'economy';
export function useCityQuality(){const quality=useSyncExternalStore(subscribe,read,server);const change=(value:string)=>{if(!['full','economy','still'].includes(value))return;fallback=value as CityQuality;try{localStorage.setItem(key,value);}catch{}window.dispatchEvent(new Event(event));};return[quality,change] as const;}
