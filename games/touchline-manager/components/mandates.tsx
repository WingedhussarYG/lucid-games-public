'use client';
import {pending43} from '../lib/transfer-offers';
import {useOfficeWords} from './office43';
import {useLanguage} from './language-provider';
import type {Rules,Rule,Mandate} from '../lib/mandate';
const copy:Record<string,string>={
 ko:'계약 위임|신규 계약·재계약|이적·임대·트레이드|기존 방식|직접 처리|승인 필요|한도 내 자동|최대 기간(년)|인상 상한(%)|계약 총액 한도|구단 직원|체결|자격·기한 확인|한도 초과|가용액 부족|등록 규정 확인|기한',
 en:'Contract authority|Signings and renewals|Transfers, loans and trades|Default|Manual|Approval required|Within limits|Years|Maximum rise (%)|Total commitment limit|Club staff|Signed|Check availability and dates|Limit exceeded|Insufficient funds|Review eligibility|Due',
 ja:'契約の委任|新規・更新|移籍・レンタル・トレード|従来通り|手動|要承認|上限内で自動|最長年数|昇給上限 (%)|契約総額の上限|クラブ職員|契約済み|資格・期限を確認|上限超過|資金不足|登録条件を確認|期限',
 zh:'合同授权|签约与续约|转会、租借及交易|默认|手动|需批准|限额内自动|最长年限|涨薪上限 (%)|合同总额上限|俱乐部职员|已签约|检查资格与期限|超出限额|资金不足|检查注册规则|期限',
 es:'Delegación de contratos|Fichajes y renovaciones|Traspasos, cesiones e intercambios|Por defecto|Manual|Requiere aprobación|Dentro de límites|Años|Aumento máximo (%)|Límite total|Personal del club|Firmado|Revisar disponibilidad y fechas|Límite superado|Fondos insuficientes|Revisar requisitos|Plazo',
 fr:'Délégation des contrats|Signatures et renouvellements|Transferts, prêts et échanges|Par défaut|Manuel|Approbation requise|Dans les limites|Années|Hausse maximale (%)|Plafond total|Personnel du club|Signé|Vérifier disponibilité et dates|Plafond dépassé|Fonds insuffisants|Vérifier les règles|Échéance',
 de:'Vertragsvollmacht|Verträge und Verlängerungen|Transfers, Leihen und Tausch|Standard|Manuell|Freigabe nötig|Innerhalb der Grenzen|Jahre|Maximale Erhöhung (%)|Gesamtkostenlimit|Vereinspersonal|Unterzeichnet|Verfügbarkeit und Frist prüfen|Limit überschritten|Geld fehlt|Zulassung prüfen|Frist'
};
import {useState} from 'react';
import {proposals,type Response42} from '../lib/staff-desk';
const texts:Record<string,string>={
 ko:'업무 위임|회견 답변|일반 기사 읽음 처리|회견당 답변 수|하루 기사 수|승인|거절|처리 완료|거절됨|경기 전·대표팀·직접 시작한 회견은 제외합니다. 선수 지지와 책임을 강조해 답합니다.|리그 개막과 경기 종합 기사만 읽음으로 표시합니다. 재정·계약 알림은 유지합니다.|한도 초과 시 직접 처리하거나 한도를 조정하세요.|전체|수량',
 en:'Staff duties|Press replies|Mark routine news as read|Answers per briefing|Articles per day|Approve|Decline|Completed|Declined|Support players and take responsibility. Excludes pre-match, national and started sessions.|Only league openings and roundups. Finance and contract alerts stay unread.|Above limit. Handle manually or adjust the limit.|All|Count',
 ja:'業務の委任|記者会見|通常記事を既読にする|会見ごとの回答数|1日の記事数|承認|却下|処理済み|却下済み|選手を支持し責任を引き受けます。試合前・代表・回答中の会見は対象外です。|開幕と試合まとめのみ。財務・契約の通知は残します。|上限を超えました。手動で対応するか上限を変更してください。|すべて|件数',
 zh:'工作委派|发布会答问|将常规新闻标为已读|每场回答数|每日文章数|批准|拒绝|已完成|已拒绝|支持球员并承担责任。排除赛前、国家队和已开始的采访。|仅限联赛开幕和赛况综述。保留财务和合同通知。|超过上限，请手动处理或调整上限。|全部|数量',
 de:'Aufgaben|Pressegespräche|Nachrichten als gelesen markieren|Antworten pro Termin|Artikel pro Tag|Freigeben|Ablehnen|Erledigt|Abgelehnt|Spieler schützen und Verantwortung übernehmen. Keine Vorberichte, Länderspiele oder laufenden Gespräche.|Nur Ligastart und Spielberichte. Finanz- und Vertragsmeldungen bleiben ungelesen.|Grenze überschritten. Manuell bearbeiten oder Grenze ändern.|Alle|Anzahl',
 es:'Tareas|Ruedas de prensa|Marcar noticias como leídas|Respuestas por sesión|Artículos por día|Aprobar|Rechazar|Hecho|Rechazado|Apoyar al equipo y asumir responsabilidad. Se excluyen previas, selecciones y sesiones iniciadas.|Solo inicios de liga y resúmenes. Se conservan alertas financieras y contractuales.|Límite superado. Gestiona la tarea o ajusta el límite.|Todo|Cantidad',
 fr:'Délégation|Conférences de presse|Marquer les articles comme lus|Réponses par séance|Articles par jour|Approuver|Refuser|Traité|Refusé|Soutenir les joueurs et assumer la responsabilité. Hors avant-match, équipes nationales et séances en cours.|Ouvertures de ligue et résumés uniquement. Les alertes de finances et de contrats restent intactes.|Limite dépassée. Traitez la tâche ou ajustez la limite.|Tout|Nombre'
};
export function Mandates({d,host,resolve,save,disabled}:{d:Mandate;host:unknown;resolve:(r:Response42)=>void;save:(r:Rules)=>void;disabled?:boolean}){
 const lang=useLanguage().slice(0,2),t=(copy[lang]||copy.en).split('|'),u=(texts[lang]||texts.en).split('|');
 const open=proposals(host);
 const [filter,setFilter]=useState('');
 const w=useOfficeWords();
 const names={renew:w[1],sign:d.rules?.renew?w[0]:t[1],move:t[2],press:u[1],digest:u[2]};
 const scopes=['renew','sign','move','press','digest'] as const;
 const reason:Record<string,number>={manual:4,approve:5,auto:11,status:12,limit:13,funds:14,rules:15};
 return <fieldset data-staff disabled={disabled} style={{minWidth:0,maxWidth:'100%',gridColumn:'1/-1',overflowWrap:'anywhere',padding:'8px 0'}}>
 <legend>{u[0]}</legend>{scopes.map(task=>{
  const rule=d.rules?.[task],staff=task==='press'||task==='digest',cap=task==='press'?5:200;
  const update=(v:Partial<Rule>)=>save({...d.rules,[task]:{years:task==='renew'?3:0,raise:task==='renew'?15:0,...(task==='renew'?{agent:'scout' as const}:{}),total:staff?(task==='press'?3:8):0,...rule,...v}});
  const item=open.find(p=>p.task===task);
  const fields:('years'|'raise'|'total')[]=staff?['total']:['years','raise','total'];
  return <div key={task} style={{display:'flex',flexWrap:'wrap',alignItems:'center',gap:8,marginBlock:10}}>
   <label style={{maxWidth:'100%'}}>{names[task]} <select data-scope={task} style={{maxWidth:'100%'}} value={rule?.mode||''} onChange={e=>{if(!e.target.value){const next={...d.rules};delete next[task];save(next);}else update({mode:e.target.value as Rule['mode']});}}>
    {['','manual','approve','auto'].map((m,j)=><option key={m} value={m}>{t[j+3]}</option>)}</select></label>
   {task==='renew'&&rule&&rule.mode!=='manual'&&<>
    <label>{w[4]} <select data-agent value={rule.agent||'scout'} onChange={e=>update({agent:e.target.value as Rule['agent']})}><option value="scout">{w[2]}</option><option value="director">{w[3]}</option></select></label>
    <small style={{flexBasis:'100%'}}>{w[15]}</small>
    {pending43(host).map(x=><div style={{width:'100%'}} key={x.id}>{x.person} · {x.until} · {x.years} {w[14]} · {x.total.toLocaleString()} {[true,false].map((allow,i)=><button type="button" key={i} style={{margin:4,padding:8,border:'1px solid currentColor'}} onClick={()=>resolve({id:x.id,allow})}>{w[13-i]}</button>)}</div>)}
   </>}
   {rule?.mode==='auto'&&fields.map((k,j)=><label key={k} style={{maxWidth:'100%'}}>{staff?u[task==='press'?3:4]:t[7+j]} <input type="number" style={{width:j===2?'10em':'5em',maxWidth:'100%'}} min={0} max={staff?cap:1e15} step={1} defaultValue={rule[k]} onBlur={e=>{const v=e.currentTarget.valueAsNumber;if(Number.isSafeInteger(v)&&v>=0&&v<=(staff?cap:1e15)&&v!==rule[k])update({[k]:v});else e.currentTarget.value=String(rule[k]);}}/></label>)}
   {staff&&<small style={{width:'100%'}}>{u[task==='press'?9:10]}</small>}
   {item&&<div style={{width:'100%'}}>{item.label} · {u[13]} {item.count} · {t[16]} {item.date}
    {item.blocked&&<p>{u[11]}</p>}
    {item.mode==='approve'&&<div>{[true,false].map((allow,i)=><button type="button" data-response={String(allow)} style={{minHeight:40,paddingInline:12,margin:4}} key={i} onClick={e=>{e.currentTarget.closest('fieldset')?.querySelector<HTMLSelectElement>('select[data-scope="'+task+'"]')?.focus();resolve({id:item.id,allow})}}>{u[5+i]}</button>)}</div>}
   </div>}
  </div>;
 })}
 <label>{t[10]} <select style={{maxWidth:'100%'}} data-history value={filter} onChange={e=>setFilter(e.target.value)}><option value="">{u[12]}</option>{scopes.map(s=><option key={s} value={s}>{names[s]}</option>)}</select></label>
 <div aria-live="polite">{d.decisions?.filter(a=>!filter||a.task===filter).slice(0,6).map((a,i)=><p key={i}>{a.date} · {names[a.task]} · {a.person} · {a.cost.toLocaleString()} · {a.reason==='sent'?w[5]:a.reason==='rules'?w[10]:a.reason==='handled'?u[7]:a.reason==='declined'?u[8]:t[reason[a.reason]??15]} · {t[16]} {a.until}</p>)}</div></fieldset>;
}
