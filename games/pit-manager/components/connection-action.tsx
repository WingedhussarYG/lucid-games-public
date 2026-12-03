'use client';
import {Button} from './ui/button';

export function ConnectionAction({authRequired,disabled=false,onRetry,label='다시 연결'}:{authRequired:boolean;disabled?:boolean;onRetry:()=>void;label?:string}){
 return authRequired?<Button asChild size="sm"><a href="/signin?return_to=%2F" target="_top">다시 연결</a></Button>:<Button size="sm" variant="outline" disabled={disabled} onClick={onRetry}>{label}</Button>;
}
