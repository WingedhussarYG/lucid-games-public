// Names renamed after a public release. Earlier names are kept only as hashes, so a save made
// before the rename shows the current names once it is loaded.
// Display names are replaced in saved text; bare ids only in id-shaped values and keys (boss ids, record keys,
// image paths). Names players typed themselves change only when the whole name is an earlier display name.
const NAMES:Record<string,string>={"14df3fae3f5b362c": "엘다 연합", "e90faffad92c6124": "ELTHA Alliance", "c6839952f69cc218": "엘다", "bbf357dd72cacf23": "ELTHA", "9ea8663de178b243": "Eltha", "615cf37f8eab72d5": "데비 존스", "22fa3756364c0314": "데비 존스의 유령선", "e0e17bf8a30f297a": "데비 존스 로커", "db45ee5db9a301cb": "Davy Jones", "478761eda33d47eb": "율도국", "7dc6fb7c21216362": "홍길동", "4fda6afbcdaadaa5": "Hong Gildong", "0f61f698034a32e6": "율도국 용선", "054891cf9a5beb31": "율도국 교역물자", "d04eec56ed4b8668": "율도국 왕궁", "5a0e417305b48da1": "플린트 선장", "4803b1a2a7bc15d0": "플린트", "dcd43d1ba369e75d": "Captain Flint", "6cb4ca3773babe3d": "월러스 호", "93543b48fbd0317e": "월러스", "1f8ce51ec8401c2c": "보물섬에서 가져온 비밀들", "de1736d69216c0c8": "모카 딕", "ac6b699186d1d2a7": "Mocha Dick", "b8890ad9e580775b": "모카 딕의 정제 고래기름", "0be0f4e8fcdec43a": "앤여왕의복수 호", "cbf7cc47397e2c61": "앤여왕의복수 호", "6b828489da95d563": "Queen Anne's Revenge", "28af96a49ba63362": "HMS 인데버", "36fe6b9ea975c584": "HMS Endeavour", "7f6a3f22174ffd10": "바타비아", "4bf1e7d5dd0b9033": "에르미온", "61d450c8c0bfa202": "Hermione", "700633a2f86180d0": "HMS 피클", "1ebaaab7c214190d": "HMS 벨레로폰", "032409990ac7f067": "제벤 프로빈시엔", "a090a046615ed35c": "술타나", "2408ac61b1574b0b": "어드벤처 갤리", "faed3f15d38f02d7": "커티삭", "5983effa4379c4b8": "라 레알", "bae8fbe8e903f8ba": "La Real", "45a375ed4c7c455b": "팬시 호", "c6a83b6b9c62b1c1": "Fancy", "6370d0ae30b6fe04": "크로난", "fbac59d4e25cd292": "Kronan", "edca85dac7a79814": "로열 포춘", "7bfe76c8512d08de": "Royal Fortune", "abd7feb91251fb83": "로리앙", "928113a136a358c7": "L'Orient"};
const IDS:Record<string,string>={"6f65a51d278dbf63": "eltha", "70312dd3ae7777c1": "eltha", "424a4cad2388053b": "mocha", "d9becd5d1634f6bb": "jones", "95252f3fa2b6edf9": "flint", "f37b553973f6278b": "gildong", "63ea24711b12f7c7": "mocha", "0bc37f8cb89d595e": "queen-annes-revenge"};
const USER=new Set<string>(["*.title", "fleets.name", "ships.name", "shipNames.*"]);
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
