'use client';
import {useLayoutEffect,useRef,useState,type ComponentProps} from 'react';
import {groupedInteger,integerCaret} from '@/lib/number-input';
type Props=Omit<ComponentProps<'input'>,'type'|'value'|'defaultValue'|'onChange'> & {value:number;onValueChange:(value:number)=>void};
export function NumberInput({value,onValueChange,onKeyDown,...props}:Props){
 const [display,setDisplay]=useState(()=>groupedInteger(String(value))),lastValue=useRef(value),caret=useRef<number|null>(null),input=useRef<HTMLInputElement>(null);
 useLayoutEffect(()=>{if(!Object.is(lastValue.current,value)){lastValue.current=value;setDisplay(groupedInteger(String(value)));}},[value]);
 useLayoutEffect(()=>{if(caret.current!==null&&input.current){input.current.setSelectionRange(caret.current,caret.current);caret.current=null;}});
 function edit(raw:string,position:number){
  const before=raw.slice(0,position).normalize('NFKC').replace(/\D/g,'').replace(/^0+(?=\d)/,'');
  const text=groupedInteger(raw),number=text?Number(text.replace(/,/g,'')):0;
  caret.current=integerCaret(text,before.length);lastValue.current=number;setDisplay(text);onValueChange(number);
  // Invalid characters can leave the formatted value unchanged, so restore the caret now too.
  if(input.current){input.current.value=text;input.current.setSelectionRange(caret.current,caret.current);}
 }
 return <input {...props} ref={input} type="text" inputMode="numeric" autoComplete="off" value={display} onChange={e=>edit(e.target.value,e.target.selectionStart??e.target.value.length)} onKeyDown={e=>{
  onKeyDown?.(e);if(e.defaultPrevented)return;
  const el=e.currentTarget,a=el.selectionStart??0,b=el.selectionEnd??a;
  if(a!==b)return;
  if(e.key==='Backspace'&&a>1&&display[a-1]===','){e.preventDefault();edit(display.slice(0,a-2)+display.slice(a),a-2);}
  if(e.key==='Delete'&&display[a]===','){e.preventDefault();edit(display.slice(0,a)+display.slice(a+2),a);}
 }}/>;
}
