import {getPlayerUser} from '@/app/player-identity';
import {careerRows,readCareer} from './storage';
export async function saveSource(){
 const user=await getPlayerUser();if(!user)throw Error('저장 프로필을 사용할 수 없습니다.');
 const items=[];
 for(const candidate of await careerRows(user.userId)){
  const saved=await readCareer(user.userId,candidate.slot,candidate);
  if(!saved)continue;
  const {row,state}=saved;
  items.push({id:String(row.slot),slot:row.slot,title:row.name,mode:state.sandbox?'sandbox':'player',savedAt:row.updated_at});
 }
 return {slotted:true,items,async load(id:string){
  if(!/^[1-5]$/.test(id))throw Error('저장 슬롯을 확인하세요.');
  const saved=await readCareer(user.userId,Number(id));
  if(!saved)throw Error('저장 슬롯이 없습니다.');
  const {state,row}=saved;
  return {mode:state.sandbox?'sandbox':'player',slot:row.slot,title:row.name,savedAt:row.updated_at,state};
 }};
}
