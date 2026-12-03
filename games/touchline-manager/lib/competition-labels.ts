import type {Fixture} from './game';

const phases:Record<string,string>={announced:'규정 확정 대기',split:'파이널 스플릿','pro-playoff':'준결승 진출 플레이오프','gold-playin':'대륙선수권 진출 플레이인','gold-prelim':'대륙선수권 최종 예선','entry-playin':'챔피언스컵 진출 플레이인',promotion:'승강 플레이오프',league:'리그 페이즈',groups:'조별리그',regular:'정규리그',round128:'128강',round64:'64강',round32:'32강',round16:'16강',quarter:'8강',semi:'준결승',final:'결승',playoff:'플레이오프',friendly:'친선 경기','third-place':'3·4위전','qual-groups':'지역 예선 조별리그','qual-1':'예선 1라운드','qual-2':'예선 2라운드','qual-3':'예선 3라운드','qual-playoff':'본선 진출 플레이오프','intercontinental-playoff':'대륙간 플레이오프','qual-final':'대륙간 플레이오프 결승','africa-pacific':'아프리카·태평양 플레이오프','africa-asia':'아프리카·아시아·태평양컵',americas:'미주 더비',challenger:'챌린저컵','regional-playoff':'지역 플레이오프','bar-league':'승강 플레이오프 리그','ned-bar1':'승강 플레이오프 1라운드','ned-bar2':'승강 플레이오프 2라운드','ned-bar3':'승강 플레이오프 3라운드','promotion-bar':'승강 플레이오프','europe-sf':'유럽대회 진출 플레이오프 준결승','europe-final':'유럽대회 진출 플레이오프 결승','italy-title':'우승 결정전','italy-down':'강등 결정전','lower-playout':'강등 플레이오프','prom-pre':'승격 플레이오프 예선','prom-sf':'승격 플레이오프 준결승','prom-final':'승격 플레이오프 결승',elimination:'플레이오프 1라운드'};
export function competitionStage(f:Pick<Fixture,'phase'|'group'>){
 const phase=phases[f.phase||'']||f.phase||'경기';
 const group=f.group===undefined?'':/^\d+$/.test(f.group)?String.fromCharCode(65+Number(f.group)):f.group;
 return phase+(group?' · '+group+'조':'');
}
