import type {Ship,ClassId} from './naval';
export type WeaponId=0|1|2|3|4;
export const WEAPON_NAMES=['주포','부포','어뢰','미사일','함재기'] as const;
export function hasWeapon(s:Ship,w:WeaponId){
 if(w===0)return !['CV','SS'].includes(s.classId);
 if(w===1)return s.classId!=='SS';
 if(w===2)return ['DD','SS','FF'].includes(s.classId)||(s.classId==='CA'&&(s.era==='modern'||s.nation!=='US'));
 if(w===3)return s.era==='modern'&&s.classId!=='CV';
 return s.classId==='CV';
}
export const primaryWeapon=(s:Ship):WeaponId=>s.classId==='CV'?4:s.classId==='SS'?2:0;
export function weaponRange(s:Ship,w:WeaponId){return w===0?s.range:w===1?(s.classId==='BB'?390:300)*(s.gear?.secondaryRange||1):w===2?760:w===3?1150:1250;}
export const CLASS_GUIDES:Record<ClassId,{strength:string;weakness:string;tactic:string}>={
 BB:{strength:'높은 내구도·장갑, 강력한 주포와 부포',weakness:'느린 선회와 재장전, 어뢰에 취약',tactic:'선체를 비스듬히 두고 측면 포대를 활용하십시오. 접근한 적은 부포로 압박합니다.'},
 CA:{strength:'주포·기동·방공의 균형, 근접 대잠 지원',weakness:'전함보다 얇은 장갑, 구축함보다 낮은 속력',tactic:'구축함을 지원하며 거점 주변을 통제하십시오. 어뢰 탑재 여부는 무장 구성을 확인합니다.'},
 DD:{strength:'높은 속력과 빠른 선회, 어뢰 일제사격',weakness:'낮은 내구도와 얇은 장갑, 짧은 주포 사거리',tactic:'엄폐에서 접근해 어뢰를 발사하고 이탈하십시오. 연막과 긴급 가속으로 생존합니다.'},
 CV:{strength:'함재기의 원거리 타격, 지형 너머 공격',weakness:'느린 기동, 함재기가 적 방공에 요격됨',tactic:'후방을 유지하며 함재기를 집중 운용하십시오. 부포는 근접 방어용입니다.'},
 SS:{strength:'잠항과 고위력 어뢰, 낮은 탐지 거리',weakness:'낮은 내구도, 근거리 폭뢰에 취약',tactic:'잠항 중 거점을 점령할 수 없습니다. 어뢰로 기습하고 호위함과 거리를 벌리십시오.'},
 FF:{strength:'기동·방공·대잠의 균형, 미사일 운용',weakness:'전함급 내구도와 대구경 포격 능력 부족',tactic:'함대를 호위하며 근접 잠수함을 견제하십시오. 유도 무장으로 집중 공격합니다.'}
};
export const NATION_GUIDES:Record<string,{strength:string;weakness:string}>={
 US:{strength:'내구도 +8%로 교전 지속력이 높습니다.',weakness:'국가 보너스로 속력·사거리가 증가하지 않습니다. 역사전 순양함은 어뢰가 없습니다.'},
 JP:{strength:'사거리 +10%로 원거리 교전에 유리합니다.',weakness:'내구도·장갑 보너스가 없어 근접 난전에 주의해야 합니다.'},
 GB:{strength:'재장전 시간 −8%로 지속 사격에 유리합니다.',weakness:'일제사격 피해량·장갑 보너스는 없습니다.'},
 DE:{strength:'장갑 +12%로 철갑탄 피해를 더 줄입니다.',weakness:'장갑은 어뢰 피해를 줄이지 못하며 속력 보너스가 없습니다.'},
 FR:{strength:'속력 +10%로 우회와 이탈에 유리합니다.',weakness:'내구도·장갑 보너스가 없어 피격을 줄이는 기동이 중요합니다.'},
 IT:{strength:'무장 기본 화력 +8%로 일격에 유리합니다.',weakness:'재장전·생존력 보너스가 없어 사격 후 대응이 중요합니다.'},
 SU:{strength:'무장 기본 화력 +10%로 집중 공격에 유리합니다.',weakness:'속력·장갑의 추가 보너스는 없습니다.'},
 RU:{strength:'무장 기본 화력 +10%로 유도 무장도 강화됩니다.',weakness:'재장전·생존력의 추가 보너스는 없습니다.'},
 NL:{strength:'사거리 +6%로 원거리 화력 지원에 유리합니다.',weakness:'내구도·기동 보너스가 없어 접근전에는 주의가 필요합니다.'},
 PL:{strength:'속력 +8%로 기습과 전장 이동에 유리합니다.',weakness:'장갑·화력의 추가 보너스는 없습니다.'},
 ES:{strength:'무장 기본 화력 +6%로 포격 지원에 유리합니다.',weakness:'재장전·기동의 추가 보너스는 없습니다.'},
 CW:{strength:'내구도 +6%로 호위 임무의 지속력이 높습니다.',weakness:'사거리·화력의 추가 보너스는 없습니다.'},
 CN:{strength:'재장전 시간 −6%로 지속 공격에 유리합니다.',weakness:'일제사격 화력·장갑의 추가 보너스는 없습니다.'},
 ROC:{strength:'속력 +6%로 기동 전대 운용에 유리합니다.',weakness:'내구도·화력의 추가 보너스는 없습니다.'},
 KR:{strength:'내구도 +6%로 해역 방어의 지속력이 높습니다.',weakness:'기동·사거리의 추가 보너스는 없습니다.'},
 IN:{strength:'사거리 +6%로 후방 지원에 유리합니다.',weakness:'내구도·재장전의 추가 보너스는 없습니다.'},
 DK:{strength:'내구도 +6%로 함대 호위의 지속력이 높습니다.',weakness:'화력·장갑의 추가 보너스는 없습니다.'}
};
export function primaryFirepower(s:Ship){return Math.round(s.damage*(s.classId==='CV'?(s.gear?.aircraftDamage||1):s.classId==='SS'?(s.gear?.torpedoDamage||1):(s.gear?.mainDamage||1)));}
