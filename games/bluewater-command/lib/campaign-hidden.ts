import type {NationDef,ScenarioId} from './campaign-data';
// Hidden data: smaller navies kept complete (fleets, goals, briefing, ships and translations)
// but left out of the game. Their countries still appear on the map as lands.
// To bring one back, add its id to ENABLED_HIDDEN, e.g. {ww2:['PL']}, then check the balance.
export const ENABLED_HIDDEN:Partial<Record<ScenarioId,string[]>>={};
export const HIDDEN_NATIONS:Partial<Record<ScenarioId,NationDef[]>>={
 pacific:[
  {id:'NL',name:'네덜란드',side:'A',joins:1,income:1,home:'malacca',goal:{},goalText:'',brief:'',fleets:[{name:'동인도 전대',zone:'malacca',ships:'De_Ruyter Java Evertsen Kortenaer K_XV'}]},
  {id:'CW',name:'호주',side:'A',joins:1,income:2,home:'solomon',goal:{},goalText:'',brief:'',fleets:[{name:'호주 전대',zone:'solomon',ships:'HMAS_Australia HMAS_Canberra HMAS_Hobart Napier'}]},
  {id:'KR',name:'한국',side:'A',playable:true,free:true,fictional:true,joins:99,starts:1,income:3,home:'hawaii',goal:{lands:['korea'],control:[['korea',60]]},goalText:'대한해협 제해권 +60을 달성하고 한국 광복',brief:'가상 시나리오입니다. 당시 광복군에는 함대가 없었습니다. 미국에서 빌린 배로 하와이에서 출발해 조국의 바다로 돌아갑니다.',fleets:[{name:'광복 전대',zone:'hawaii',ships:'Hansan Myeongnyang Noryang Angolpo'}]},
 ],
 ww2:[
  {id:'NL',name:'네덜란드',side:'A',joins:5,income:1,home:'channel',goal:{lands:['lowlands'],control:[['channel',90],['baltic',80]]},goalText:'네덜란드를 해방하고 북해 제해권 +90, 발트해 제해권 +80 달성',brief:'본토를 잃고 영국 항구에서 다시 시작합니다. 북해의 제해권을 되찾아 고향에 돌아가는 것이 목표입니다.',fleets:[{name:'자유 네덜란드 전대',zone:'channel',ships:'Sumatra Tromp Isaac_Sweers O_21 O_24'},{name:'동인도 전대',zone:'malacca',ships:'De_Ruyter Java Evertsen Kortenaer K_XV'}],playable:true,free:true,starts:6},
  {id:'CW',name:'호주',side:'A',joins:1,income:2,home:'solomon',goal:{},goalText:'',brief:'',fleets:[{name:'호주 전대',zone:'solomon',ships:'HMAS_Australia HMAS_Canberra HMAS_Hobart Napier'}]},
  {id:'KR',name:'한국',side:'A',playable:true,free:true,fictional:true,joins:99,starts:14,income:6,home:'hawaii',goal:{lands:['korea']},goalText:'대한해협의 제해권을 얻어 한국 광복',brief:'가상 시나리오입니다. 당시 광복군에는 함대가 없었습니다. 미국에서 빌린 배로 하와이에서 출발해 조국의 바다로 돌아갑니다.',fleets:[{name:'광복 전대',zone:'hawaii',ships:'Hansan Myeongnyang Noryang Angolpo'}]},
  {id:'PL',name:'폴란드',side:'A',playable:true,free:true,joins:1,starts:6,income:1,home:'channel',goal:{lands:['poland'],control:[['baltic',90],['channel',60]]},goalText:'폴란드를 해방하고 발트해 제해권 +90, 북해 제해권 +60 달성',brief:'개전 직전 영국으로 빠져나온 구축함 전대입니다. 발트해까지 돌아가야 합니다.',fleets:[{name:'폴란드 구축함 전대',zone:'channel',ships:'Błyskawica Burza Grom Wilk'}]},
  {id:'NO',name:'노르웨이',side:'A',playable:true,free:true,joins:4,starts:6,income:2,home:'channel',goal:{lands:['norway'],control:[['norwegian',80]]},goalText:'노르웨이를 해방하고 노르웨이해 제해권 +80 달성',brief:'영국에서 빌린 배로 싸웁니다. 노르웨이해의 제해권을 얻으면 고향에 상륙할 수 있습니다.',fleets:[{name:'자유 노르웨이 전대',zone:'channel',ships:'Sleipner St_Albans Lincoln Uredd'}]},
  {id:'FF',name:'자유 프랑스',side:'A',playable:true,free:true,joins:99,starts:6,income:2,home:'eatlantic',goal:{lands:['france'],control:[['channel',80],['wmed',30]]},goalText:'프랑스를 해방하고 북해 제해권 +80, 서지중해 제해권 +30 달성',brief:'항복을 거부한 배 몇 척으로 시작합니다. 전과를 쌓아 함대를 키우고 프랑스를 되찾으십시오.',fleets:[{name:'자유 프랑스 전대',zone:'eatlantic',ships:'Courbet Primauguet Le_Triomphant Le_Fantasque Rubis Surcouf'}]},
 ],
};
export const enabledHidden=(id:ScenarioId):NationDef[]=>(HIDDEN_NATIONS[id]||[]).filter(n=>ENABLED_HIDDEN[id]?.includes(n.id));
