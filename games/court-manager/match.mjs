export const seq=(n,f=i=>i)=>Array.from({length:n},(_,i)=>f(i)),clamp=(x,a=1,b=99)=>Math.max(a,Math.min(b,x)),sum=(a,f=x=>x)=>a.reduce((s,v)=>s+f(v),0)
export function random(g){g.seed=(Math.imul(1664525,g.seed)+1013904223)>>>0;return g.seed/4294967296}
export const roll=(g,n)=>Math.floor(random(g)*n),pos=['PG','SG','SF','PF','C']
export const skills='speed power jump stamina finish post mid catch pull ft handle pass screen cuts iq guard help rim discipline orb drb box'.split(' ')
export const line=()=>({pts:0,fg:0,fga:0,tp:0,tpa:0,ft:0,fta:0,orb:0,drb:0,ast:0,stl:0,blk:0,to:0,pf:0,sec:0,pm:0})
export function add(a,b){for(const k in a)if(typeof b[k]==='number')a[k]+=b[k];return a}
export const rules=l=>l==='U'?{periods:2,duration:1200,clock:30,reset:20,limit:5,bonus:7,outs:4}:l==='US'?{periods:4,duration:720,clock:24,reset:14,limit:6,bonus:5,outs:7}:{periods:4,duration:600,clock:24,reset:14,limit:5,bonus:5,outs:5}
export const plan=()=>({pace:1,attack:0,def:0,crash:1,handler:0,screenBy:0,focus:0,style:0})
export function game(seed,l,teams,plans=[plan(),plan()]){
 const r=rules(l)
 let m={seed,l,r,teams,plans,players:teams.map(t=>t.players.map(p=>({...p,stat:line(),energy:100-p.fatigue,off:0}))),five:[[],[]],score:[0,0],fouls:[0,0],outs:[r.outs,r.outs],q:1,left:r.duration,clock:r.clock,elapsed:0,ball:seed%2,start:seed%2,events:[],groups:[{},{}],sub:[{},{}],dead:true,done:false}
 rotate(m);return m
}
function eligible(p,m){return p&&!p.hurt&&!p.red&&p.stat.pf<m.r.limit}
function allowed(m,k,used,j){
 if(m.l!=='KR'||!m.players[k][j]?.foreign)return true
 return used.filter(i=>m.players[k][i].foreign).length<(m.q===2||m.q===3?2:1)
}
function rotate(m){
 for(let k=0;k<2;k++){
 let team=m.players[k],used=[],late=m.q>=m.r.periods&&m.left<200,style=m.plans[k].style
 for(let i=0;i<5;i++){
 let best,top=-Infinity
 for(let j=0;j<team.length;j++){
 let p=team[j];if(!eligible(p,m)||used.includes(j)||!allowed(m,k,used,j))continue
 let want=p.minutes*m.elapsed/(m.r.duration*m.r.periods),fit=Math.abs(p.pos-i)
 let s=p.rating*.52-fit*13+p.energy*.34+(p.start?6:0)+clamp(want-p.stat.sec/60,-5,6)*4.8+(p.minutes?0:-100)
 if(p.ramp&&p.stat.sec>=60*(p.ramp===3?12:p.ramp===2?18:24))s-=400
 if(m.elapsed===0&&p.start)s+=100
 if(m.q<=m.r.periods){
  const period=(m.q-1)*2+Number(m.left<=m.r.duration/2)
  if(p.shifts&(1<<period))s+=36
  if(m.plans[k].stagger&&p.id===m.plans[k].stagger[period%2])s+=48
 }
 if(late&&p.close)s+=24
 if(!late&&p.stat.pf>=Math.ceil(m.q*m.r.limit/m.r.periods))s-=17
 if(style)s+=[0,p.catch+p.pass,p.rim+p.guard,p.speed*2,p.power+p.drb][style]*.38
 if(Object.values(m.sub[k]).includes(j)&&m.sub[k][i]!==j)s-=500
 if(m.sub[k][i]===j)s+=1000
 if(s>top){best=j;top=s}
 }
 if(best===undefined){m.done=true;m.forfeit=k;return}used.push(best)
 }m.five[k]=used
 }}
export function substitute(m,k,i,j){
 if(!m.dead||m.done||!Number.isInteger(i)||i<0||i>=5||m.five[k].includes(j)||!eligible(m.players[k][j],m)||Object.values(m.sub[k]).includes(j))return false
 if(!allowed(m,k,m.five[k].filter((_,n)=>n!==i),j))return false
 m.sub[k][i]=j;m.five[k][i]=j;return true
}
export function timeout(m,k){if(m.done||!m.outs[k])return false;m.outs[k]--;m.dead=true;for(let p of m.players[k])p.energy=Math.min(100,p.energy+7);rotate(m);return true}
function pick(m,a,f){let w=a.map(x=>Math.max(1,f(x))),n=random(m)*sum(w);for(let j=0;j<a.length;j++)if((n-=w[j])<0)return j;return 4}
export function step(m,log=true){
 if(m.done)return
 let a=m.ball,b=1-a,A=m.plans[a],B=m.plans[b],O=m.five[a].map(i=>m.players[a][i]),D=m.five[b].map(i=>m.players[b][i])
 let fast=A.attack===4,post=A.attack===3,kick=A.attack===1,motion=A.attack===2,drop=B.def===0,press=B.def===2,zone=B.def===3,sw=B.def===1
 let i=pick(m,O,p=>(p.id===A.focus?115:0)+p.usage+(post?p.pos*13:motion?p.cuts*.5:fast?p.speed*.4:kick?p.catch*.4:p.pos===0?28:0)+(p.role===2?12:0))
 let h=pick(m,O,(p)=>p===O[i]?0:(p.pass+p.handle)*(p.role===1?2:1)),p=O[i],d=D[sw?(i+roll(m,5))%5:i],maker=O[h]
 const pnr=A.attack===0
 let screener=O.find(x=>x.id===A.screenBy)||O[4]
 if(pnr){
  maker=O.find(x=>x.id===A.handler)||O[0]
  if(screener===maker)screener=O[4]===maker?O[3]:O[4]
  h=O.indexOf(maker)
  if(sw)d=D[i===h?O.indexOf(screener):h]
 }
 const mismatch=sw&&(p.speed-d.speed>11||p.height-d.height>9)
 const rush=m.breakFor===a
 m.breakFor=null
 let dur=Math.max(3,Math.floor(12-(m.l==="US"?2:0)+random(m)*11+(1-A.pace)*2.4-(fast?4:0)-(rush?3:0)+(post?1:0)+(m.l==='U'?3:0)))
 if(m.clock<m.r.clock)dur=Math.min(dur,4+roll(m,m.clock-2))
 let elapsed=Math.min(dur,m.left,m.clock),clock=m.clock,remaining=m.left,quarter=m.q
 m.left-=elapsed;m.elapsed+=elapsed;m.clock-=elapsed
 for(let k=0;k<2;k++)for(let j=0;j<m.players[k].length;j++){
 let x=m.players[k][j],playing=m.five[k].includes(j)
 if(playing)x.stat.sec+=elapsed
 x.energy=clamp(x.energy+elapsed*(playing?-(.047+(80-x.stamina)*.00037+(k===a?fast:press)*.01):.072),0,100)
 }
 let fatigue=(p.energy-65)*.0012+(p.morale-65)*.0005+(p.role===3&&A.attack===2? .014:0),turn=.125+.038*press+.025*kick+.017*fast+(d.guard*2-maker.handle-maker.iq)*.0008-.5*fatigue
 let three=random(m)<clamp(.355+(p.range-50)*.005+(kick?.11:post?-.19:motion?.05:0)+(zone?.08:0)+(p.role===2?.12:0),.06,.83)
 let rim=!three&&random(m)<(post?.8:.64),val=three?3:2
 let angle=(random(m)-.5)*3.36,dist=three?7.3+random(m)*.9:rim?.5+random(m)*1.35:2.7+random(m)*3.6
 let x=clamp(12.4-Math.cos(angle)*dist,-13.5,13.55)*(a?-1:1),z=clamp(Math.sin(angle)*dist,-7.1,7.1)
 let event='miss',pts=0,ft=0,fta=0,rebound=null,go=b,dead=false,shot=false,assist=false
 let r=random(m),foul=r<.093+(press?.038:0)+(rim?.028:0)+(68-d.discipline)*.0008
 if(dur>clock&&remaining>clock){p.stat.to++;event='violation';dead=true}
 else if(!foul&&r<turn+.105){event='turnover';p.stat.to++;if(random(m)<.57){d.stat.stl++;event='steal'}else dead=true}
 else{
 let shooting=foul&&random(m)<.58
 if(foul){d.stat.pf++;m.fouls[b]++;dead=true;event='foul'
 if(!shooting&&m.fouls[b]<m.r.bonus)go=a
 else fta=shooting?val:2}
 if(!foul||shooting){
 let skill=three?(A.attack===0?p.pull:p.catch):rim?(post?p.post:p.finish):p.mid
 let guard=(rim?(d.rim+D[4].help)/2+(d.role===4?4:0):d.guard)+(d.span-p.span)*.1
 let chance=(three?.351:rim?.601:.405)+(skill-68)*.0037-(guard-66)*.0026+fatigue
 chance+=three?(drop?.018:zone?.028:sw?-.015:0):(drop&&rim?-.027:sw&&p.power>d.power?.026:zone?-.024:0)
 chance+=((pnr?screener.screen:motion?p.cuts:fast?p.speed:post?p.power:maker.pass)-60)*.0015
 chance+=((maker.pass+maker.iq)-135)*.0006+(press?.013:0)+(a===0?.009:0)
 if(rim)chance+=(p.jump-d.jump)*.0006+(p.height-d.height)*.0007
 if(pnr)chance+=(maker.handle+screener.cuts-135)*.0007+(p===screener&&press?.03:0)
 chance+=((maker.chemistry??68)+(p.chemistry??68)-136)*.00032
 if(p.ramp&&p.priorInjury?.site==='wrist')chance-=.03
 if(rim&&p.ramp&&['knee','ankle','hamstring','back'].includes(p.priorInjury?.site))chance-=.035
 if(mismatch)chance+=.025
 if(rush)chance+=.062
 if(elapsed<dur)chance*=.57
 let made=random(m)<clamp(chance*(shooting?.52:1),.08,.88)
 if(!shooting||made){shot=true;p.stat.fga++;if(three)p.stat.tpa++
 if(made){event=three?'three':rim?'paint':'jumper';p.stat.fg++;if(three)p.stat.tp++;pts=val
 if(shooting)fta=1
 if(h!==i&&random(m)<.71+(motion?.12:0)){maker.stat.ast++;assist=true}
 }else if(random(m)<(rim?.15:.052)+(d.rim-65)*.001){d.stat.blk++;event='block'}}
 }
 let last=false
 for(let j=0;j<fta;j++){p.stat.fta++;last=random(m)<clamp(.735+(p.ft-65)*.005,.4,.96);if(last){p.stat.ft++;ft++;pts++}else if(!shooting&&m.l==='U'&&m.fouls[b]<10&&j===0){fta=1;break}}
 if(fta)event=shot?'andOne':'free'
 if(m.left&&((fta&&!last)||(!fta&&shot&&!pts))){
 go=random(m)<clamp((fta?.13:.252)+.047*(A.crash-1)+.025*(sw||zone)-.028*fast+(O[4].orb-D[4].box)*.002,.05,.48)?a:b
 let group=go===a?O:D,index=pick(m,group,u=>Math.pow((go===a?u.orb:u.drb)+u.pos*9,2))
 group[index].stat[go===a?'orb':'drb']++;rebound=[go,index];dead=false
 }else if(pts&&m.left<120&&m.q>=m.r.periods)dead=true
 }
 p.stat.pts+=pts;m.score[a]+=pts
 for(let k=0;k<2;k++){let delta=k===a?pts:-pts;for(let j of m.five[k])m.players[k][j].stat.pm+=delta
 if(log){let key=m.five[k].slice().sort((u,v)=>u-v).join('-'),g=m.groups[k][key]??={sec:0,pm:0};g.sec+=elapsed;g.pm+=delta;if(go!==a||!m.left){let t=k===a?"att":"def";g[t]=(g[t]||0)+1}}}
 if(rebound?.[0]===b&&m.left&&random(m)<.16+.14*(A.crash-1))m.breakFor=b
 let e={rush,mismatch,screenId:pnr?screener.id:null,handlerId:pnr?maker.id:null,crash:A.crash,scheme:[A.attack,B.def],q:quarter,left:m.left,clock:Math.max(0,m.clock),elapsed,a,i,h,who:p.id,def:d.id,event,pts,x,z,shot,three,ft,fta,rebound,assist,score:[...m.score],five:m.five.map(f=>[...f])}
 if(log)m.events.push(e)
 m.ball=go;m.clock=go===a?Math.max(m.r.reset,rebound?0:m.clock):m.r.clock
 if(!m.left){
 dead=true
 if(m.q>=m.r.periods&&m.score[0]!==m.score[1]){m.done=true;return e}
 m.q++;m.ball=(m.start+Math.floor(m.q/2))%2;m.left=m.q>m.r.periods?300:m.r.duration;m.clock=m.r.clock
 if(m.q<=m.r.periods||m.l==='US')m.fouls=[0,0]
 if(m.q>m.r.periods)m.outs=m.outs.map(u=>m.l==='U'?u+1:m.l==='US'?2:1)
 for(let group of m.players)for(let player of group)player.energy=Math.min(100,player.energy+10)
 }
 dead=dead||d.stat.pf>=m.r.limit;m.dead=dead
 if(dead){m.sub=[{},{}];rotate(m)}
 return e
}
export function finish(m,log=true){while(!m.done)step(m,log);return m}
export const winner=m=>m.forfeit==null?+(m.score[1]>m.score[0]):1-m.forfeit


export function report(m,k){
 const zones=seq(3,()=>[0,0]),periods={},loss=[0,0,0],actions={}
 for(const e of m.events){
  if(e.a!==k)continue
  periods[e.q]=(periods[e.q]||0)+e.pts
  if(e.shot){
   const a=zones[e.three?2:Math.hypot(12.4-Math.abs(e.x),e.z)<2?0:1]
   a[1]++;if(e.pts-e.ft>0)a[0]++
  }
  const ix=['steal','violation','turnover'].indexOf(e.event)
  if(ix>=0)loss[ix]++
  if(e.scheme){
   const key=e.scheme.join('-'),item=actions[key]??={n:0,pts:0,to:0}
   item.n++;item.pts+=e.pts;item.to+=+(ix>=0)
  }
 }
 return {zones,periods,loss,actions}
}
