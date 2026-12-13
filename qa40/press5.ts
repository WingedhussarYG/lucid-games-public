import {refreshPress,answerPress,pressSchema,closed} from '@game/lib/press-room';
import assert from 'node:assert/strict';
const s:any={sport:'baseball',year:2026,date:'2026-04-02',seasonStart:'2026-04-01',club:'a',clubName:'A',national:[],fixtures:[{id:'a',home:'a',away:'b',homeName:'A',awayName:'B',date:'2026-04-03'}],matches:[]};
const host={boardTrust:{score:60}};
for(const choices of [[0,2,4,2,3],[0,2,4,5],[6,1,1,0],[3,1,0],[5]]){
 const m:any={};refreshPress(m,s);
 for(let i=0;i<choices.length;i++){
  const q=m.press.active[0],action={type:'press' as const,id:q.id,step:i,tone:0,choice:choices[i]};
  assert(!closed(q));answerPress(host,m,action);answerPress(host,m,action);assert.equal(q.replies.length,i+1);
  m.press=pressSchema.parse(JSON.parse(JSON.stringify(m.press)));refreshPress(m,s);
 }
 assert(closed(m.press.active[0]));assert.equal(m.press.contacts.length,5);
}
console.log('OK reactive 1/3/4/5 questions, handoff, saved replies and duplicate input');
