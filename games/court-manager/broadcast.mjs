const brands=[["KOR", "한성 테크놀로지"], ["KOR", "대한 모빌리티"], ["USA", "Northstar Capital"], ["JPN", "Kensei Industries"], ["FRA", "Valmont Group"], ["GBR", "Meridian Media"], ["KOR", "삼영그룹"], ["KOR", "지엘그룹"], ["KOR", "한성그룹"], ["KOR", "PL그룹"], ["KOR", "CM미디어"], ["KOR", "해담 세미콘"], ["KOR", "서린 에너지"], ["KOR", "미래 오션테크"], ["KOR", "하늘 플랫폼"], ["KOR", "도림 리테일"], ["KOR", "태산 스틸"], ["KOR", "솔빛 금융"], ["KOR", "원일 푸드앤컬처"], ["USA", "Atlas Cloud"], ["USA", "Redwood Devices"], ["USA", "Pioneer Market"], ["USA", "Orbit Compute"], ["USA", "Prairie Holdings"], ["USA", "Silver Screen Global"], ["USA", "Frontier Aerospace"], ["USA", "Harborstone Equity"], ["GER", "Rheinwerk Systems"], ["GER", "Adler Mobility"], ["FRA", "Maison Aurelle"], ["GBR", "Crownbridge Capital"], ["ITA", "Bellini Motori"], ["NED", "Delta Lithography"], ["SUI", "Helvetia Consumer"], ["SWE", "Nordhaven Networks"], ["AUS", "Southern Ore"], ["BRA", "Verdelume Group"], ["MEX", "Sol Azteca"], ["CAN", "Maplecrest Partners"]]
// Localized display text for the public Sports Empire sponsor catalogue.
const headlines={US:'OFFICIAL PARTNER',KR:'공식 파트너',JP:'公式パートナー',CN:'官方合作伙伴',TW:'官方合作夥伴',PH:'OFFICIAL PARTNER',AU:'OFFICIAL PARTNER',ES:'SOCIO OFICIAL',DE:'OFFIZIELLER PARTNER',FR:'PARTENAIRE OFFICIEL',IT:'PARTNER UFFICIALE',GR:'ΕΠΙΣΗΜΟΣ ΣΥΝΕΡΓΑΤΗΣ',TR:'RESMÎ ORTAK',LT:'OFICIALUS PARTNERIS',RS:'ЗВАНИЧНИ ПАРТНЕР',IL:'שותף רשמי',BR:'PARCEIRO OFICIAL',AR:'SOCIO OFICIAL',PR:'SOCIO OFICIAL',HR:'SLUŽBENI PARTNER',SI:'URADNI PARTNER',BA:'SLUŽBENI PARTNER',ME:'ZVANIČNI PARTNER',MK:'ОФИЦИЈАЛЕН ПАРТНЕР'}
const localNames={JP:['アオカワモータース','ホシノデジタル','サンコー商事','ミライビジョン','シンセイシステムズ','アカリプレイ','カイセイ金融','ツバサレール＆ホテル'],CN:['云海商贸','天星互动','龙源出行','华川网络','金河工业','海源物流','清风传媒','荣盛资本'],TW:['雲海商貿','天星互動','龍源出行','華川網絡','金河工業','海源物流','清風傳媒','榮盛資本']}
export function advertising(m){
 const nation=m.nt||m.l==='N'?'US':m.homeNation||m.l
 const key=nation==='TP'?'TW':nation
 const pool=localNames[key]||brands.filter(r=>key==='KR'?r[0]==='KOR':/^[A-Za-z]/.test(r[1])).map(r=>r[1])
 const offset=(m.adSeed??0)+Math.floor(m.events.length/4)
 return {label:headlines[key]||headlines.US,left:pool[offset%pool.length],right:pool[(offset+5)%pool.length],tone:offset%4}
}

const bound=(x,a,b)=>Math.max(a,Math.min(b,x))
const ease=t=>{t=bound(t,0,1);return t*t*(3-2*t)}
const mix=(x,y,t)=>x+(y-x)*t
// Compute the same possession in metres for the overhead and sideline views.
export function frame(m,e,u){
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
 const p=pts[a*5+i],q=pts[a*5+h]
 const f=ease((u-.215)/.215),t=bound((u-.56)/.32,0,1)
 let ball=[mix(q[0],p[0],f)+.22*sign,u<.215?.2+Math.abs(Math.cos(u*29))*1.03:1.22+f*(p[1]+1.1)+.42*Math.sin(f*Math.PI),mix(q[2],p[2],f)]
 if(e?.event==='steal'||e?.event==='turnover'){
  const r=pts[5*(1-a)+(mark<0?i:mark)],b=ease((u-.45)/.44)
  ball=[mix(p[0],r[0],b),1.25-Math.sin(b*Math.PI),mix(p[2],r[2],b)]
 }else if(t&&e&&(e.shot||e.fta)){
  const release=2.36+Math.min(.55,(player(a,i)?.height||190)/400)
  const apex=3.9+Math.hypot(12.4*sign-x,z)*.19
  ball=[mix(x,12.4*sign,t),mix(release,3.05,t)+4*(apex-(release+3.05)/2)*t*(1-t),z*(1-t)]
  if(u>.88){
   const b=(u-.88)/.12,r=e.rebound?pts[5*e.rebound[0]+e.rebound[1]]:[12.4*sign,0,0]
   ball=[mix(12.4*sign,r[0],b),3.05-(e.rebound?1.02:2.75)*b*b+(e.rebound?.31:0)*Math.sin(b*Math.PI),r[2]*b]
  }
 }
 return {pts,ball,sign}
}
