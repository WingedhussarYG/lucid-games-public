// Names renamed after a public release. Earlier names are kept only as hashes, so a save made
// before the rename shows the current names once it is loaded.
// Display names are replaced in saved text; bare ids only in id-shaped values and keys (boss ids, record keys,
// image paths). Names players typed themselves change only when the whole name is an earlier display name.
const NAMES:Record<string,string>={"14df3fae3f5b362c": "엘다 연합", "e90faffad92c6124": "ELTHA Alliance", "c6839952f69cc218": "엘다", "bbf357dd72cacf23": "ELTHA", "9ea8663de178b243": "Eltha", "e0e17bf8a30f297a": "데비 존스 로커", "615cf37f8eab72d5": "데비 존스", "db45ee5db9a301cb": "Davy Jones", "0136a239a59a9bd3": "데비 존스의 유령 함대"};
const IDS:Record<string,string>={"6f65a51d278dbf63": "eltha", "70312dd3ae7777c1": "eltha", "d9becd5d1634f6bb": "jones"};
const USER=new Set<string>(["*.title"]);
function fnv(s:string,seed:number){let h=seed>>>0;for(const b of new TextEncoder().encode(s)){h^=b;h=Math.imul(h,0x01000193)>>>0;}return h;}
const nameHash=(s:string)=>fnv(s,0x811c9dc5).toString(16).padStart(8,'0')+fnv(s,0x2f1a7c3b).toString(16).padStart(8,'0');
const own=(t:Record<string,string>,k:string)=>Object.prototype.hasOwnProperty.call(t,k)?t[k]:undefined;
const SPLIT=/([^\p{L}\p{N}]+)/u,MAXW=3,ID_SHAPE=/^\/?[a-z0-9][a-z0-9_.~\/-]*$/,ID_SPLIT=/([-_.~\/])/;
// Korean particles after a renamed name follow the new name's final consonant.
const PARTICLE=/(으로|에게|에서|까지|부터|처럼|보다|의|는|은|가|이|를|을|와|과|로|도|만|랑)$/u;
const PAIRS:Record<string,[string,string]>={'는':['는','은'],'은':['는','은'],'가':['가','이'],'이':['가','이'],'를':['를','을'],'을':['를','을'],'와':['와','과'],'과':['와','과'],'로':['로','으로'],'으로':['로','으로']};
function particle(name:string,suffix:string){const pr=PAIRS[suffix];if(!pr)return suffix;const c=name.charCodeAt(name.length-1);if(c<0xAC00||c>0xD7A3)return suffix;const jong=(c-0xAC00)%28;if(suffix==='로'||suffix==='으로')return jong===0||jong===8?'로':'으로';return jong===0?pr[0]:pr[1];}
function renameText(s:string){
 if(s.length<2||s.length>4000)return s;
 const p=s.split(SPLIT);let changed=false;
 for(let i=0;i<p.length;i+=2){
  for(let n=Math.min(MAXW,(p.length+1)>>1);n>=1;n--){
   if(i+2*n-2>=p.length)continue;
   let ok=true;for(let k=1;k<n;k++)if(p[i+2*k-1]!==' '){ok=false;break;}
   if(!ok)continue;
   const key=p.slice(i,i+2*n-1).join('');if(key.length<2||key.length>40)continue;
   let r=own(NAMES,nameHash(key)),tail='';
   if(r===undefined){const m=key.match(PARTICLE);if(m&&m.index!>=2){const base=own(NAMES,nameHash(key.slice(0,m.index)));if(base!==undefined){r=base;tail=particle(base,m[0]);}}}
   if(r===undefined)continue;
   p.splice(i,2*n-1,r+tail);changed=true;break;
  }
 }
 return changed?p.join(''):s;
}
function renameId(s:string){
 if(s.length<2||s.length>200||!ID_SHAPE.test(s))return s;
 const p=s.split(ID_SPLIT);let changed=false;
 for(let i=0;i<p.length;i+=2){
  for(let n=Math.min(3,(p.length+1)>>1);n>=1;n--){
   if(i+2*n-2>=p.length)continue;
   const r=own(IDS,nameHash(p.slice(i,i+2*n-1).join('')));if(r===undefined)continue;
   p.splice(i,2*n-1,r);changed=true;break;
  }
 }
 return changed?p.join(''):s;
}
const renameName=(s:string)=>own(NAMES,nameHash(s.trim()))??s;
const renameString=(s:string)=>ID_SHAPE.test(s)?renameId(s):renameText(s);
export function applyPublicRenames<T>(value:T):T{
 // key: where the value sits; parent: the record list or map holding it ('fleets', 'shipNames').
 const walk=(v:any,key:string,parent:string,depth:number):any=>{
  if(depth>60)return v;
  if(typeof v==='string'){
   if(USER.has(parent+'.'+key)||USER.has(parent+'.*')||USER.has('*.'+key))return renameName(v);
   if(v.length>4000&&v[0]==='{'){try{const o=JSON.parse(v);if(o&&typeof o==='object')return JSON.stringify(walk(o,'#','',depth+1));}catch{}}
   return renameString(v);
  }
  if(Array.isArray(v)){for(let i=0;i<v.length;i++)v[i]=walk(v[i],key,parent,depth+1);return v;}
  if(v&&typeof v==='object'){for(const k of Object.keys(v)){const nk=renameString(k),x=walk(v[k],k,key,depth+1);if(nk!==k){delete v[k];if(!(nk in v))v[nk]=x;}else v[k]=x;}}
  return v;
 };
 return walk(value,'#','',0);
}
