import {roleMovement} from './tactical-roles';
import {tacticPositions} from './formations';
import {POSITIONS,type Game,type Match} from './game';
/** Where figure `i` (0–10 home, 11–21 away) wants to stand at time `now` (ms), in pitch percentages.
 *  One function for every live view: the 2D pitch and the 3D view both place their players with it. */
export function matchPlacement(g:Game,m:Match,i:number,now:number):{x:number;y:number}{
 const ownHome=m.home===g.teamId,active=!m.finished&&(m.clock?.running??!m.half);
 const bx=Number.isFinite(m.ball[0])?Math.max(1,Math.min(99,m.ball[0])):50,by=Number.isFinite(m.ball[1])?Math.max(1,Math.min(99,m.ball[1])):50;
 const away=i>=11,j=i%11,own=away?!ownHome:ownHome;const [px,py]=(own?tacticPositions(g.tactics):POSITIONS['4-3-3'])[j]||POSITIONS['4-3-3'][j];const attacking=(m.owner>=11)===away;let x=away?100-px:px,y=py;const dir=away?-1:1;if(j===0){x+=(bx-50)*.045;y+=(by-50)*.14;}else{x+=(bx-50)*.17+dir*(attacking?6:-4);y+=(by-py)*.19;const pid=(away?m.awayXI:m.homeXI)[j],ins=own?g.tactics.instructions?.[pid]:undefined;if(ins?.duty==='attack'&&attacking)x+=dir*5;if(ins?.duty==='hold')x-=dir*3;if(ins?.press==='high'&&!attacking){x+=(bx-x)*.10;y+=(by-y)*.10;}if(active){x+=Math.sin(now/2300+i*1.7)*1.8;y+=Math.sin(now/1700+i*2.3)*1.7;}if(m.owner===i){x=bx-dir*.8;y=by;}}
 if(own){const id=(away?m.awayXI:m.homeXI)[j],point=roleMovement(g.tactics,id,j,away?100-bx:bx,by,attacking,active?now/2300:0);x=away?100-point[0]:point[0];y=point[1];if(m.owner===i){x=bx-dir*.8;y=by;}}
 x=Number.isFinite(x)?Math.max(4,Math.min(96,x)):(away?100-px:px);y=Number.isFinite(y)?Math.max(6,Math.min(94,y)):py;
 return {x,y};
}
