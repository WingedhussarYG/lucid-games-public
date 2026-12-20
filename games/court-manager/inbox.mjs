// Reports are projections of saved events. Opening and regrouping them never
// consumes RNG, creates a second payment or replaces the underlying task.
const risk=new Set(['injury','vacancy','overCap','limit','quota','conflict','meeting','staffDue','doubts','lapsed'])
const news=new Set(['victory','defeat','season','off','qualify','playoffs','cheers','tradeDone','champion','signed','confRound','youthCup'])
const reviewNeeded=new Set(['authorize','renewOffers','counter','aiOffer','meeting','matchOffer','fileNIL','appearance','portal'])
const departments={medical:'physio',trade:'ops',office:'ops',finance:'ops',market:'desk',roster:'coach',tactics:'coach',review:'videoStaff',league:'ops',national:'coach'}
export function calendarDay(s,d,year=s.year){
 return Date.UTC(year,9,1+d*(s.l==='US'?2:s.l==='U'?4:3))
}
const weekStart=day=>day-((new Date(day).getUTCDay()+6)%7)*86400000
export function mailInfo(s,m){
 const key=m.key, same=m.year===s.year
 const open=same&&!m.closed&&!!m.due
 let state=m.outcome||(m.closed||!same?'mailDone':m.defer?'mailHold':open?'mailOpen':'mailInfo')
 const request=s.requests?.find(x=>x.id===m.uid)
 const offer=key==='aiOffer'&&s.offers?.find(x=>x.uid===m.uid)
 const p=m.id&&(s.roster.find(x=>x.id===m.id)||s.reserve.find(x=>x.id===m.id))
 if(request)state=({approvedCost:'mailDone',refused:'refused',lapsed:'mailExpired'})[request.status]||state
 else if(offer&&offer.result!=='pendingBid')state=offer.result==='tradeDone'?'mailDone':offer.result==='refused'?'refused':'mailExpired'
 else if(!m.outcome&&m.tab==='market'&&m.id&&!s.pool.some(x=>x.id===m.id&&!x.draftOwner)&&key!=='signed')state=p?'mailDone':'mailUnavailable'
 else if(open&&(m.due<s.day||key==='meeting'&&!p?.talkDue||key==='counter'&&m.tab==='market'&&!s.pending.some(x=>x.id===m.id&&x.due>s.day)))state='mailExpired'
 else if(open&&!m.defer){
  if(key==='renew'&&s.delegate&&p&&!p.held)state='mailAssigned'
  if(key==='counter'||key==='renewOffers'||key==='injury'&&p?.treatment)state='mailWorking'
 }
 const pending=open&&['mailOpen','mailAssigned','mailHold','mailWorking'].includes(state)
 const type=reviewNeeded.has(key)&&m.due?'mailDecision':risk.has(key)||m.warning?'mailWarning':news.has(key)?'mailNews':m.due?'mailDecision':'mailInfo'
 const priority=pending&&m.due<=s.day+1?'mailCritical':pending||type==='mailWarning'?'mailImportant':'mailNormal'
 const handler=m.agent!=null?'staff-'+m.agent:departments[m.tab]||'desk'
 return {type,state,priority,pending,handler,competition:m.competition||'mailGeneral'}
}
export function pauseReason(s){
 if(s.live||!s.queue.length)return
 for(const m of s.mail){
  if(!m.due||m.closed||!mailInfo(s,m).pending)continue
  if((m.key==='limit'||m.key==='overCap')&&s.stopOnLimit===false)continue
  if(m.due<=s.day+1)return m
  if(m.defer)continue
  if((m.key==='limit'||m.key==='overCap')&&s.stopOnLimit!==false)return m
  if(m.key==='authorize'||m.key==='renewOffers'||m.key==='vacancy'||m.key==='injury'&&!m.read)return m
 }
}
export function groups(s,letters,cadence){
 const weekly=cadence==='weekReport',groups=new Map()
 for(const letter of letters){
  const day=calendarDay(s,letter.day,letter.year)
  const start=weekly?weekStart(day):day, id=letter.year+'-'+start
  if(!groups.has(id))groups.set(id,{year:letter.year,start,end:start+(weekly?6:0)*86400000,letters:[],unread:0,wins:0,losses:0,scouted:0,injuries:0,best:null})
  const g=groups.get(id)
  g.letters.push(letter)
  if(!letter.read)g.unread++
  if(letter.key==='victory')g.wins++
  if(letter.key==='defeat')g.losses++
  if(letter.key==='report')g.scouted++
  if(letter.key==='injury')g.injuries++
  if(letter.leader&&(!g.best||g.best.pts<letter.leader.pts))g.best=letter.leader
 }
 return [...groups.values()].sort((a,b)=>b.start-a.start)
}
export function matching(s,{page='all',type='all',query='',tags={}},display){
 return s.mail.filter(m=>{
  if((page==='archive')!==!!m.archive||page==='pin'&&!m.pin||page==='unread'&&m.read||type!=='all'&&type!==m.key)return false
  const info=mailInfo(s,m)
  if(page==='urgent'&&!info.pending)return false
  if(Object.entries(tags).some(([k,v])=>v&&v!=='all'&&String(k==='player'?m.id:info[k])!==v))return false
  return !query.trim()||display(m,info).toLowerCase().includes(query.trim().toLowerCase())
 }).sort((a,b)=>Number(!!b.pin)-Number(!!a.pin)||b.uid-a.uid)
}
export function proposal(s,m){
 if(!m||m.applied||m.year!==s.year||m.key!=='return'||s.live||s.role==='national')return
 const available=p=>!p.hurt&&!p.red&&!p.loan&&!p.reserve
 const p=s.roster.find(p=>p.id===m.id&&available(p))
 if(!p||!p.ramp||p.priorInjury?.endYear!==m.year||p.priorInjury?.end!==m.day)return
 const cap=p.ramp?[0,24,18,12][p.ramp]:s.l==='US'?48:40
 const goal=Math.min(m.preInjury??(p.start?28:12),cap)
 if(!Number.isFinite(goal)||goal<0||p.minutes===goal)return
 const need=goal-p.minutes
 const peers=s.roster.filter(x=>x!==p&&available(x))
 .sort((a,b)=>Number(b.pos===p.pos)-Number(a.pos===p.pos)||b.rating-a.rating)
 const other=peers.find(x=>need>0?x.minutes>=need:x.minutes-need<=(x.ramp?[0,24,18,12][x.ramp]:s.l==='US'?48:40))
 return other?{p,other,goal,spare:other.minutes-need}:undefined
}
export function applyProposal(s,m,canCoach){
 const q=proposal(s,m)
 if(!canCoach||!q||!s.mail.includes(m))return false
 q.p.minutes=q.goal
 q.other.minutes=q.spare
 m.applied=m.read=true
 m.outcome='mailDone'
 return true
}
export const cadences=['dayReport','weekReport','mailList']
export function inboxTools(s,tags,{sel,T,pn,W}){
 const opts=(key,values,label)=>sel('inbox-'+key,[['all',T(label)+' · '+T('all')],...values],tags[key]||'all')
 const people=new Map([...s.roster,...s.reserve,...s.pool,...s.notebook].map(p=>[p.id,p]))
 const list=s.mail.map(m=>mailInfo(s,m))
 const vals=(key,fn=T)=>[...new Set(list.map(x=>x[key]))].map(v=>[v,fn(v)])
 const targets=[...new Set(s.mail.filter(m=>m.id).map(m=>m.id))].map(id=>[id,people.has(id)?pn(people.get(id)):'#'+id])
 return '<details class="dispatchFilters" '+(Object.values(tags).some(v=>v!=='all')?'open':'')+'><summary>'+T('mailFilters')+'</summary><div class="tools">'+
 opts('type',vals('type'),'mailClass')+opts('priority',vals('priority'),'mailPriority')+
 opts('state',vals('state'),'mailStatus')+opts('player',targets,'name')+opts('competition',vals('competition'),'mailCompetition')+
 opts('handler',vals('handler',v=>handlerName(v,{T,pn,W})),'reviewer')+'</div></details>'
}
function handlerName(handler,{W,T,pn}){
 if(!handler.startsWith('staff-'))return T(handler)
 const id=handler.slice(6),person=W.staffPool.find(a=>String(a.id)===id)
 return person?pn(person):T('desk')
}
export function visibleMail(s,filters,ui){
 const {T,mapped}=ui
 return matching(s,filters,(m,i)=>[T(m.key),mapped(m.body),mapped(m.matchup||''),handlerName(i.handler,ui),T(i.competition),T(i.state)].join(' '))
}
export function renderInbox(s,filters,ui,limit,full){
 const {T,btn,pn,mapped,empty,W,dateText,money,locale}=ui
 const letters=full?visibleMail(s,filters,ui):s.mail.filter(m=>!m.archive)
 const cadence=s.reportCadence||'dayReport'
 const stamp=time=>new Date(time).toLocaleDateString(locale(),{year:'numeric',month:'short',day:'numeric',timeZone:'UTC'})
 const card=m=>{
  const i=mailInfo(s,m)
  const when=stamp(calendarDay(s,m.day,m.year)),due=i.pending?' · ◆ '+dateText(m.due,m.year)+' (D−'+Math.max(0,m.due-s.day)+')':''
  const player=m.id&&s.pool.find(p=>p.id===m.id&&!p.draftOwner)
  const score=m.matchup?mapped(m.matchup)+' · ':''
  const title=T(m.key)+(m.months?' '+m.months+' '+T(m.months===1?'monthLeft':'months'):'')
  const header=full?'#'+m.uid+' · '+T(i.type)+' · '+T(i.priority)+' · '+handlerName(i.handler,ui)+' · '+T(i.state)+(i.competition==='mailGeneral'?'':' · '+T(i.competition)):''
  const main=btn('mail:'+m.uid,'<small>'+when+due+'</small><b>'+title+'</b><span>'+score+mapped(m.body)+(m.warning?' · '+T(m.warning):'')+'</span>'+(full?'<small>'+header+'</small>':''),'message '+(m.read?'seen':''))
  if(!full)return main
  const quick=(key,txt)=>btn('maildo:'+m.uid+':'+key,txt||T(key),'',!!s.live)
  let acts=''
  if(i.pending){
   acts+=btn('holdMail:'+m.uid,T(m.defer?'mailReopen':'mailHold'),'')
   if(m.key==='authorize'&&W.permitted(s,'budget'))acts+=quick('pay',T('approve'))+quick('deny',T('rejectSupport'))
   if(m.key==='renewOffers'&&W.permitted(s,'market'))acts+=quick('approve')+quick('passOffer')
   if(m.key==='counter'&&player&&W.permitted(s,'market'))acts+=quick('withdrawBid')
   if(m.key==='meeting')acts+=quick('talk',T('meeting'))
  }
  if(m.key==='injury'||m.key==='vacancy'){
   const position=m.position??s.roster.find(p=>p.id===m.id)?.pos
   if(position!=null&&s.role!=='national')acts+=btn('coverage:'+position,T('compare'))
  }
  if(m.tab==='market'&&player&&!m.closed&&i.state!=='mailUnavailable'){
   acts+=quick('star',(s.targets.includes(player.id)?'★ ':'☆ ')+T('targets'))
   if(!s.scouts.some(x=>x.id===player.id)&&s.phase!=='off'&&W.reportLevel(s,player)<3){
    const {days,fee}=W.scoutTerms(s,player)
    acts+=quick('scout',T('filmStudy')+' · '+days+'D · $'+fee.toLocaleString(locale(),{minimumFractionDigits:3})+'M')
   }
   if(W.permitted(s,'market')&&player.age>=18&&player.source!=='campus')acts+=btn('mail:'+m.uid,T(W.college(s)?'contact':'contract'))
  }
  const q=proposal(s,m)
  if(q&&W.permitted(s,'bench'))acts+=quick('rotation',T('mailRotate')+' · '+pn(q.p)+' '+q.goal+' / '+pn(q.other)+' '+q.spare+' MIN')
  if(m.key==='return')acts+=btn('tab:tactics',T('tactics'))
  if(i.competition!=='mailGeneral')acts+=btn('tab:calendar',T('calendar'))
  const tools=btn('pin:'+m.uid,m.pin?'★':'☆',m.pin?'on':'')+btn('archive:'+m.uid,m.archive?'↩':T('archive'),'',i.pending&&!m.archive)
  return '<div class="dispatch '+(m.pin?'starred':'')+'"><div>'+main+(acts?'<div class="mailChoices">'+acts+'</div>':'')+'</div><div class="tools">'+tools+'</div></div>'
 }
 if(!letters.length)return empty()
 if(!full||cadence==='mailList')return letters.slice(0,limit).map(card).join('')
 const urgent=letters.filter(m=>mailInfo(s,m).pending||m.pin)
 const rest=letters.filter(m=>!urgent.includes(m))
 const bundles=groups(s,rest,cadence).map((g,j)=>{
  const period=stamp(g.start)+(g.end===g.start?'':' – '+stamp(g.end))
  const parts=[T('unread')+' '+g.unread+' / '+g.letters.length]
  if(g.wins+g.losses)parts.push(T('wins')+' '+g.wins+' · '+T('defeat')+' '+g.losses)
  if(g.scouted)parts.push(T('report')+' '+g.scouted)
  if(g.injuries)parts.push(T('injury')+' '+g.injuries)
  if(g.best)parts.push(pn(g.best)+' '+g.best.pts+' PTS / '+g.best.reb+' REB / '+g.best.ast+' AST')
  return '<details class="mailDigest" '+(j===0||filters.query?'open':'')+'><summary>'+period+' · '+parts.join('　')+'</summary>'+
   (g.unread?btn('readGroup:'+g.start+':'+g.year,T('readGroup')):'')+g.letters.map(card).join('')+'</details>'
 }).join('')
 return (urgent.length?'<h4>'+T('urgent')+' · '+T('pin')+'</h4>'+urgent.map(card).join(''):'')+bundles
}
