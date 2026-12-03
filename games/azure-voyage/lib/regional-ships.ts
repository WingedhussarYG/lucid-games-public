// All numeric performance values are game balance, never claimed historical measurements.
export type BuildRegion='동아시아'|'유럽·카리브'|'북미'|'남미'|'아프리카'|'동남아시아'|'중동'|'인도'|'오세아니아';
export type RegionalDesign={id:string;name:string;tier:number;region:BuildRegion;period:string;rig:string;role:string;hp:number;cargo:number;speed:number;power:number;crew:number;index:number;note:string};
const rows:[string,string,number,BuildRegion,string,string,string,number,number,number,number,number,string][]=[
 ['bermuda-sloop','버뮤다 슬루프',4,'북미','17–18세기','단일 돛대 종범','고속 교역',145,95,550,32,35,'버뮤다에서 발전한 빠른 슬루프 계열.'],
 ['baltimore-clipper','볼티모어 클리퍼',7,'북미','18세기 말–19세기 초','톱세일 스쿠너','사략·급송',235,130,585,59,95,'체서피크만의 빠른 선형을 가진 스쿠너 계열.'],
 ['birchbark-canoe','북미 수피 카누',1,'북미','근세 전통 선형','노·보조 돛','연안 탐사',70,35,350,10,8,'자작나무 껍질 카누. 기본 추진은 노이며 게임 모델에 보조 돛을 적용했습니다.'],
 ['jangada','장가다',1,'남미','근세 전통 선형','단일 삼각 돛','연안 어업',75,42,370,12,6,'브라질 북동부의 통나무 뗏목 계열.'],
 ['dalca','달카',2,'남미','16–18세기','노·보조 돛','군도 교역',105,60,370,18,12,'칠로에·파타고니아의 널판을 꿰맨 배. 돛을 병용한 변형을 반영.'],
 ['mtepe','음테페',4,'아프리카','근세 전통 선형','직사각 돛','계절풍 교역',155,125,405,28,32,'동아프리카 스와힐리 연안의 꿰맨 선체 범선.'],
 ['pirogue','세네갈 범장 피로그',2,'아프리카','근세 전통 선형','노·보조 돛','연안 운송',100,65,385,17,14,'서아프리카 통나무배 계열. 지역의 다양한 형태를 통합한 게임 모델.'],
 ['jong','자바 종',9,'동남아시아','15–17세기','탄자 돛','대양 대량 운송',370,290,430,72,180,'자바·말레이 해역의 대형 판재 선체 교역선.'],
 ['padewakang','파데와캉',6,'동남아시아','18–19세기','탄자 돛','군도·대양 교역',225,185,470,43,55,'술라웨시 남부 마카사르 계열의 교역 범선.'],
 ['baghlah','바글라 다우',7,'중동','18–19세기','세티 돛','대양 교역',255,220,450,45,65,'페르시아만과 인도양의 대형 다우 선형.'],
 ['ghanjah','간자 다우',6,'중동','18–19세기','세티 돛','장거리 교역',220,195,475,39,55,'오만과 인도양 교역에 쓰인 다우 계열.'],
 ['grab','마라타 그라브',7,'인도','17–18세기','혼합 범장','해안 전투',260,125,495,68,140,'인도 서해안의 무장 함선 계열.'],
 ['gallivat','갈리바트',4,'인도','17–18세기','노·라틴 돛','연안 전투',160,80,480,41,90,'인도 서해안에서 돛과 노를 병용한 경쾌한 군선.'],
 ['drua','드루아',8,'오세아니아','18–19세기','집게발 돛','대양 수송',275,240,485,46,100,'피지의 비대칭 쌍동 범선 계열.'],
 ['double-canoe','폴리네시아 쌍동 항해선',5,'오세아니아','전통 대양 항해','집게발 돛','대양 탐사',185,145,510,28,40,'폴리네시아의 쌍동 항해 전통을 반영한 모델.'],
 ['flying-proa','차모로 플라잉 프로아',3,'오세아니아','17–18세기 기록','집게발 돛','고속 탐사',120,58,565,19,12,'마리아나 제도의 비대칭 선체·아웃리거 범선.']
];
export const regionalDesigns:RegionalDesign[]=rows.map(([id,name,tier,region,period,rig,role,hp,cargo,speed,power,crew,note],index)=>({id:'regional-'+id,name,tier,region,period,rig,role,hp,cargo,speed,power,crew,note,index}));
