import {createServer} from 'vite';
import {writeFileSync} from 'node:fs';
import {fileURLToPath} from 'node:url';
const root=fileURLToPath(new URL('..',import.meta.url));
const vite=await createServer({appType:'custom',configFile:false,root,resolve:{alias:{'@':root}},server:{middlewareMode:true,hmr:false}});
try{
 const {products}=await vite.ssrLoadModule('/lib/commodities.ts');
 const {tradeRegionNames}=await vite.ssrLoadModule('/lib/trade-regions.ts');
 const {equipment}=await vite.ssrLoadModule('/lib/equipment.ts');
 const grades=['보급형','정련','양질','숙련','명장','특제','귀족','왕실','전설','국보'];
 const items={};
 for(const item of products){
  const region=[...tradeRegionNames].sort((a,b)=>b.length-a.length).find(r=>item.name.startsWith(r+' '));
  items[item.name]=region?[region,item.name.slice(region.length+1)]:[item.name];
 }
 for(const item of equipment){
  const prefix=(item.pirate?'해적 ':'')+grades[item.tier-1]+' ';
  items[item.name]=[...(item.pirate?['해적']:[]),grades[item.tier-1],item.name.slice(prefix.length)];
 }
 writeFileSync(root+'lib/ui-i18n/runtime-messages.json',JSON.stringify(items,null,2)+'\n');
 console.log(`${products.length} goods, ${equipment.length} equipment variants`);
}finally{await vite.close();}
