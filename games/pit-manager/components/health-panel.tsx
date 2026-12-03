'use client';
import copy from '@/lib/data/health-copy.json';
import type {healthSummary} from '@/lib/health-adapter';
import {healthDate} from '@/lib/health';
import {useLanguage,localiseText} from './language-provider';
export function HealthPanel({report}:{report:ReturnType<typeof healthSummary>}){
 const locale=useLanguage(),w:Record<string,string>=(copy as Record<string,Record<string,string>>)[locale]||copy['en-GB'];
 return <section className="wm-health"><div className="wm-health-metrics">{[[w.facility,report.care.facility+'/5'],[w.head,report.care.head+'/100'],[w.rehab,Math.round(report.care.rehab)+'/100'],[w.risk,report.factors.incidence.toFixed(2)+'×'],[w.duration,report.factors.duration.toFixed(2)+'×']].map(([label,value])=><div key={label}><small>{label}</small><strong>{value}</strong></div>)}</div><p className="wm-retention">{w.guidance}</p><div className="wm-health-table"><table><thead><tr>{['athlete','diagnosis','restriction','return','progress'].map(k=><th key={k}>{w[k]}</th>)}</tr></thead><tbody>{report.patients.map(p=><tr key={p.id}><td>{localiseText(p.name)}</td><td>{w[p.diagnosis]||p.diagnosis}<small>{w['area_'+p.area]} · {w[p.severity]}</small></td><td>{w[p.restriction]}</td><td>{healthDate(Math.max(p.minimum,p.until-2))} – {healthDate(p.until+2)}</td><td>{Math.round(p.progress*100)}%</td></tr>)}</tbody></table></div>{!report.patients.length&&<p className="wm-empty">{w.empty}</p>}</section>;
}
