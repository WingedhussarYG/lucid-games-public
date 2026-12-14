import type {GameState} from './types';
export function assignNumber(s:GameState,id:string,n:number){
 const own=s.players.filter(p=>p.team===s.club),p=own.find(p=>p.id===id);
 if(!s.club||!p||!Number.isInteger(n)||n<0||n>99)throw Error('0–99');
 const q=own.find(x=>x.id!==id&&x.number===n);
 if(q){if(p.number===undefined)delete q.number;else q.number=p.number}
 p.number=n;
}
