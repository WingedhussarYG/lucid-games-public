import zlib from 'node:zlib';
export function kb(n:number){return (n/1024).toFixed(0)+'K';}
export function sizes(obj:unknown){const s=JSON.stringify(obj);return {raw:s.length,gz:zlib.gzipSync(s).length};}
/** Top-level and second-level key sizes (bytes of JSON) above a threshold. */
export function breakdown(obj:any,min=20000,prefix='',depth=0,out:[string,number,string][]=[]){
 if(!obj||typeof obj!=='object')return out;
 for(const [k,v] of Object.entries(obj)){const n=JSON.stringify(v)?.length||0;if(n<min)continue;out.push([prefix+k,n,Array.isArray(v)?'arr'+v.length:typeof v==='object'&&v?'obj'+Object.keys(v).length:typeof v]);if(depth<2&&v&&typeof v==='object'&&!Array.isArray(v))breakdown(v,min,prefix+k+'.',depth+1,out);}
 return out;
}
export function diffReport(a:[string,number,string][],b:[string,number,string][]){const m=new Map(a.map(x=>[x[0],x[1]]));return b.map(([k,n,t])=>[k,n-(m.get(k)||0),n,t] as const).filter(x=>x[1]>Number(process.env.MIN||15000)).sort((x,y)=>y[1]-x[1]).slice(0,25).map(x=>`   ${x[0]} +${kb(x[1])} (=${kb(x[2])}, ${x[3]})`).join('\n');}
