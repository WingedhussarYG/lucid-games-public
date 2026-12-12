import fs from 'node:fs'
import {fakePage,noPage,clone} from '../mods/hook-kit'
import {createGame} from '@game/lib/game'
import {validateGame} from '@game/lib/saves'
import {packGame,unpackGame} from '@game/lib/save-wire'
import {modGame} from '@game/lib/mod-hooks'
import {modsOf,resetModsForTests} from '@game/lib/lucid-mods'
const db=JSON.parse(fs.readFileSync(process.env.GAME_ROOT+'/public/data/football.json','utf8'));
const [mine,rival]=db.leagues[0].teams
for(const platform of ['desktop','mobile']){
 noPage();resetModsForTests();
 let g=createGame(clone(db),mine.id,'QA','Test')
 fakePage('touchline-manager',JSON.parse(fs.readFileSync('/tmp/'+platform+'.json','utf8')))
 resetModsForTests();g=modGame(g);noPage()
 const restored=validateGame(unpackGame(clone(packGame(g))))
 const team=restored.teams.find(x=>x.id===rival.id)!
 if(modsOf(restored)[0]?.id!=='sample-mod-fc'||team.name!=='Sample Mod FC'||!team.logo.includes('sample-mod-fc.png'))throw Error('mod not saved for '+platform)
 console.log(platform,'confirmed crest, name and saved mod version',modsOf(restored))
}
