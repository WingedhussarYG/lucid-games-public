'use client';
import {useLanguage} from './language-provider';
import {useState} from 'react';
const labels:Record<string,string>={"ko": "신규 계약|재계약|재계약 담당 스카우트|운영 책임자|담당자|제안 발송|등번호 지정|적용|교환|사용 중인 번호는 두 선수끼리 교환됩니다.|구단 권한 또는 계약 규정을 확인하세요.|심사 대상|건너뛰기|연장 승인|년|재계약은 만료 예정자부터 검토합니다. 한도는 계약별로 적용됩니다.", "en": "New signings|Renewals|Contract scout|Director of operations|Assigned to|Offer sent|Squad numbers|Apply|Swap|An occupied number swaps the two players.|Check club authority and eligibility.|For review|Skip|Approve renewal|yr|Staff review expiring deals. Limits apply to each deal.", "ja": "新規契約|契約更新|契約担当スカウト|運営責任者|担当者|提示済み|背番号|適用|交換|使用中の番号は交換されます。|契約条件をご確認ください。|確認待ち|見送り|更新承認|年|満了予定の契約を審査します。上限は契約ごとです。", "zh": "新签约|续约|续约球探|运营总监|负责人|已报价|球衣号码|应用|交换|已用号码将互换。|请检查签约条件。|待审核|跳过|批准续约|年|优先处理即将到期的合同。限额按每份合同计算。", "es": "Fichajes|Renovaciones|Ojeador de contratos|Director de operaciones|Responsable|Propuesta enviada|Dorsales|Aplicar|Cambiar|Los dorsales ocupados se intercambian.|Revisa los requisitos.|Pendiente|Omitir|Aprobar renovación|años|Se revisan los contratos próximos a vencer. Límites por contrato.", "de": "Neuverträge|Verlängerungen|Vertragsscout|Sportdirektion|Zuständig|Angebot gesendet|Rückennummern|Übernehmen|Tauschen|Vergebene Nummern werden getauscht.|Voraussetzungen prüfen.|Zur Prüfung|Überspringen|Verlängern|Jahre|Auslaufende Verträge werden geprüft. Limits gelten je Vertrag.", "fr": "Recrutement|Prolongations|Recruteur|Direction sportive|Responsable|Offre envoyée|Numéros|Appliquer|Échanger|Les numéros attribués seront échangés.|Vérifiez les conditions.|À examiner|Ignorer|Prolonger|ans|Examen des contrats à échéance. Plafonds par contrat."};
export function useOfficeWords(){return (labels[useLanguage().slice(0,2)]||labels.en).split('|')}
export function Numbers({g,save,locked}:{g:any;save:(id:string,n:number)=>void;locked?:boolean}){
 const w=useOfficeWords(),team=g.club||g.teamId,min=1;
 const own=(g.players||g.drivers).filter((p:any)=>(p.teamId??p.team)===team);
 const [id,pick]=useState(''),[value,set]=useState(''),p=own.find((x:any)=>x.id===id)||own[0];
 if(!p||!team)return null;
 const n=Number(value),other=own.find((x:any)=>x.number===n&&x.id!==p.id);
 return <fieldset data-numbers disabled={!!locked} style={{gridColumn:'1/-1',minWidth:0,padding:12,marginBlock:10,border:'1px solid #8897a966',borderRadius:10}}>
 <legend>{w[6]}</legend><div style={{display:'flex',alignItems:'center',flexWrap:'wrap',gap:10}}>
 <select aria-label={w[6]} value={p.id} style={{maxWidth:'100%',minHeight:38}} onChange={e=>{pick(e.target.value);set('')}}>{own.map((x:any)=><option key={x.id} value={x.id}>#{x.number??'–'} · {x.handle||x.name} {x.pos||x.role}</option>)}</select>
 <input type="number" inputMode="numeric" min={min} max={99} aria-label={'# '+(p.handle||p.name)} placeholder={String(p.number??'–')} style={{width:78,minHeight:38}} value={value} onChange={e=>set(e.target.value)}/>
 <button type="button" data-assign disabled={!value||!Number.isInteger(n)||n<min||n>99||p.number===n} style={{minHeight:38,paddingInline:12,border:'1px solid currentColor',borderRadius:7}} onClick={()=>{save(p.id,n);set('')}}>{value&&other?w[8]+' · '+(other.handle||other.name):w[7]}</button><small>{w[9]}</small></div></fieldset>;
}
