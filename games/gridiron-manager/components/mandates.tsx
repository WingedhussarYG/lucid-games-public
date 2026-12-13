'use client';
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
export function Mandates({d,save,disabled}:{d:Mandate;save:(r:Rules)=>void;disabled?:boolean}){
 const lang=useLanguage().slice(0,2),t=(copy[lang]||copy.en).split('|');
 const reason:Record<string,number>={manual:4,approve:5,auto:11,status:12,limit:13,funds:14,rules:15};
 return <fieldset disabled={disabled} style={{minWidth:0,gridColumn:'1/-1',overflowWrap:'anywhere',padding:'8px 0'}}>
 <legend>{t[0]}</legend>{(['sign','move'] as const).map((task,i)=>{
  const rule=d.rules?.[task],update=(v:Partial<Rule>)=>save({...d.rules,[task]:{years:0,raise:0,total:0,...rule,...v}});
  return <div key={task} style={{display:'flex',flexWrap:'wrap',alignItems:'center',gap:8,marginBlock:8}}>
  <label>{t[1+i]} <select style={{maxWidth:'100%'}} value={rule?.mode||''} onChange={e=>{if(!e.target.value){const next={...d.rules};delete next[task];save(next);}else update({mode:e.target.value as Rule['mode']});}}>
   {['','manual','approve','auto'].map((m,j)=><option key={m} value={m}>{t[j+3]}</option>)}</select></label>
  {rule?.mode==='auto'&&(['years','raise','total'] as const).map((k,j)=><label key={k}>{t[7+j]} <input type="number" style={{width:j===2?'10em':'5em',maxWidth:'100%'}} min={0} max={1e15} step={1} key={rule[k]} defaultValue={rule[k]} onBlur={e=>{const v=e.currentTarget.valueAsNumber;if(Number.isSafeInteger(v)&&v>=0&&v<=1e15&&v!==rule[k])update({[k]:v});else e.currentTarget.value=String(rule[k]);}}/></label>)}
  </div>;
 })}{d.decisions?.slice(0,6).map((a,i)=><p key={i}>{a.date} · {t[10]} · {a.person} · {a.cost.toLocaleString()} · {t[reason[a.reason]??15]} · {t[16]} {a.until}</p>)}</fieldset>;
}
