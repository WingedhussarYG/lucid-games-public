// Localized entry paths and draws are shared by both editions.
const labels={
 pre:'사전 예선|Pre-qualifiers|事前予選|预选赛|Preclasificación|Vorqualifikation|Préqualifications',
 qualifying:'지역 예선|Regional qualifiers|地域予選|地区预选赛|Clasificación regional|Regionale Qualifikation|Qualifications régionales',
 second:'지역 2차 예선|Second qualifying round|地域二次予選|地区第二轮|Segunda ronda regional|Zweite Qualifikationsrunde|Deuxième tour régional',
 preKO:'사전 예선 결선|Pre-qualifier playoffs|事前予選決勝|预选淘汰赛|Eliminatorias previas|Entscheidungsspiele|Barrages préliminaires',
 lastChance:'최종 예선|Final qualifiers|最終予選|最终资格赛|Clasificación final|Letzte Qualifikation|Qualifications finales',
 lastChanceKO:'최종 예선 결선|Qualifying playoffs|最終予選決勝|最终资格淘汰赛|Eliminatorias finales|Finale Playoffs|Barrages finaux',
 finals:'본선 조별리그|Group stage|本大会グループ戦|小组赛|Fase de grupos|Gruppenphase|Phase de groupes',
 last16:'본선 16강|Second group stage|二次グループ戦|第二轮小组赛|Segunda fase|Zweite Gruppenphase|Deuxième phase',
 knockout:'결선|Knockout stage|決勝戦|淘汰赛|Eliminatorias|K.-o.-Runde|Élimination directe',
 finished:'최종 순위|Final standings|最終順位|最终排名|Clasificación final|Endstand|Classement final',
 friendly:'평가전|Friendly|親善試合|友谊赛|Amistoso|Testspiel|Match amical',
 host:'개최국|Host|開催国|东道主|Anfitrión|Gastgeber|Hôte',
 provisional:'게임 내 승인 가정|Approval assumed in this game|ゲーム内で承認を想定|游戏内假定获批|Aprobación simulada|Genehmigung simuliert|Approbation simulée',
 projected:'가상 일정|Simulated schedule|仮想日程|模拟赛程|Calendario simulado|Simulierter Spielplan|Calendrier simulé',
 recovered:'이전 저장의 누락 순위 추정|Missing placings estimated from legacy save|旧セーブの欠損順位を推定|估算旧存档缺失排名|Puestos anteriores estimados|Frühere Plätze geschätzt|Rangs manquants estimés',
 direct:'본선 직행|Direct berths|本大会出場|直通名额|Clasificación directa|Direkt qualifiziert|Accès direct',
 reserve:'지역별 배정|Regional berths|地域枠|地区名额|Cupos regionales|Regionale Startplätze|Places régionales',
 selected:'최종 명단|Final roster|最終名簿|最终名单|Lista final|Endkader|Liste finale',
 candidates:'예비 명단|Shortlist|予備名簿|预备名单|Preselección|Vorauswahl|Présélection',
 goal:'목표 순위|Target finish|目標順位|目标排名|Posición objetivo|Saisonziel|Objectif',
 0:'세계 선수권|World Crown|世界選手権|世界锦标赛|Mundial|Weltmeisterschaft|Championnat du monde',
 1:'세계 하계 대회|Global Summer|世界夏季大会|世界夏季运动会|Juegos de verano|Sommerspiele|Jeux d’été',
 2:'유럽 선수권|Europe|欧州選手権|欧洲杯|Europa|Europa|Europe',
 3:'아시아 선수권|Asia|アジア選手権|亚洲杯|Asia|Asien|Asie',
 4:'아메리카 선수권|Americas|米州選手権|美洲杯|Américas|Amerika|Amériques',
 5:'아프리카 선수권|Africa|アフリカ選手権|非洲杯|África|Afrika|Afrique',
 6:'아시아 종합대회|Eastern Games|アジア競技大会|亚运会|Juegos de Asia|Asienspiele|Jeux asiatiques'
}
export function seniorText(lang,key){
 return labels[key]?.split('|')[['ko','en','ja','zh','es','de','fr'].indexOf(lang)]||'—'
}
export function seniorLabel(c,lang){
 return c.friendly?seniorText(lang,'friendly'):seniorText(lang,c.c)+(c.stage?' · '+seniorText(lang,c.stage):'')
}
export function seniorBoard(s,{lang,T,esc,country,panel,line,table}){
 const text=k=>seniorText(lang,k),flag=id=>esc(country(id)),members=ids=>ids.map(id=>(id===s.nat?'◆ ':'')+flag(id)).join(' · ')
 const show=(key,ids)=>ids?.length?line(text(key)+' · '+ids.length,members(ids)):''
 const boards=s.cups.filter(c=>c.federation).map(c=>{
  const entry=c.entry.includes(s.nat)
  const path=(c.projected?'<p>'+text('projected')+'</p>':'')+(c.reconstructed?'<p>'+text('recovered')+'</p>':'')+
   (c.host?line(text('host'),flag(c.host)+(c.provisional?' · '+text('provisional'):'')):'')+
   (entry?line(text('goal'),'#'+esc(c.goal)+(c.ranking?' · '+(c.ranking.includes(s.nat)?'#'+(1+c.ranking.indexOf(s.nat)):'×'):'')):'')+
   show('direct',c.direct)+show('reserve',c.reserved)+show(0,c.fromWorld)+show('preKO',c.preWinners)+show('lastChanceKO',c.lastWinners)+show('finals',c.finals)
  const log=c.stages.map((a,i)=>{
   const gs=a.groups||(i===c.stages.length-1&&!a.name.endsWith('KO')&&a.name!=='knockout'?c.groups:null)
   return '<details'+(i===c.stages.length-1&&entry?' open':'')+'><summary>'+text(a.name)+' · '+a.entry.length+'</summary>'+
    (gs||[]).map((g,j)=>'<details'+(g.some(t=>t.id===s.nat)?' open':'')+'><summary>'+String.fromCharCode(65+j)+' · '+g.map(t=>esc(t.id)).join(' / ')+'</summary>'+
     table(['team','W','L','PF','PA'],g.map(t=>[(t.id===s.nat?'◆ ':'')+flag(t.id),t.w,t.l,t.pf,t.pa]))+'</details>').join('')+
    '<details><summary>'+T('history')+' · '+a.results.length+'</summary>'+
     a.results.map(([a,b,x,y])=>line((a===s.nat||b===s.nat?'◆ ':'')+flag(a)+' / '+flag(b),x+' – '+y)).join('')+'</details></details>'
  }).join('')
  const rank=c.ranking?'<details><summary>★ '+flag(c.ranking[0])+'</summary>'+c.ranking.map((id,i)=>line('#'+(i+1),flag(id))).join('')+'</details>':''
  return panel(esc(c.year)+' · '+seniorLabel(c,lang),path+log+rank)
 }).join('')
 const history=(s.seniorHistory||[]).map(h=>line(esc(h.year)+' · '+text(h.c)+' · ★ '+flag(h.winner),h.rank?'#'+h.rank:h.stage?text(h.stage):'—')).join('')
 return boards+(history?panel(T('national')+' · '+T('history'),history,'short'):'')
}
