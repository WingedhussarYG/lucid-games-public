import {answerPress,refreshPress,pressSchema,type PressAction} from './press-room';
import type {Bulletin} from './season-bulletin';
import {enrichMedia} from './media-editorial';
import {z} from 'zod';

export type MediaCategory='club'|'league'|'international'|'world'|'finance'|'operations';
export type MediaTemplate='season'|'opening'|'result'|'roundup'|'progress'|'champion'|'finance'|'operation'|'race'|'ownerReview'|'managerReview';
export type MediaLine={left:string;right:string;score:string;note:string};
export type NewsArticle={id:string;season:number;date:string;category:MediaCategory;template:MediaTemplate;fields:string[];lines:MediaLine[];read:boolean;eventKey?:string;competitionId?:string;paragraphs?:{key:string;fields:string[]}[]};
export type FanPost={id:string;article:string;season:number;date:string;author:string;reaction:'win'|'loss'|'draw'|'champion'|'opening'|'finance'|'world';fields:string[];likes:number;variant?:string};
const dispatchSchema=z.object({club:z.string().max(220),date:z.string().max(30),tag:z.string().max(30),items:z.array(z.object({kind:z.string().max(24),id:z.string().max(30),date:z.string().max(30),read:z.boolean(),lines:z.array(z.string().max(320)).min(1).max(5)})).max(48)});
export type WorldMedia={dispatch?:z.infer<typeof dispatchSchema>;press?:z.infer<typeof pressSchema>;version:1;season:number;articles:NewsArticle[];posts:FanPost[];scraps:NewsArticle[]};
export type MediaAction=PressAction|{type:'read'|'readAll'|'scrap';id?:string};
export type MediaMatch={id:string;date:string;competition:string;home:string;away:string;homeName:string;awayName:string;score:[number,number];winner?:string;mvp?:string;round?:string};
export type MediaCompetition={id:string;name:string;season:number;start:string;end:string;national:boolean;complete:boolean;champion?:string;championId?:string;runnerUpId?:string;runnerUpName?:string;margin?:number;international?:boolean;mvp?:string;leader?:string;played:number;scheduled:number};
export type MediaSnapshot={nextRace?:{id:string;date:string;name:string};milestones?:Bulletin[];seasonStart:string;year:number;date:string;club:string;clubName:string;national:string[];balance:number;currency:string;matches:MediaMatch[];competitions:MediaCompetition[];finance?:{period:string;operating:number;business:number};sport?:string;fixtures?:{id:string;date:string;home:string;away:string;homeName:string;awayName:string;competition:string}[];operations:{id:string;date:string;title:string;body:string;kind?:string}[];races?:{id:string;date:string;name:string;winner:string;team:string;winnerTeamId?:string;podium:string[];ownPosition?:number}[]};
type MediaHost={managerFeatures?:{media?:WorldMedia;[key:string]:unknown}};
const small=z.string().max(500),id=z.string().max(220),date=z.string().max(30),year=z.number().int().min(1900).max(3000);
const article=z.object({eventKey:z.string().max(60).optional(),competitionId:id.optional(),id,season:year,date,category:z.enum(['club','league','international','world','finance','operations']),template:z.enum(['season','opening','result','roundup','progress','champion','finance','operation','race','ownerReview','managerReview']),fields:z.array(z.string().max(4000)).max(12),lines:z.array(z.object({left:small,right:small,score:small,note:small})).max(64),read:z.boolean(),paragraphs:z.array(z.object({key:z.string().max(80),fields:z.array(small).max(12)})).max(8).optional()});
// Scores, season records and the user's scrapbook are stored independently.
export function compactWorldMedia(media:WorldMedia, today?:string){
 const latest=today??media.articles.reduce((day,a)=>a.date>day?a.date:day,'');
 const timestamp=Date.parse(latest);
 const cutoff=Number.isFinite(timestamp)?new Date(timestamp-90*86400000).toISOString().slice(0,10):'';
 const newest=<T extends {date:string;id:string}>(a:T,b:T)=>b.date.localeCompare(a.date)||a.id.localeCompare(b.id);
 media.articles=media.articles.filter(a=>a.date>=cutoff).sort(newest).slice(0,1200);
 const kept=new Set(media.articles.map(a=>a.id));
 media.posts=media.posts.filter(p=>kept.has(p.article)).sort(newest).slice(0,2400);
 return media;
}
export const worldMediaSchema=z.object({dispatch:dispatchSchema.optional(),press:pressSchema.optional(),version:z.literal(1),season:year,articles:z.array(article),posts:z.array(z.object({id,article:id,season:year,date,author:small,variant:z.string().max(80).optional(),reaction:z.enum(['win','loss','draw','champion','opening','finance','world']),fields:z.array(small).max(8),likes:z.number().int().min(0).max(9999)})),scraps:z.array(article).max(2000)}).transform(media=>compactWorldMedia(media));
const digest=(value:string)=>{let h=2166136261;for(const c of value)h=Math.imul(h^c.charCodeAt(0),16777619);return (h>>>0).toString(36);};
export const mediaKey=digest;

/** All facts come from this career. No network, extra simulation, or gameplay RNG. */
export function refreshWorldMedia(host:MediaHost,s:MediaSnapshot):WorldMedia{
 const f=host.managerFeatures??={version:1,captains:{},leadership:{},national:{},form:{},affiliations:[]};
 let m=f.media;
 if(!m)m=f.media={version:1,season:s.year,articles:[],posts:[],scraps:[]};
 if(m.season!==s.year){m.season=s.year;m.articles=[];m.posts=[];}
 refreshPress(m,s);
 const byId=new Map(m.articles.map(a=>[a.id,a])),posts=new Map(m.posts.map(p=>[p.id,p])),competitions=new Map(s.competitions.map(c=>[c.id,c]));
 const add=(key:string,date:string,category:MediaCategory,template:MediaTemplate,fields:string[],lines:MediaLine[]=[])=>{
  const articleId=s.year+':'+key,old=byId.get(articleId);
  const a:NewsArticle={id:articleId,season:s.year,date,category,template,fields,lines,read:old?.read??false};byId.set(articleId,a);return a;
 };
 const react=(a:NewsArticle,reaction:FanPost['reaction'],fields:string[],count=2)=>{for(let i=0;i<count;i++){const key=a.id+':'+i;if(posts.has(key))continue;const n=parseInt(digest(key),36);posts.set(key,{id:key,article:a.id,season:s.year,date:a.date,author:'@supporter_'+String(n%10000).padStart(4,'0'),reaction,fields,likes:12+n%480});}};
 const start=add('season',s.seasonStart,'club','season',[s.clubName,String(s.year)]);react(start,'opening',[s.clubName]);
 const own=new Set([s.club,...s.national].filter(Boolean)),days=new Map<string,MediaMatch[]>();
 for(const result of s.matches){
  if(result.date<s.seasonStart||result.date>s.date)continue;
  const comp=competitions.get(result.competition),isOwn=own.has(result.home)||own.has(result.away);
  if(isOwn){
   const a=add('match:'+result.id,result.date,comp?.national?'international':'club','result',[result.homeName,result.awayName,result.score.join(' : '),comp?.name||result.competition,result.round||'',result.mvp||'']);
   const team=own.has(result.home)?result.home:result.away,name=team===result.home?result.homeName:result.awayName;
   react(a,!result.winner?'draw':result.winner===team?'win':'loss',[name,result.score.join(' : ')]);
  }
  const list=days.get(result.date)||[];list.push(result);days.set(result.date,list);
 }
 for(const [day,results]of days){
  // One compact world bulletin per date, with results from different competitions.
  const groups=new Map<string,MediaMatch[]>();for(const r of results){const list=groups.get(r.competition)||[];list.push(r);groups.set(r.competition,list);}
  const lines=[...groups.entries()].sort((a,b)=>Number(!!competitions.get(b[0])?.national)-Number(!!competitions.get(a[0])?.national)||a[0].localeCompare(b[0])).slice(0,12).map(([id,fs])=>{const r=fs.at(-1)!;return {left:r.homeName,right:r.awayName,score:r.score.join(' : '),note:competitions.get(id)?.name||id};});
  const a=add('world:'+day,day,'world','roundup',[String(results.length),String(groups.size)],lines);react(a,'world',[String(results.length)],1);
 }
 const titleIds=new Set<string>();
 for(const fact of s.milestones||[]){
  if(fact.date<s.seasonStart||fact.date>s.date)continue;
  const a=add('fact:'+fact.id,fact.date,fact.national||fact.kind==='callup'?'international':fact.competitionId?'league':'club','operation',fact.fields);
  a.eventKey=fact.kind;a.competitionId=fact.competitionId;
  if(fact.competitionId&&['clinch','majorTitle','driverClinch','nationalTitle'].includes(fact.kind))
    titleIds.add(fact.competitionId);
 }
 for(const c of s.competitions){
  if(c.end&&c.end<s.seasonStart)continue;
  if(titleIds.has(c.id)){
   const oldId=s.year+':champion:'+c.id+':'+c.season;
   if(byId.delete(oldId))for(const [key,post] of posts)if(post.article===oldId)posts.delete(key);
  }
  const category=c.national?'international':'league';
  if(c.start&&c.start>=s.seasonStart&&c.start<=s.date){const a=add('opening:'+c.id+':'+c.season,c.start,category,'opening',[c.name,String(c.scheduled)]);react(a,'opening',[c.name],1);}
  if(c.played&&!c.complete)add('progress:'+c.id+':'+s.date.slice(0,7),s.date,category,'progress',[c.name,String(c.played),String(c.scheduled),c.leader||'']);
  if(c.complete&&c.champion&&!titleIds.has(c.id)){const a=add('champion:'+c.id+':'+c.season,c.end&&c.end<=s.date?c.end:s.date,category,'champion',[c.name,c.champion,c.mvp||'']);react(a,'champion',[c.champion,c.name],3);}
 }
 for(const r of s.races||[]){if(r.date<s.seasonStart||r.date>s.date)continue;const a=add('race:'+r.id,r.date,'club','race',[r.name,r.winner,r.team,r.podium.join(' · ')]);react(a,'champion',[r.winner,r.name],3);}
 if(Number.isFinite(s.balance))add('finance:'+s.date,s.date,'finance','finance',[s.clubName,String(Math.round(s.balance)),s.currency]);
 for(const op of s.operations){if(op.date&&(op.date>s.date||op.date<s.seasonStart))continue;add('operation:'+op.id,op.date||s.date,'operations','operation',[op.title,op.body]);}
 m.articles=[...byId.values()].sort((a,b)=>b.date.localeCompare(a.date)||a.id.localeCompare(b.id));
 m.posts=[...posts.values()].sort((a,b)=>b.date.localeCompare(a.date)||a.id.localeCompare(b.id));
 compactWorldMedia(m,s.date);
 enrichMedia(m,s);
 return compactWorldMedia(m,s.date);
}
export function applyMediaAction(host:MediaHost,action:MediaAction){
 const m=host.managerFeatures?.media;if(!m)throw Error('메일함을 먼저 여세요.');
 if(action.type==='press'){answerPress(host,m,action);return;}
 if(action.type==='read'&&action.id?.startsWith('desk-')){const mail=m.dispatch?.items.find(v=>v.id===action.id);if(mail)mail.read=true;return;}
 if(action.type==='readAll'){for(const v of m.dispatch?.items||[])v.read=true;for(const a of m.articles)a.read=true;return;}
 const a=m.articles.find(a=>a.id===action.id)||m.scraps.find(a=>a.id===action.id);if(!a)throw Error('기사를 찾을 수 없습니다.');
 if(action.type==='read'){a.read=true;return;}
 if(action.type!=='scrap')throw Error('지원하지 않는 메일함 작업입니다.');
 const index=m.scraps.findIndex(x=>x.id===a.id);
 if(index>=0)m.scraps.splice(index,1);
 else {if(m.scraps.length>=2000)throw Error('스크랩함이 가득 찼습니다. 오래된 스크랩을 정리하세요.');m.scraps.unshift(structuredClone({...a,read:true}));}
}
