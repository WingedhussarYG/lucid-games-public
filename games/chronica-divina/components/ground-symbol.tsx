import type {SVGProps} from 'react';
import type {GroundKind} from '@/lib/surface-rules';
/** Silhouettes stay legible at the globe's 40 px marker size. */
export function GroundSymbol({kind,...props}:SVGProps<SVGSVGElement>&{kind:GroundKind}){
 return <svg viewBox="0 0 32 32" width="24" height="24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" {...props}>
 {kind==='armor'?<><path d="M6 18h20l3 5-3 5H6l-3-5zM10 18v-6h11l3 6M19 12V8h12"/><circle cx="9" cy="23" r="2"/><circle cx="16" cy="23" r="2"/><circle cx="23" cy="23" r="2"/></>:<><path d="M10 11V8a6 6 0 0 1 12 0v3zM12 11v4l4 3 4-3v-4M11 18l-5 4v8M21 18l5 4v8M11 23v7M21 23v7"/>{kind==='elite'?<><path d="M10 18l6 3 6-3v9l-6 4-6-4zM4 21l5-4M23 17l5 4"/><path d="M14 8h4"/></>:<path d="M25 10v17M22 17h6M25 27l-3 3"/>}</>}
 </svg>;
}
