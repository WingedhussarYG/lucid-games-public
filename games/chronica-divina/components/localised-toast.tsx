'use client';
import {toast as original} from 'sonner';
import {LocalisedText} from './localisation';
export const toast={
 success:(text:string)=>original.success(<LocalisedText text={text}/>),
 info:(text:string)=>original.info(<LocalisedText text={text}/>),
 warning:(text:string)=>original.warning(<LocalisedText text={text}/>),
 error:(text:string)=>original.error(<LocalisedText text={text}/>),
};
