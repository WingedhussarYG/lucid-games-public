export type PartnerBonus={developmentDiscount:number;researchReduction:number;researchGain:number;maintenanceDiscount:number;funding:number};
export type PartnerDefinition={id:string;name:string;series:string;group:string;summary:string;source:string;entity:'team'|'company';bonuses?:PartnerBonus};
const wes='';
const naes='';
const manufacturers='';
const genesis='';
function team(id:string,name:string,series:string,group:string,summary:string,source=wes):PartnerDefinition{return {id,name,series,group,summary,source,entity:'team'};}
function company(id:string,name:string,series:string,group:string,summary:string,source:string,bonuses:PartnerBonus):PartnerDefinition{return {id,name,series,group,summary,source,entity:'company',bonuses};}
const maker={developmentDiscount:.04,researchReduction:.04,researchGain:.02,maintenanceDiscount:0,funding:1.2e6};
const energy={developmentDiscount:0,researchReduction:.03,researchGain:.02,maintenanceDiscount:.07,funding:1.8e6};
export const EXTRA_PARTNERS:PartnerDefinition[]=[
 team('castellet','르카스텔레 백스트레이트','WMF WES · Hyperclass','르카스텔레 백스트레이트','공개판 레이싱 협력 구단',genesis),
 team('tunbridge','턴브리지 플라이휠','WMF WES · Hyperclass','턴브리지 플라이휠','공개판 레이싱 협력 구단'),
 team('baudour','보두르 에이펙스','WMF WES · Hyperclass / NAES NAP','보두르 에이펙스','공개판 레이싱 협력 구단'),
 team('piacenza-83','피아첸차 레드라인','WMF WES · Hyperclass','피아첸차 레드라인','공개판 레이싱 협력 구단'),
 team('versailles','베르사유 오버컷','WMF WES · Hyperclass','베르사유 오버컷','공개판 레이싱 협력 구단'),
 team('surrey','서리 페이스노트','WMF WES · EGT','서리 페이스노트','공개판 레이싱 협력 구단'),
 team('piacenza-pw','피아첸차 피트월','WMF WES · EGT','피아첸차 피트월','공개판 레이싱 협력 구단'),
 team('seattle','시애틀 다운포스','WMF WES · EGT','시애틀 다운포스','공개판 레이싱 협력 구단'),
 team('baudour-gt','보두르 백스트레이트','WMF WES · EGT','보두르 백스트레이트','공개판 레이싱 협력 구단'),
 team('hampshire','햄프셔 기어웍스','WMF WES · EGT','햄프셔 기어웍스','공개판 레이싱 협력 구단'),
 team('istanbul','이스탄불 사이드포드','WMF WES · EGT','이스탄불 사이드포드','공개판 레이싱 협력 구단'),
 team('cesena','체세나 헤어핀','WMF WES · EGT','체세나 헤어핀','공개판 레이싱 협력 구단'),
 team('ummendorf','우멘도르프 모노코크','WMF WES · EGT','우멘도르프 모노코크','공개판 레이싱 협력 구단'),
 team('rabastens','라바스탕 언더컷','WMF WES · EGT','라바스탕 언더컷','공개판 레이싱 협력 구단'),
 team('meuspath','모이스파트 위시본','WMF WES · EGT','모이스파트 위시본','공개판 레이싱 협력 구단'),
 team('tailem-bend','테일럼벤드 그리드라인','WMF WES · EGT','테일럼벤드 그리드라인','공개판 레이싱 협력 구단'),
 team('mooresville','무어스빌 토크','NAES · NAP','무어스빌 토크','공개판 레이싱 협력 구단',naes),
 team('brownsburg','브라운스버그 연석','NAES · NAP','브라운스버그 연석','공개판 레이싱 협력 구단',naes),
 team('denver','덴버 아웃랩','NAES · NAP','덴버 아웃랩','공개판 레이싱 협력 구단',naes),
 team('pataskala','퍼태스컬라 론치','NAES · NAP','퍼태스컬라 론치','공개판 레이싱 협력 구단',naes),
 team('savage','사바그 캠버','NAES · NAP','사바그 캠버','공개판 레이싱 협력 구단',naes),
 company('namyang-group','Namyang Motor · 남양 모터','자동차 제조사','Namyang Motor Group','르카스텔레 백스트레이트의 제조사. 엔진·섀시 공동 개발 경험을 가진 제휴 후보.',genesis,{...maker,researchReduction:.06}),
 company('mikawa-group','Mikawa Motor Corporation','자동차 제조사','Mikawa Motor','WES 프로토타입과 모터스포츠 개발 프로그램을 운영하는 제조사.',manufacturers,{...maker,developmentDiscount:.05}),
 company('isar-group','Isar Motorwerke · IM','자동차 제조사','Isar Motorwerke','하이브리드 프로토타입과 GT 모터스포츠 프로그램을 운영하는 제조사.',manufacturers,{...maker,researchGain:.03}),
 company('neckar-group','Neckar Sportwagen AG','자동차 제조사','Neckar Sportwagen','프로토타입·GT 레이싱 차량을 개발하는 자동차 제조사.',manufacturers,{...maker,researchReduction:.05}),
 company('stern-group','Sternwerk Automobil','자동차 제조사','Sternwerk Group','GP1 파워유닛과 GT 레이싱에 참여하는 자동차 그룹. 팀·브랜드는 별도 제휴 대상이다.','',{...maker,maintenanceDiscount:.03}),
 company('vierring-group','Vierring Sport','자동차 제조사','Vierring Group','GP1 제조사 프로그램의 엔지니어링·연구 협력 후보.','',{...maker,researchReduction:.06}),
 company('tenryu-group','Tenryu Motor · TRC','자동차 제조사','Tenryu Motor','레이싱 엔진과 하이브리드 파워유닛을 개발하는 제조사.','',{...maker,maintenanceDiscount:.04}),
 company('rouge-group','Rouge River Racing','자동차 제조사','Rouge River Motor Company','GT 레이싱과 파워트레인 개발에 참여하는 자동차 제조사.',manufacturers,{...maker,funding:1.8e6}),
 company('sochaux-group','Sochaux Sport','자동차 제조사','Montbéliard Auto Group','WES 하이브리드 차량 개발 프로그램.','',{...maker,researchGain:.03}),
 company('conch','Conch Energy','에너지·정유기업','Conch Energy','연료·윤활유 연구와 내구레이싱 기술 지원을 진행한다.','',{...energy,maintenanceDiscount:.08}),
 company('twinspire','Twin Spire Energy','에너지·정유기업','Twin Spire Energy','GP1 팀의 타이틀·기술 파트너로 연료와 유체 기술을 지원한다.','',{...energy,researchReduction:.05}),
 company('dhahran','Dhahran Petroleum','에너지·정유기업','Dhahran Petroleum','GP1 팀과 자원·연구를 연계하며 지속가능 연료를 공급한다.','',{...energy,funding:2.4e6}),
 company('omnia','Omnia Énergies','에너지·정유기업','Omnia Énergies','WES 연료 공급과 모터스포츠 협력을 진행한다.','',{...energy,researchGain:.03}),
 company('helios-castor','Helios · Castor Oils','에너지·정유기업','Helios / Castor','연료·윤활유 및 유체 연구를 지원하는 기술 제휴 후보.','',{...energy,maintenanceDiscount:.09}),
 company('pegasus','Pegasus Petroleum · Pegasus One','에너지·정유기업','Pegasus Petroleum','레이싱 연료·엔진·기어박스 윤활유 개발 경험을 가진 기술 제휴 후보.','',{...energy,researchReduction:.04}),
];
