// Where the 22 players and the ball stand during the current play, in field yards (x 0–120 including both end zones
// as the offence sees it, y 0–53.3 across). The 2D field draws it; the 3D view stages the same positions, so both
// views always show the same play. Pure: no React, no DOM.
import type {Game,Match,Player} from '@/lib/football-types';
const lerp=(a:number,b:number,t:number)=>a+(b-a)*t;
const smooth=(t:number)=>{const x=Math.max(0,Math.min(1,t));return x*x*(3-2*x);};
export type Placement={offense:0|1;attackRight:boolean;los:number;firstDown:number;offensePoints:[number,number][];defensePoints:[number,number][];ball:[number,number];height:number;offenseIDs:string[];defIDs:string[];kind:string};
export function playPlacement(g:Game|undefined,m:Match|null|undefined,p:number,players?:Map<string,Player>):Placement{
 const play=m?.play,offense=(play?.offense??0) as 0|1,seq=m?.sequence??0;
 const attackRight=!m||m.league==='CFB'&&m.quarter>4?true:(offense===0)===(Math.floor((Math.min(m.quarter,4)-1)/1)%2===0);
 const raw=(play?.start??35),los=10+raw;
 const yard=Math.min(100,Math.max(0,play?.end??35));const kind=play?.kind??'ready';const passing=['pass','incomplete','interception'].includes(kind)||(kind==='touchdown'&&!!play?.target);const kicking=['kickoff','punt','fieldgoal','pat'].includes(kind),kickoff=kind==='kickoff'||kind==='ready'&&m?.phase==='kickoff';
 const origin:Array<[number,number]>=[[los-.5,26.65],[los-.5,23.6],[los-.5,29.7],[los-.5,20.6],[los-.5,32.7],[los-(play?.formation==='I-Form'?1.8:5),26.65],[los-7,31],[los-1.8,16],[los-.5,5],[los-.5,48],[los-1.8,40]];
 if(play?.formation==='I-Form')origin[10]=[los-4,26.65];if(play?.formation==='Pistol')origin[6]=[los-8,26.65];if(play?.formation==='Empty')origin[6]=[los-1.8,11];
 const offenseIDs=m?.lineups[offense]??[],defIDs=m?.defenses[offense===0?1:0]??[];
 // personnel packages: a second back lines up behind the quarterback, extra tight ends next to the tackles
 if(players&&play?.pkg)offenseIDs.forEach((id,i)=>{if(i<7)return;const pos=players.get(id)?.pos;if(pos==='RB')origin[i]=[los-4,26.65];else if(pos==='TE'&&i!==7)origin[i]=[los-1.8,i===10?37.5:i===9?14.5:38];});
 const defensive:Array<[number,number]>=[[los+1.3,20],[los+1.3,24.5],[los+1.3,29],[los+1.3,33.5],[los+5,20],[los+5,27],[los+5,34],[los+3,5],[los+3,48],[los+13,20],[los+15,36]];
 const pack=g?.teams.find(t=>t.id===(offense===0?m?.away:m?.home))?.tactics.defense;if(pack==='3-4')defensive[3]=[los+5,40];if(pack==='Nickel')defensive[6]=[los+4,12];if(pack==='Dime'){defensive[5]=[los+5,41];defensive[6]=[los+4,12];}
 const runnerIndex=passing?Math.max(7,offenseIDs.indexOf(play?.target??'')):kind==='kneel'||kind==='sack'?5:6;
 const runnerY=kind==='run'||kind==='touchdown'&&!passing?play?.call==='outside'?42:29:origin[runnerIndex]?.[1]??32;
 const endX=10+yard;const routeTime=smooth(p/.6),runTime=smooth((p-(passing?.56:.2))/(passing?.36:.65));
 const offensePoints=origin.map(([x,y],i):[number,number]=>{
  if(!seq)return [x,y];if(kicking){if(i<5)return [x+smooth(p)*2,y];return [lerp(x,Math.min(110,endX-(i%4)*2),smooth((p-.18)/.75)),lerp(y,10+(i*7)%40,smooth(p))];}
  if(i<5)return [x+smooth(p/.4)*(passing?-.9:2.1),y+Math.sin((i+1)*2)*smooth(p/.45)*.8];
  if(i===5)return [x-smooth(p/.35)*(passing?2:0),y];
  if(i===runnerIndex){const catchX=passing?Math.min(endX,los+(play?.call==='deep'?24:9)):los-2;return [lerp(lerp(x,catchX,routeTime),endX,runTime),lerp(y,runnerY,runTime)+Math.sin(p*Math.PI)*1.1];}
  return [x+smooth(p/.75)*(passing?10+(i%3)*5:3+(i%2)*3),y+Math.sin(i)*smooth(p)*3];
 });
 if(kickoff){for(let i=0;i<11;i++){const y=4+i*4.5;offensePoints[i]=i===6?[lerp(14,10+yard,smooth((p-.48)/.5)),29]:[lerp(i%2?43:40,48+(i%3),smooth((p-.42)/.55)),y];}}
 const carrier=offensePoints[runnerIndex]??origin[6],qb=offensePoints[5];
 const defensePoints=defensive.map(([x,y],i):[number,number]=>{if(!seq)return [x,y];if(i<4&&p<.58&&!kicking)return [lerp(x,los-(passing?1.8:-1),smooth(p/.55)),lerp(y,26+(i-1.5)*3,smooth(p/.6))];const target=kicking?[Math.min(110,endX),runnerY]:carrier;const pursuit=smooth((p-.16-(i<4?.08:0))/.8);return [lerp(x,target[0]+(i===5?.3:((i%4)-1.5)*1.7),pursuit),lerp(y,target[1]+(i===5?.2:((i%5)-2)*1.3),pursuit)];});
 if(kickoff){for(let i=0;i<11;i++)defensePoints[i]=[lerp(i===10?75:50,10+yard+1+(i%3),smooth((p-.36)/.64)),lerp(4+i*4.5,29+(i-5)*1.1,smooth((p-.36)/.64))];}
 let ball:[number,number]=[los,26.65];let height=0;if(seq){if(kicking){ball=[lerp(los,endX,smooth(p/.75)),lerp(26.65,runnerY,smooth(p/.75))];height=Math.sin(Math.min(1,p/.75)*Math.PI)*9;}else if(p<.17)ball=[lerp(los,qb[0],smooth(p/.17)),26.65];else if(passing){if(p<.38)ball=qb;else if(p<.63){const v=(p-.38)/.25;ball=[lerp(qb[0],carrier[0],v),lerp(qb[1],carrier[1],v)];height=Math.sin(v*Math.PI)*3;}else ball=kind==='incomplete'?[endX,runnerY+2]:kind==='interception'?defensePoints[5]:carrier;}else ball=p<.3?[lerp(qb[0],carrier[0],smooth((p-.17)/.13)),lerp(qb[1],carrier[1],smooth((p-.17)/.13))]:carrier;}
 if(kickoff&&seq){if(p<.48){const flight=smooth(p/.48);ball=[lerp(75,14,flight),lerp(48,29,flight)];height=Math.sin(flight*Math.PI)*11;}else{ball=carrier;height=0;}}
 return {offense,attackRight,los,firstDown:Math.min(110,los+(m?.toGo??10)),offensePoints,defensePoints,ball,height,offenseIDs,defIDs,kind};
}
