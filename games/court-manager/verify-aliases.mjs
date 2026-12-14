// Only generated combinations in this edition. Never load a name dictionary from another edition.
import assert from 'node:assert/strict'
import {createHash} from 'node:crypto'
import {readFileSync} from 'node:fs'
import {pack,labels} from './pack.mjs'
const first=/^(Av|Ar|Br|Cal|Dar|El|Fer|Gal|Han|Ir|Jar|Ka|Le|Mir|Ni|Or|Pa|Ren|Sil|Ta|Ul|Va|Wes|Xan|Yo|Ze)(an|en|in|o|io|er|is|on|y|al|un|a|el|ian|aron|us)$/
const last=/^(Al|Ber|Cor|Del|Ever|Fin|Gar|Hal|Ir|Jen|Kor|Ly|Mon|Nor|Oak|Per|Quin|Ren|Sil|Ten|Ur|Ver|Win|Yor|Zan)(den|lis|man|son|rey|ves|ley|tor|ro|ne|berg|kin|eri|is|de|ros|sen|ford|el|ton)$/
const kr=/^[강고권김노도류문박배서성손신안양오유윤이임장전정조진최한허홍황][정현준민형윤시재지해선강수우예태경동운진희성도건상찬승주은영범남대][호준성웅혁우석원일수민솔한빈운태규진겸훈재현하영유율경완]$/
const names=new Set(),ids=new Set()
for(let clubs of Object.values(pack))for(let team of clubs){
 assert.deepEqual(Object.keys(team),['id','name','n','c','p'])
 assert(!names.has(team.name));names.add(team.name)
 for(const row of team.p){
  let [id,name,position,height,age,grade,nation]=row,parts=name.split(' ')
  assert(row.length===7&&Number.isSafeInteger(id)&&!ids.has(id))
  assert([position,height,age,grade].every(Number.isInteger)&&/^[A-Z]{2}$/.test(nation))
  assert(!names.has(name)&&(kr.test(name)||parts.length===2&&(first.test(parts[0])||parts[0]==='Arvis')&&last.test(parts[1])),name)
  names.add(name);ids.add(id)
 }
}
assert(ids.size===10670&&names.size===11360&&Object.keys(labels).length===22)
assert.equal(createHash('sha256').update(readFileSync(new URL('./pack.mjs',import.meta.url))).digest('hex'),'c9e246064502f0ceb3828b2c748dbd268f1813e7d7d1e628b221ccff1dd0c718')
console.log('Generated roster validated')
import {staffRows} from './staff.mjs'
for(const [id,name] of staffRows){
 const [a,b]=name.split(' ')
 assert(!ids.has(id)&&!names.has(name)&&first.test(a)&&last.test(b))
 ids.add(id);names.add(name)
}
assert.equal(createHash('sha256').update(readFileSync(new URL('./staff.mjs',import.meta.url))).digest('hex'),'5e805b3d225ed91b11c6f21e7b459b6a69de57f6632cb18cd5e83916888e496f')
