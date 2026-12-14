import {staffRows} from '../staff.mjs'
import fs from 'node:fs'
import {build} from 'esbuild'
import {pack,labels} from '../pack.mjs'
const read=p=>fs.readFileSync(p,'utf8'),write=(p,d)=>fs.writeFileSync(p,d)
const cfg=JSON.parse(read('portable/config.json')),out='portable-build/',app=out+'www/'
fs.mkdirSync(app+'_portable',{recursive:true});fs.mkdirSync('dist',{recursive:true})
for(let p of ['config.json','server.mjs','routes.mjs','storage.mjs','save-import.mjs','migrations'])fs.cpSync('portable/'+p,out+p,{recursive:true})
let bundle=(await build({entryPoints:['app.mjs'],bundle:true,write:false,format:'iife',target:'es2020',minify:true,legalComments:'inline',define:{'process.env.NODE_ENV':'"production"'}})).outputFiles[0].text
const license=read('node_modules/three/LICENSE')
bundle='/*! '+license+' */\n'+bundle
const source='<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Court Manager</title><link rel="icon" href="data:image/svg+xml,'+encodeURIComponent(read('icon.svg'))+'"><style>'+read('style.css')+'</style></head><body><div id="app"></div><div id="toast" hidden role="status"></div>'
write('dist/Court-Manager-'+cfg.edition+'.html',source+'<script>'+bundle.replaceAll('</script','<\\/script')+'</script></body></html>')
write(app+'index.html',source+'<script>/*PORTABLE_BOOT*/</script><script type="module" src="/_portable/game.js"></script></body></html>')
write(app+'_portable/game.js',bundle);write(app+'three-LICENSE.txt',license)
write(app+'favicon.svg',read('icon.svg'))
write(out+'package.json',JSON.stringify({name:'court-manager',type:'module',private:true}))
const clubs=Object.values(pack).flat(), entries=rows=>Object.fromEntries(rows.map(([id,name])=>[id,{name}]))
const content={leagues:entries(Object.entries(labels)),clubs:entries(clubs.map(t=>[t.id,t.name])),people:entries(clubs.flatMap(t=>t.p)),staff:entries(staffRows)}
write(out+'mod-template.json',JSON.stringify({schema:1,game:cfg.slug,...content}))
write('dist/Court-Names-'+cfg.edition+'.json',JSON.stringify({format:'lucid-mod',schema:1,id:'court-names',version:'1.0.0',name:'Court Names',author:'Lucid Games',permissions:['names'],games:{[cfg.slug]:content}}))
