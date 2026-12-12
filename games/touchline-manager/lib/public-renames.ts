// Stock people renamed after a public release. Earlier names are kept only as hashes, so a save made
// before the rename shows the current name once it is loaded.
const RENAMES:Record<string,{old:string;name:string}>={pncbad:{old:'e6fe7e8c96d51f76',name:'Wessel Doornbos'}};
function fnv(s:string,seed:number){let h=seed>>>0;for(const b of new TextEncoder().encode(s)){h^=b;h=Math.imul(h,0x01000193)>>>0;}return h;}
const nameHash=(s:string)=>fnv(s,0x811c9dc5).toString(16).padStart(8,'0')+fnv(s,0x2f1a7c3b).toString(16).padStart(8,'0');
// Tests only: add one rename entry (the mod-hook test uses it to check the rename order without a special runner).
export function addPublicRenameForTests(id:string,oldName:string,name:string){RENAMES[id]={old:nameHash(oldName),name};}
const isCreatedClub=(v:any)=>!!v&&typeof v==='object'&&!Array.isArray(v)&&!!v.foundation&&typeof v.foundation==='object'&&typeof v.foundation.design==='object';
const LEAD=/^[^\p{L}]*/u,TRAIL=/[^\p{L}]*$/u;
export function applyPublicRenames<T>(game:T):T{
 const g=game as any;if(!g||!Array.isArray(g.players))return game;
 const map=new Map<string,string>();
 for(const p of g.players){const r=p&&RENAMES[p.id];if(!r||typeof p.name!=='string'||nameHash(p.name)!==r.old)continue;map.set(r.old,r.name);if(p.short===p.name)p.short=r.name;p.name=r.name;}
 if(!map.size)return game;
 const fix=(s:string)=>{if(!s.includes(' '))return s;const w=s.split(/(\s+)/);let changed=false;
  for(let i=0;i+2<w.length;i+=2){const a=w[i],b=w[i+2],la=a.match(LEAD)![0],tb=b.match(TRAIL)![0],core=a.slice(la.length)+' '+b.slice(0,b.length-tb.length);const r=map.get(nameHash(core));if(r===undefined)continue;w.splice(i,3,la+r+tb);changed=true;}
  return changed?w.join(''):s;};
 // A club the player created (it carries `foundation`) keeps the identity the player gave it, whatever it collides with.
 const walk=(v:any,depth:number):any=>{if(depth>40)return v;if(typeof v==='string')return fix(v);if(Array.isArray(v)){for(let i=0;i<v.length;i++)v[i]=walk(v[i],depth+1);return v;}if(v&&typeof v==='object'){if(isCreatedClub(v))return v;for(const k of Object.keys(v))v[k]=walk(v[k],depth+1);}return v;};
 for(const k of Object.keys(g))if(k!=='players')g[k]=walk(g[k],0);
 return game;
}
