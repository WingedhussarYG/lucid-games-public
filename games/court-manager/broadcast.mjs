const brands=[["KOR", "한성 테크놀로지"], ["KOR", "대한 모빌리티"], ["USA", "Northstar Capital"], ["JPN", "Kensei Industries"], ["FRA", "Valmont Group"], ["GBR", "Meridian Media"], ["KOR", "삼영그룹"], ["KOR", "지엘그룹"], ["KOR", "한성그룹"], ["KOR", "PL그룹"], ["KOR", "CM미디어"], ["KOR", "해담 세미콘"], ["KOR", "서린 에너지"], ["KOR", "미래 오션테크"], ["KOR", "하늘 플랫폼"], ["KOR", "도림 리테일"], ["KOR", "태산 스틸"], ["KOR", "솔빛 금융"], ["KOR", "원일 푸드앤컬처"], ["USA", "Atlas Cloud"], ["USA", "Redwood Devices"], ["USA", "Pioneer Market"], ["USA", "Orbit Compute"], ["USA", "Prairie Holdings"], ["USA", "Silver Screen Global"], ["USA", "Frontier Aerospace"], ["USA", "Harborstone Equity"], ["GER", "Rheinwerk Systems"], ["GER", "Adler Mobility"], ["FRA", "Maison Aurelle"], ["GBR", "Crownbridge Capital"], ["ITA", "Bellini Motori"], ["NED", "Delta Lithography"], ["SUI", "Helvetia Consumer"], ["SWE", "Nordhaven Networks"], ["AUS", "Southern Ore"], ["BRA", "Verdelume Group"], ["MEX", "Sol Azteca"], ["CAN", "Maplecrest Partners"]]
// Localized display text for the public Sports Empire sponsor catalogue.
const headlines={US:'OFFICIAL PARTNER',KR:'공식 파트너',JP:'公式パートナー',CN:'官方合作伙伴',TW:'官方合作夥伴',PH:'OFFICIAL PARTNER',AU:'OFFICIAL PARTNER',ES:'SOCIO OFICIAL',DE:'OFFIZIELLER PARTNER',FR:'PARTENAIRE OFFICIEL',IT:'PARTNER UFFICIALE',GR:'ΕΠΙΣΗΜΟΣ ΣΥΝΕΡΓΑΤΗΣ',TR:'RESMÎ ORTAK',LT:'OFICIALUS PARTNERIS',RS:'ЗВАНИЧНИ ПАРТНЕР',IL:'שותף רשמי',BR:'PARCEIRO OFICIAL',AR:'SOCIO OFICIAL',PR:'SOCIO OFICIAL',HR:'SLUŽBENI PARTNER',SI:'URADNI PARTNER',BA:'SLUŽBENI PARTNER',ME:'ZVANIČNI PARTNER',MK:'ОФИЦИЈАЛЕН ПАРТНЕР'}
const localNames={JP:['アオカワモータース','ホシノデジタル','サンコー商事','ミライビジョン','シンセイシステムズ','アカリプレイ','カイセイ金融','ツバサレール＆ホテル'],CN:['云海商贸','天星互动','龙源出行','华川网络','金河工业','海源物流','清风传媒','荣盛资本'],TW:['雲海商貿','天星互動','龍源出行','華川網絡','金河工業','海源物流','清風傳媒','榮盛資本']}
export function advertising(m){
 const nation=m.nt||m.l==='N'?'US':m.homeNation||m.l
 const key=nation==='TP'?'TW':nation
 const pool=localNames[key]||brands.filter(r=>key==='KR'?r[0]==='KOR':/^[A-Za-z]/.test(r[1])).map(r=>r[1])
 const offset=(m.adSeed??0)+Math.floor(m.events.length/4)
 const signed=!m.nt&&m.l!=='N'&&m.partners?.length?m.partners:[]
 const live=signed.length?signed[offset%signed.length]:null
 return {label:headlines[key]||headlines.US,left:live||pool[offset%pool.length],right:pool[(offset+5)%pool.length],tone:offset%4}
}

const bound=(x,a,b)=>Math.max(a,Math.min(b,x))
const ease=t=>{t=bound(t,0,1);return t*t*(3-2*t)}
const mix=(x,y,t)=>x+(y-x)*t
// Compute the same possession in metres for the overhead and sideline views.
function formation(m,e,u){
 const a=e?.a??m.ball,sign=a?-1:1,i=e?.i??1,h=e?.h??0,x=e?.x??6*sign,z=e?.z??1
 const [attack,defence]=e?.scheme||[0,0],rush=e?.rush||attack===4
 const five=e?.five||m.five,player=(k,j)=>m.players[k][five[k][j]]
 const screen=e?.screenId==null?-1:five[a].findIndex(k=>m.players[a][k].id===e.screenId)
 const mark=e?.def==null?i:five[1-a].findIndex(k=>m.players[1-a][k].id===e.def)
 const shape=[[4.2,0],[7.2,-5.8],[7.4,5.7],[11.4,3.1],[10.1,-2.5]]
 const spots=shape.map(([bx,bz],j)=>{
  const t=ease(u/.54),cut=Math.sin(t*Math.PI)
  let tx=bx*sign,tz=bz
  if(attack===0&&j===screen){tx=sign*(6.2+5*ease((u-.29)/.38));tz=1.25-cut}
  if(attack===1&&j!==h){tx+=sign*1.1;tz+=Math.sign(bz)*.5}
  if(attack===2){tx+=sign*cut*(j%2?2:-1);tz=mix(bz,shape[(j+1)%5][1],t)}
  if(attack===3&&j===4){tx=10.95*sign;tz=1.4}
  if(j===h){tx=sign*(4+cut*1.4);tz=-2+1.3*t}
  if(j===i){tx=mix(tx,x,ease((u-.14)/.37));tz=mix(tz,z,ease((u-.14)/.37))}
  const jump=j===i&&e?.shot?.53*Math.sin(Math.PI*bound((u-.41)/.32,0,1)):0
  return [tx-sign*(1-t)*(rush?11+j*.5:3.3+j*.44),jump,tz+(j%2?1:-1)*cut*.47]
 })
 const pts=[]
 for(let k=0;k<2;k++)for(let j=0;j<5;j++){
  const d=k!==a
  const target=d&&mark>=0?(j===mark?i:j===i?mark:j):j
  let [tx,y,tz]=spots[target]
  if(d){
   const pressure=defence===2?.65:defence===0?1.45:1.02
   tx+=sign*pressure;tz*=.91
   if(defence===3){const w=target===i?.29:.66;tx=mix(tx,(shape[j][0]*.72+4)*sign,w);tz=mix(tz,shape[j][1]*.69,w)}
   if(defence===2&&j!==mark&&target===screen){tx=mix(tx,spots[h][0],.62);tz=mix(tz,spots[h][2],.62)}
   y=target===i&&e?.shot?.41*Math.sin(Math.PI*bound((u-.45)/.32,0,1)):0
  }
  if(e?.rebound){
   const close=k===e.rebound[0]&&j===e.rebound[1]
   const t=ease((u-.64)/.31)*(close?1:j>2?.57:.17)
   tx=mix(tx,sign*(11.6-.27*(j%3)),t);tz=mix(tz,(j%2?1:-1)*1.15,t)
   if(close)y+=.39*Math.sin(Math.PI*bound((u-.8)/.2,0,1))
  }
  pts.push([bound(tx,-13.48,13.48),y,bound(tz,-7,7)])
 }
 // Separate close matchups without moving the shot location.
 for(let pass=0;pass<3;pass++)for(let j=0;j<10;j++)for(let k=j+1;k<10;k++){
  const p=pts[j],q=pts[k],dx=p[0]-q[0],dz=p[2]-q[2],dist=Math.hypot(dx,dz)
  if(dist>=.81)continue
  const amount=(.81-dist)/(dist||1)
  const w=j===a*5+i?0:k===a*5+i?1:.5
  for(const [r,f] of [[p,w],[q,w-1]]){
   r[0]=bound(r[0]+(dist?dx:1)*amount*f,-13.53,13.53)
   r[2]=bound(r[2]+dz*amount*f,-7.04,7.04)
  }
 }
 return pts
}

// Fixed physical time steps keep contact resolution independent of playback rate and camera.
const trajectories=new WeakMap(),steps=108
const interpolate=(a,b,t)=>a.map((x,k)=>mix(x,b[k],t))
function solve(m,e){
 const a=e.a,sign=a?-1:1,players=e.five.flatMap((f,k)=>f.map(i=>m.players[k][i]))
 const duration=Math.max(5.4,Math.min(9.5,e.elapsed||7))
 const dt=duration/steps,v=players.map(()=>[0,0,0]),prev=m.events[m.events.indexOf(e)-1]
 const old=prev&&trajectories.get(prev)
 let pts=formation(m,e,0)
 if(old)pts=players.map((p,j)=>old.end.get(p.id)?.slice()||pts[j])
 const path=[]
 for(let n=0;n<=steps;n++){
  const target=formation(m,e,Math.min(1,(n+3)/steps))
  for(const [j,p] of pts.entries()){
   const top=4.8+(players[j].speed||60)*.04,dx=target[j][0]-p[0],dz=target[j][2]-p[2]
   const gain=Math.min(7,top/Math.max(.001,Math.hypot(dx,dz)))
   const ax=dx*gain-v[j][0],az=dz*gain-v[j][2],acc=Math.min(1,dt*10/Math.max(.001,Math.hypot(ax,az)))
   v[j][0]+=ax*acc;v[j][2]+=az*acc
   p[0]+=dt*v[j][0];p[2]+=dt*v[j][2]
   p[1]=target[j][1]
  }
  for(let pass=0;pass<4;pass++)for(let j=0;j<10;j++)for(let k=j+1;k<10;k++){
   const p=pts[j],q=pts[k],dx=p[0]-q[0],dz=p[2]-q[2],d=Math.hypot(dx,dz)
   if(d>=.78)continue
   const nx=d?dx/d:1,nz=d?dz/d:0
   const w=(players[k].power+50)/(players[k].power+players[j].power+100)||.5
   const impulse=Math.max(0,(v[k][0]-v[j][0])*nx+(v[k][2]-v[j][2])*nz)
   for(const [index,bias] of [[j,w],[k,w-1]]){
    pts[index][0]+=nx*(.78-d)*bias;pts[index][2]+=nz*(.78-d)*bias
    v[index][0]+=nx*impulse*bias;v[index][2]+=nz*impulse*bias
   }
  }
  for(const p of pts){p[0]=bound(p[0],-13.52,13.52);p[2]=bound(p[2],-7.06,7.06)}
  path.push(pts.map(p=>p.slice()))
 }
 const at=(u,j)=>path[Math.round(steps*u)][j]
 const hand=(u,j,y)=>{const [x,h,z]=at(u,j);return [x+.16*sign,y+h,z]}
 const shooter=5*a+e.i,handler=5*a+e.h
 const start=hand(.56,shooter,(players[shooter].height||195)/100+.36)
 const rim=[12.4*sign,3.05,0],made=e.pts-e.ft>0||!e.shot&&e.ft>0
 const board=made&&Math.abs(start[0])>9&&Math.abs(start[2])>1
 const end=e.event==='block'?hand(.64,5*(1-a)+Math.max(0,e.five[1-a].findIndex(j=>m.players[1-a][j].id===e.def)),2.42):
  board?[12.79*sign,3.42,.12*Math.sign(start[2])]:made?rim:[12.2*sign,3.1,Math.sign(start[2]||1)*.13]
 const release=.56,impact=e.event==='block'?.65:board?.78:.84
 const ball=[]
 for(let n=0;n<=steps;n++){
  const u=n/steps,pos=path[n][shooter],h=path[n][handler]
  let b
  if(u<.215){
   const phase=u/.215*2%1
   b=[h[0]+.2*sign,.12+1.04*(1-(phase*2-1)**2),h[2]]
  }else if(u<.43)b=arc(hand(.215,handler,1.16),hand(.43,shooter,1.48),(u-.215)/.215,.44)
  else if(e.event==='turnover'||e.event==='steal'){
   const def=5*(1-a)+Math.max(0,e.five[1-a].findIndex(j=>m.players[1-a][j].id===e.def))
   const t=ease((u-.43)/.43)
   b=interpolate(hand(.43,shooter,1.48),hand(u,def,1.1),t);b[1]-=Math.sin(t*Math.PI)*1.04
  }else if(u<release)b=interpolate(hand(.43,shooter,1.48),start,ease((u-.43)/.13))
  else if(!e.shot&&!e.fta)b=hand(u,shooter,1.35)
  else if(u<impact)b=arc(start,end,(u-release)/(impact-release),e.event==='block'?.27:.76+Math.hypot(start[0]-end[0],start[2]-end[2])*.066)
  else if(made){
   if(u<.84)b=arc(end,rim,(u-impact)/(.84-impact),.18)
   else{
    const t=(u-.84)/.16
    b=[rim[0]-.27*sign*t,Math.max(.12,3.05-4.905*(t*.78)**2),0]
   }
  }else{
   const r=e.rebound?5*e.rebound[0]+e.rebound[1]:handler
   b=arc(end,hand(1,r,1.65),(u-impact)/(1-impact),e.event==='block'?.52:.9)
  }
  if(old&&u<.1)b=interpolate(old.ball[steps],b,ease(u/.1))
  ball.push(b)
 }
 return {path,ball,end:new Map(players.map((p,j)=>[p.id,path[steps][j]]))}
}
function arc(start,end,t,seconds){
 const point=interpolate(start,end,t)
 point[1]+=4.905*seconds*seconds*t*(1-t)
 return point
}
export function frame(m,e,u){
 if(!e)return {pts:formation(m,e,0),ball:[0,1.1,0],sign:m.ball?-1:1}
 if(!trajectories.has(e))trajectories.set(e,solve(m,e))
 const {path,ball}=trajectories.get(e),t=bound(u,0,1)*steps,n=Math.min(steps-1,Math.floor(t))
 return {pts:path[n].map((p,j)=>interpolate(p,path[n+1][j],t-n)),ball:interpolate(ball[n],ball[n+1],t-n),sign:e.a?-1:1}
}
export function reaction(m,e,u,j){
 if(!e)return 0
 const team=j%6===2?1:0,defensive=['block','steal'].includes(e.event)
 const fav=defensive?1-e.a:e.pts?e.a:e.rebound?.[0]
 if(fav===undefined)return 0
 const seed=((j*157+e.q*41+e.left*3)%389)/389
 const close=Math.abs(e.score[0]-e.score[1])<6&&e.q>=4
 const delay=(defensive?.61:.81)+seed*.12
 const amplitude=(.46+seed*.54)*(close||e.three?1:.73)*(j%6>=3?.62:1)
 return (team===fav?1:-.38)*amplitude*ease((u-delay)*13)
}
