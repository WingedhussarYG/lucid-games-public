import {gzipSync} from "node:zlib"
import {createGame} from '@game/lib/game'
import {initialWorld} from '@game/lib/data'
import {simulationStep} from '@game/lib/simulation-engine'
const w=initialWorld()
for(let i=0;i<1;i++){
 let g=createGame({team:w.teams[3+i*5].id,manager:'Test',mode:'manager',sandbox:false},872+i*5111)
 const stats=()=>{console.log("gz",gzipSync(JSON.stringify(g)).length);const ts=g.teams.filter(t=>t.id!==g.teamId),bs=ts.map(t=>t.budget/1e6),m=g.teams.find(t=>t.id===g.teamId);console.log('Start of year',g.year,g.day,'AI min/avg/max',+Math.min(...bs).toFixed(2),+(bs.reduce((a,b)=>a+b,0)/bs.length).toFixed(2),+Math.max(...bs).toFixed(2),'user',m?.id,+(m?.budget/1e6).toFixed(2))}
 stats()
 for(let j=0;j<20;j++){
 const year=g.year
 for(let z=0;z<390&&g.year===year;z++) g=simulationStep(g,(year+1)+'-02-16').game
 stats()
 if(g.year===year)throw Error('No season advancement')
 }
}
