import {locales,type Locale} from './locales';

// Proper-name spellings checked against the supplied UK English novels, volumes I–VII.
// Full game polity titles may differ from the novel's historical titles.
// Explicit author-approved faction titles override earlier transliterations.
export const nationNames:readonly (readonly [string,string,string,string,string,string,string])[]=[
 ["에바 제국", "Eva Empire", "Eva Empire", "Eva Empire", "Eva Empire", "Eva Empire", "Eva Empire"],
 ["벨로키아 왕국", "Kingdom of Bellokia", "Kingdom of Bellokia", "Kingdom of Bellokia", "Kingdom of Bellokia", "Kingdom of Bellokia", "Kingdom of Bellokia"],
 ["크라시아 공화국", "Krasian Republic", "Krasian Republic", "Krasian Republic", "Krasian Republic", "Krasian Republic", "Krasian Republic"],
 ["오르도스 연방", "Ordos Federation", "Ordos Federation", "Ordos Federation", "Ordos Federation", "Ordos Federation", "Ordos Federation"],
 ["카파시아 왕국", "Kingdom of Capasia", "Kingdom of Capasia", "Kingdom of Capasia", "Kingdom of Capasia", "Kingdom of Capasia", "Kingdom of Capasia"],
 ["레오나드 왕국", "Kingdom of Leonard", "Kingdom of Leonard", "Kingdom of Leonard", "Kingdom of Leonard", "Kingdom of Leonard", "Kingdom of Leonard"],
 ["집행 전단", "Legion of Enforcement", "Legion of Enforcement", "Legion of Enforcement", "Legion of Enforcement", "Legion of Enforcement", "Legion of Enforcement"],
 ["자유의 아들들", "Sons of Freedom", "Sons of Freedom", "Sons of Freedom", "Sons of Freedom", "Sons of Freedom", "Sons of Freedom"],
 ["차원 의회", "Dimensional Council", "Dimensional Council", "Dimensional Council", "Dimensional Council", "Dimensional Council", "Dimensional Council"],
 ["에트루리아 제국", "Etrurian Empire", "Etrurian Empire", "Etrurian Empire", "Etrurian Empire", "Etrurian Empire", "Etrurian Empire"],
 ["가빈 신성 제국", "Holy Gabin Empire", "Holy Gabin Empire", "Holy Gabin Empire", "Holy Gabin Empire", "Holy Gabin Empire", "Holy Gabin Empire"],
 ['원로원 직할령','Senate Territories','Territorios del Senado','元老院直轄領','元老院直辖领','Senatsgebiete','Territoires du Sénat'],
 ["헤테보잔 자치령", "Hetebozan Autonomous Territory", "Hetebozan Autonomous Territory", "Hetebozan Autonomous Territory", "Hetebozan Autonomous Territory", "Hetebozan Autonomous Territory", "Hetebozan Autonomous Territory"],
 ["킹덤의 아이들", "Children of Kingdom", "Children of Kingdom", "Children of Kingdom", "Children of Kingdom", "Children of Kingdom", "Children of Kingdom"],
 ['항성 개척국','Stellar Frontier State','Estado de la Frontera Estelar','恒星開拓国','恒星开拓国','Stellarer Grenzstaat','État de la frontière stellaire'],
 ['자유 행성 공동체','Free Planetary Commonwealth','Comunidad de Planetas Libres','自由惑星共同体','自由行星共同体','Gemeinschaft freier Planeten','Communauté des planètes libres'],
 ['은하 자치연맹','Galactic Autonomous League','Liga Autónoma Galáctica','銀河自治同盟','银河自治联盟','Galaktischer Autonomiebund','Ligue autonome galactique'],
 ['별빛 계승국','Starlight Successor State','Estado Heredero de la Luz Estelar','星光継承国','星光继承国','Sternenlicht-Erbenstaat','État héritier de la lumière stellaire'],
 ['고대 유산 의회','Ancient Heritage Council','Consejo del Legado Ancestral','古代遺産評議会','古代遗产议会','Rat des uralten Erbes','Conseil de l’héritage antique'],
 ['은빛 성간 연합','Silver Interstellar Union','Unión Interestelar de Plata','銀の星間連合','白银星际联盟','Silberne interstellare Union','Union interstellaire d’argent'],
 ['아우렐리안 성약회','Aurelian Covenant','Pacto Aureliano','アウレリアン聖約会','奥勒利安圣约会','Aurelianischer Bund','Alliance aurélienne'],
 ['제로 합의체','Zero Consensus','Consenso Cero','ゼロ合議体','零点共识体','Null-Konsens','Consensus Zéro'],
 ['붉은 송곳니 군벌','Red Fang Warlords','Señores del Colmillo Rojo','赤き牙の軍閥','赤牙军阀','Kriegsherren des Roten Fangzahns','Seigneurs du Croc rouge'],
 ["엘다 유산 연합", "Eltha Heritage Union", "Eltha Heritage Union", "Eltha Heritage Union", "Eltha Heritage Union", "Eltha Heritage Union", "Eltha Heritage Union"],
 ["카빌라 군체", "Kavila Hive", "Kavila Hive", "Kavila Hive", "Kavila Hive", "Kavila Hive", "Kavila Hive"],
 ["야민 부족 연맹", "Yamin Tribal Confederation", "Yamin Tribal Confederation", "Yamin Tribal Confederation", "Yamin Tribal Confederation", "Yamin Tribal Confederation", "Yamin Tribal Confederation"],
 ['테라 변경 공화국','Terran Frontier Republic','República de la Frontera Terrana','テラ辺境共和国','泰拉边境共和国','Terranische Grenzrepublik','République frontalière terrienne'],
 ["킹덤 선봉대", "Kingdom Vanguard", "Kingdom Vanguard", "Kingdom Vanguard", "Kingdom Vanguard", "Kingdom Vanguard", "Kingdom Vanguard"],
 ["우마르 고왕국", "Umar Old Kingdom", "Umar Old Kingdom", "Umar Old Kingdom", "Umar Old Kingdom", "Umar Old Kingdom", "Umar Old Kingdom"],
 ["미르 용제국", "Mir Dragon Empire", "Mir Dragon Empire", "Mir Dragon Empire", "Mir Dragon Empire", "Mir Dragon Empire", "Mir Dragon Empire"],
 ['자유 항성 약탈단','Free Star Raiders','Saqueadores de las Estrellas Libres','自由恒星略奪団','自由恒星掠夺团','Freie Sternenplünderer','Pillards des étoiles libres'],
 ['이르케인 원정단','Irkein Expedition','Expedición Irkein','イルケイン遠征団','伊尔凯因远征队','Irkein-Expedition','Expédition Irkein'],
 ['니다벨리르 원정단','Nidavellir Expedition','Expedición Nidavellir','ニダヴェリル遠征団','尼达维利尔远征队','Nidavellir-Expedition','Expédition Nidavellir'],
 ['카카루쿠 원정단','Kakaruku Expedition','Expedición Kakaruku','カカルク遠征団','卡卡鲁库远征队','Kakaruku-Expedition','Expédition Kakaruku'],
 ['네크로노미언 원정단','Necronomian Expedition','Expedición Necronomian','ネクロノミアン遠征団','奈克罗诺米安远征队','Necronomian-Expedition','Expédition Necronomian'],
 ['성해 원정단','Starsea Expedition','Expedición del Mar Estelar','星海遠征団','星海远征队','Sternenmeer-Expedition','Expédition de la mer stellaire'],
 ['신성 원정단','Divine Expedition','Expedición Divina','神聖遠征団','神圣远征队','Göttliche Expedition','Expédition divine'],
];
const byName=new Map(nationNames.map(row=>[row[0],row]));
// Names the game generates for factions (not names a player typed in another form).
export const isGeneratedNationName=(name:string)=>byName.has(name.trim());
// Default fleet names the game assigns ('제1 원정함대', '예비 함대 2', '<faction> 제1함대').
export const isGeneratedFleetName=(name:string)=>{const n=name.trim();return /^제\d+ 원정함대$/.test(n)||/^예비 함대 \d+$/.test(n)||n.endsWith(' 제1함대')&&byName.has(n.slice(0,-5));};
export function localiseNationName(name:string,locale:Locale='ko'):string{
 return byName.get(name)?.[Math.max(0,locales.indexOf(locale))]??name;
}

// Exact historical catalogue aliases only; other player-chosen names remain opaque.
export const canonicalNationName=(name:string)=>({
 'Jiphaeng Flotilla':'Legion of Enforcement',
 'Enforcement Squadron':'Legion of Enforcement',
 'Enforcement Corps':'Legion of Enforcement',
 'Flotilla Jiphaeng':'Legion of Enforcement',
 'Flottille Jiphaeng':'Legion of Enforcement',
} as Record<string,string>)[name]??name;
