// Stable ID 308 preserves the former Antarctic anchorage in existing saves.
export const ANTARCTIC_PORT=308;
export const ANTARCTIC_NAME='집행 전단 임시 주둔 기지';
export const EXECUTION_FLEET='집행 전단' as const;
export const ANTARCTIC_DESCRIPTION='이 세상 어디에서도 본 적 없는, 불가사의한 마법이 깃든 곳. 이곳은 광기의 산맥인가, 피리 레이스의 지도 속 미지의 낙원인가.';
export const ANTARCTIC_QUEST='머나먼 남쪽, 얼어붙은 땅 위의 불가사의한 구조물';
export const ANTARCTIC_STORY='공간 이동 오류로 이 세계에 불시착한 집행 전단의 인간 병력. 누구의 손길도 닿지 않은 얼어붙은 땅에서 우주선 잔해를 해체하고 개조하여 임시 기지를 세웠습니다.';
export const isExecutionPort=(id:number)=>id===ANTARCTIC_PORT;
