import {ports} from './world.ts';
import type {Nation} from './nations.ts';

export type TrafficKind='pirate'|'patrol'|'merchant'|'explorer';
const themes={
 europe:{name:'유럽 대서양',nations:['포르투갈','스페인','프랑스','잉글랜드','네덜란드'],prefix:['서풍','은빛 나침반','푸른 등대','북극성','황금 닻','붉은 갈매기'],hulls:['west-caravel','west-brig','west-galleon','west-frigate','west-two-decker']},
 mediterranean:{name:'지중해',nations:['베네치아','오스만','스페인','프랑스'],prefix:['레반트','초승달','산호 만','시로코','검은 해협','사자의 항로'],hulls:['special-felucca','special-xebec','special-armed-xebec','special-galleass','special-great-galleass']},
 africa:{name:'아프리카 대서양',nations:['포르투갈','네덜란드','잉글랜드','프랑스'],prefix:['기니 해안','상아곶','희망봉','대서양 무역풍','붉은 모래','야자 해안'],hulls:['regional-pirogue','west-caravel','west-carrack','west-galleon','west-indiaman']},
 swahili:{name:'스와힐리 해안',nations:['오스만','포르투갈','네덜란드'],prefix:['잔지바르','산호초','스와힐리','남서 계절풍','상아 해안','달의 섬'],hulls:['regional-mtepe','regional-baghlah','regional-ghanjah','west-carrack','west-indiaman']},
 indian:{name:'중동·인도양',nations:['오스만','포르투갈','잉글랜드','네덜란드'],prefix:['계절풍','아라비아','말라바르','청금석','진주만','벵골'],hulls:['regional-gallivat','regional-baghlah','regional-grab','regional-ghanjah','west-indiaman']},
 southeast:{name:'동남아시아',nations:['중국','네덜란드','포르투갈','스페인'],prefix:['향료 군도','말라카','자바','황금 반도','술루','남해'],hulls:['regional-padewakang','east-fuchuan','regional-jong','east-ocean-fuchuan','east-great-fuchuan']},
 east:{name:'동아시아',nations:['중국','일본','한국'],prefix:['동해','황해','흑조','주홍 돛','비취 항로','해룡'],hulls:['east-coastal-junk','east-shachuan','east-fuchuan','east-ocean-fuchuan','east-great-fuchuan']},
 caribbean:{name:'카리브해',nations:['스페인','잉글랜드','프랑스','네덜란드','해적'],prefix:['산호 군도','붉은 거북','조개 나침반','무역풍','은빛 모래','자유 형제'],hulls:['regional-bermuda-sloop','special-schooner','west-brig','west-frigate','west-galleon']},
 north:{name:'북미 연안',nations:['잉글랜드','프랑스','스페인','네덜란드'],prefix:['북방 어장','대서양 개척단','태평양 측량단','단풍','뉴펀들랜드','푸른 삼나무'],hulls:['regional-bermuda-sloop','special-schooner','west-fluyt','regional-baltimore-clipper','west-frigate']},
 south:{name:'남미 연안',nations:['스페인','포르투갈','프랑스','네덜란드'],prefix:['남십자성','은의 항로','브라질 해류','태평양 연안','파타고니아','붉은 노을'],hulls:['regional-jangada','regional-dalca','west-caravel','west-galleon','west-frigate']},
 pacific:{name:'오세아니아·태평양',nations:['독립','잉글랜드','프랑스','네덜란드'],prefix:['남태평양','별의 길','산호 환초','큰 파도','군도 연합','남쪽 바람'],hulls:['regional-flying-proa','regional-double-canoe','regional-drua','special-schooner','west-frigate']},
} satisfies Record<string,{name:string;nations:Nation[];prefix:string[];hulls:string[]}>;
export type TrafficRegion=keyof typeof themes;
export function trafficRegion(port:number):TrafficRegion {
 const p=ports[port];
 if(p.region==='유럽')return p.lat<46&&p.lon>-6?'mediterranean':'europe';
 if(p.region==='아프리카')return p.lat>24?'mediterranean':p.lon>25?'swahili':'africa';
 if(p.region==='중동·인도')return 'indian';
 if(p.region==='동남아시아')return 'southeast';
 if(p.region==='동아시아')return 'east';
 if(p.region==='북중미')return p.lat<28?'caribbean':'north';
 if(p.region==='남미')return 'south';
 return 'pacific';
}
const kindNames:Record<TrafficKind,string>={pirate:'약탈 함대',patrol:'순찰 전대',merchant:'무장 상단',explorer:'탐사 선단'};
// Eleven regional sets × four roles × five strengths. Fleet names, hulls and
// rewards are resolved together and snapshotted when a battle starts.
export const fleetTemplates=Object.entries(themes).flatMap(([region,t])=>(Object.keys(kindNames) as TrafficKind[]).flatMap(kind=>Array.from({length:5},(_,tier)=>{
 const count=[1,2,3,5,8][tier],ships=Array.from({length:count},(_,i)=>t.hulls[Math.max(0,tier-(i%3===2?1:0))]);
 return {id:`${region}-${kind}-${tier}`,region:region as TrafficRegion,regionName:t.name,kind,tier,ships,reward:Math.round([600,1100,2600,5800,12000][tier]*(kind==='pirate'?1:kind==='patrol'?.9:kind==='merchant'?.75:.65))};
})));
export function trafficTemplate(region:TrafficRegion,kind:TrafficKind,tier:number,identity:number){
 const t=themes[region],template=fleetTemplates.find(t=>t.region===region&&t.kind===kind&&t.tier===tier)!;
 return {...template,name:`${t.prefix[identity%t.prefix.length]} ${kindNames[kind]} ${1+Math.floor(identity/t.prefix.length)}`,nation:t.nations[identity%t.nations.length] as Nation};
}
