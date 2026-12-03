'use client';
import {toast as base,type ExternalToast} from 'sonner';
import {translate} from './translate';
import {browserLocale} from './locales';
const message=(value:Parameters<typeof base>[0])=>typeof value==='string'?translate(value,browserLocale()):value;
const options=(value?:ExternalToast)=>value?{...value,description:typeof value.description==='string'?translate(value.description,browserLocale()):value.description}:value;
export const toast=Object.assign((title:Parameters<typeof base>[0],data?:ExternalToast)=>base(message(title),options(data)),{
 success:(title:Parameters<typeof base.success>[0],data?:ExternalToast)=>base.success(message(title),options(data)),
 error:(title:Parameters<typeof base.error>[0],data?:ExternalToast)=>base.error(message(title),options(data))
});
