// Match the former sidebar layout, then enlarge both dimensions by 150%.
export function raceDisplaySize(panelWidth:number,screenWidth:number){
 const oldWidth=Math.max(1,panelWidth-(screenWidth>1050?350:0));
 return {width:oldWidth*1.5,height:Math.max(screenWidth<=650?290:400,oldWidth/1.7)*1.5};
}
