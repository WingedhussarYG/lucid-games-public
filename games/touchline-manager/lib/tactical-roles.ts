import type {Tactics} from './game';
import {tacticRoles,tacticPositions} from './formations';
import {defencePoint} from './team-shape';
export type TeamOrders={width:'narrow'|'standard'|'wide';tempo:'slow'|'normal'|'fast';line:'deep'|'standard'|'high';transition:'hold'|'counter'|'counterpress';focus:'mixed'|'central'|'wings'};
export const DEFAULT_TEAM:TeamOrders={width:'standard',tempo:'normal',line:'standard',transition:'hold',focus:'mixed'};
type TacticalRole={id:string;name:string;positions:string[];description:string;advance:number;infield:number;roam:number;press:number;receive:number;shoot:number};
const r=(id:string,name:string,positions:string,description:string,advance=0,infield=0,roam=1,press=1,receive=1,shoot=1):TacticalRole=>({id,name,positions:positions.split(' '),description,advance,infield,roam,press,receive,shoot});
export const TACTICAL_ROLES=[
 r('goalkeeper','골키퍼','GK','골문을 지키고 안전하게 배급합니다.',0,0,.2,.2,.3,.01),
 r('sweeper_keeper','스위퍼 키퍼','GK','수비 뒤 공간을 커버하고 빌드업에 가담합니다.',5,0,.5,.5,.6,.01),
 r('centre_back','중앙 수비수','CB','수비 대형을 유지하고 상대 공격수를 마크합니다.',0,0,.3,.9,.65,.35),
 r('ball_playing','볼 플레이잉 수비수','CB','후방에서 공을 받고 전진 패스를 전개합니다.',2,0,.5,.8,1.3,.4),
 r('stopper','스토퍼','CB','수비선 앞에서 상대에게 먼저 접근합니다.',4,0,.6,1.4,.6,.4),
 r('cover','커버 수비수','CB','다른 수비수보다 뒤에 남아 침투를 차단합니다.',-4,0,.4,.6,.6,.25),
 r('fullback','풀백','LB RB','측면 수비와 지원을 균형 있게 수행합니다.',1,0,.7,1,1,.5),
 r('wingback','윙백','LB RB LWB RWB','터치라인을 따라 전진하고 오버래핑합니다.',7,-5,1.2,1.1,1.1,.7),
 r('inverted_back','인버티드 풀백','LB RB LWB RWB','공격 시 중앙으로 들어와 중원 숫자를 늘립니다.',4,14,.6,.9,1.25,.55),
 r('anchor','앵커','DM','수비진 앞 중앙을 지키며 전진을 억제합니다.',-4,0,.15,.6,.85,.2),
 r('halfback','하프백','DM','빌드업 시 중앙 수비수 사이로 내려갑니다.',-9,0,.3,.65,1,.15),
 r('deep_playmaker','딥라잉 플레이메이커','DM CM','낮은 위치에서 공을 받아 전진 패스를 공급합니다.',-3,0,.6,.65,1.7,.45),
 r('ball_winner','볼 위닝 미드필더','DM CM','공 주변으로 적극 접근해 탈취를 시도합니다.',0,0,1.1,1.6,1,.5),
 r('central_midfielder','중앙 미드필더','CM','중앙에서 공격과 수비를 연결합니다.',1,0,.8,1,1.2,.8),
 r('box_to_box','박스 투 박스','CM','양쪽 페널티 지역 사이를 넓게 왕복합니다.',6,0,1.8,1.3,1.2,1.1),
 r('mezzala','메짤라','CM','공격 시 측면 하프스페이스로 전진합니다.',6,-10,1.2,1,1.2,1.15),
 r('advanced_playmaker','어드밴스드 플레이메이커','CM AM','상대 중원과 수비 사이에서 패스를 연결합니다.',3,7,1.1,.7,1.7,.9),
 r('wide_midfielder','와이드 미드필더','LM RM','측면 폭을 유지하고 풀백을 지원합니다.',1,-4,.7,1,1.1,.65),
 r('winger','윙어','LM RM LW RW','측면에서 넓게 전진하여 크로스를 노립니다.',7,-6,1.1,1,1.1,1.15),
 r('inverted_winger','인버티드 윙어','LM RM LW RW','공격 시 측면에서 안으로 들어와 패스와 슈팅을 연결합니다.',5,14,1.1,1,1.25,1.25),
 r('inside_forward','인사이드 포워드','LW RW','측면에서 골문 방향으로 대각 침투합니다.',10,18,1.1,.85,.95,1.65),
 r('raumdeuter','라움도이터','AM LM RM LW RW SS','공을 오래 소유하기보다 수비 사이 빈 공간으로 침투합니다.',11,11,1.5,.5,.7,1.7),
 r('attacking_midfielder','공격형 미드필더','AM','최전방 뒤에서 공격을 지원합니다.',5,0,1,1,1.3,1.2),
 r('shadow_striker','섀도 스트라이커','AM SS','최전방 공격수 뒤에서 페널티 지역으로 침투합니다.',11,0,1.2,1.1,.8,1.75),
 r('false_nine','폴스 나인','ST SS','중원으로 내려와 패스를 받고 수비수를 끌어냅니다.',-10,0,1.4,.7,1.6,1.1),
 r('deep_forward','딥라잉 포워드','ST SS','전방에서 내려와 연계하고 동료 침투를 돕습니다.',-5,0,1,.8,1.4,1.2),
 r('target_forward','타깃 포워드','ST','중앙에서 공을 지키고 크로스와 긴 패스를 받습니다.',2,8,.35,.6,1.4,1.6),
 r('pressing_forward','프레싱 포워드','ST SS','상대 빌드업을 적극 압박합니다.',3,0,1.3,1.7,.85,1.35),
 r('advanced_forward','어드밴스드 포워드','ST SS','수비 뒷공간으로 침투해 득점을 노립니다.',8,0,1.3,.8,.9,1.8),
 r('poacher','포처','ST','페널티 지역에 머물며 마무리에 집중합니다.',10,0,.35,.4,.6,2),
] as const;
const defaults:Record<string,string>={GK:'goalkeeper',CB:'centre_back',LB:'fullback',RB:'fullback',LWB:'wingback',RWB:'wingback',DM:'anchor',CM:'central_midfielder',AM:'attacking_midfielder',LM:'wide_midfielder',RM:'wide_midfielder',LW:'winger',RW:'winger',SS:'deep_forward',ST:'advanced_forward'};
export const rolesFor=(position:string)=>TACTICAL_ROLES.filter(r=>r.positions.includes(position));
export function tacticalRole(t:Tactics,id:string,slot:number){const pos=tacticRoles(t)[slot]||'CM',chosen=TACTICAL_ROLES.find(r=>r.id===t.playerRoles?.[id]&&r.positions.includes(pos));return chosen||TACTICAL_ROLES.find(r=>r.id===defaults[pos])||TACTICAL_ROLES[0];}
export function roleMovement(t:Tactics,id:string,slot:number,bx:number,by:number,attacking:boolean,phase=0):[number,number]{
 // FB-05: without the ball a player starts from his slot in the defensive shape (lib/team-shape.ts).
 const role=tacticalRole(t,id,slot),team={...DEFAULT_TEAM,...t.team},[px,py]=!attacking&&slot>0?defencePoint(t,slot):tacticPositions(t)[slot]||[50,50],ins=t.instructions?.[id];
 let x=px,y=50+(py-50)*(team.width==='wide'?1.2:team.width==='narrow'?.78:1);
 if(slot===0)return [Math.max(4,Math.min(22,px+role.advance+(bx-50)*.045)),50+(by-50)*.14];
 x+=(team.line==='high'?5:team.line==='deep'?-5:0)+(bx-50)*.16;
 if(attacking){x+=4+role.advance;y+=(50-y)*role.infield/35;if(team.transition==='counter')x+=4;if(team.focus==='wings'&&Math.abs(py-50)>15)y+=Math.sign(py-50)*3;if(team.focus==='central')y+=(50-y)*.13;if(ins?.duty==='attack')x+=4;}
 else {x-=4;x+=(bx-x)*.08*role.press;y+=(by-y)*.12*role.press;if(team.transition==='counterpress'){x+=(bx-x)*.1;y+=(by-y)*.1;}if(ins?.press==='high'){x+=(bx-x)*.1;y+=(by-y)*.1;}}
 if(ins?.duty==='hold')x=Math.min(x,px+1);if(ins?.press==='low'&&!attacking)y=py+(y-py)*.5;
 x+=Math.sin(phase+slot*1.7)*role.roam;y+=Math.sin(phase*.8+slot*2.3)*role.roam;
 return [Math.max(5,Math.min(94,x)),Math.max(6,Math.min(94,y))];
}
export function teamEffects(t:Tactics){const o={...DEFAULT_TEAM,...t.team};return {shot:(o.tempo==='fast'?.035:o.tempo==='slow'?-.025:0)+(o.transition==='counter'?.025:0),control:o.tempo==='slow'?1.8:o.tempo==='fast'?-1:0,exposure:(o.line==='high'?.022:o.line==='deep'?-.012:0)+(o.transition==='counterpress'?.012:0),fatigue:o.tempo==='fast'||o.transition==='counterpress'?1.15:o.tempo==='slow'?.92:1};}
