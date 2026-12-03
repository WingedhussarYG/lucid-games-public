import {locales,type Locale} from './locales';

// Proper-name spellings checked against the supplied UK English novels, volumes I–VII.
// Full game polity titles may differ from the novel's historical titles.
// Explicit author-approved faction titles override earlier transliterations.
export const nationNames:readonly (readonly [string,string,string,string,string,string,string])[]=[
 ['에바 제국','Eva Empire','Imperio de Eva','エヴァ帝国','埃瓦帝国','Eva-Imperium','Empire d’Eva'],
 ['벨로키아 왕국','Kingdom of Bellokia','Reino de Bellokia','ベロキア王国','贝洛基亚王国','Königreich Bellokia','Royaume de Bellokia'],
 ['크라시아 공화국','Krasian Republic','República de Krasia','クラシア共和国','克拉西亚共和国','Republik Krasia','République de Krasia'],
 ['오르도스 연방','Ordos Federation','Federación de Ordos','オルドス連邦','奥尔多斯联邦','Ordos-Föderation','Fédération d’Ordos'],
 ['카파시아 왕국','Kingdom of Capasia','Reino de Capasia','カパシア王国','卡帕西亚王国','Königreich Capasia','Royaume de Capasia'],
 ['레오나드 왕국','Kingdom of Leonard','Reino de Leonard','レオナード王国','莱奥纳德王国','Königreich Leonard','Royaume de Leonard'],
 ['집행 전단','Legion of Enforcement','Legión del Orden','ジペン戦隊','吉蓬舰队','Jiphaeng-Flottille','Légion de l’Ordre'],
 ['자유의 아들들','Sons of Freedom','Hijos de la Libertad','自由の息子たち','自由之子','Söhne der Freiheit','Fils de la Liberté'],
 ['차원 의회','Dimensional Council','Consejo Dimensional','次元評議会','次元议会','Dimensionsrat','Conseil dimensionnel'],
 ['에트루리아 제국','Etrurian Empire','Imperio de Etruria','エトルリア帝国','埃特鲁里亚帝国','Etrurisches Imperium','Empire d’Étrurie'],
 ['가빈 신성 제국','Holy Gabin Empire','Sacro Imperio de Gabin','ガビン神聖帝国','加宾神圣帝国','Heiliges Gabin-Reich','Saint-Empire de Gabin'],
 ['원로원 직할령','Senate Territories','Territorios del Senado','元老院直轄領','元老院直辖领','Senatsgebiete','Territoires du Sénat'],
 ['헤테보잔 자치령','Hetebozan Autonomous Territory','Territorio Autónomo Hetebozan','ヘテボザン自治領','赫特博赞自治领','Autonomes Gebiet der Hetebozan','Territoire autonome des Hetebozan'],
 ['킹덤의 아이들','Children of Kingdom','Hijos de Kingdom','キングダムの子供たち','金德姆之子','Kinder von Kingdom','Enfants de Kingdom'],
 ['항성 개척국','Stellar Frontier State','Estado de la Frontera Estelar','恒星開拓国','恒星开拓国','Stellarer Grenzstaat','État de la frontière stellaire'],
 ['자유 행성 공동체','Free Planetary Commonwealth','Comunidad de Planetas Libres','自由惑星共同体','自由行星共同体','Gemeinschaft freier Planeten','Communauté des planètes libres'],
 ['은하 자치연맹','Galactic Autonomous League','Liga Autónoma Galáctica','銀河自治同盟','银河自治联盟','Galaktischer Autonomiebund','Ligue autonome galactique'],
 ['별빛 계승국','Starlight Successor State','Estado Heredero de la Luz Estelar','星光継承国','星光继承国','Sternenlicht-Erbenstaat','État héritier de la lumière stellaire'],
 ['고대 유산 의회','Ancient Heritage Council','Consejo del Legado Ancestral','古代遺産評議会','古代遗产议会','Rat des uralten Erbes','Conseil de l’héritage antique'],
 ['은빛 성간 연합','Silver Interstellar Union','Unión Interestelar de Plata','銀の星間連合','白银星际联盟','Silberne interstellare Union','Union interstellaire d’argent'],
 ['아우렐리안 성약회','Aurelian Covenant','Pacto Aureliano','アウレリアン聖約会','奥勒利安圣约会','Aurelianischer Bund','Alliance aurélienne'],
 ['제로 합의체','Zero Consensus','Consenso Cero','ゼロ合議体','零点共识体','Null-Konsens','Consensus Zéro'],
 ['붉은 송곳니 군벌','Red Fang Warlords','Señores del Colmillo Rojo','赤き牙の軍閥','赤牙军阀','Kriegsherren des Roten Fangzahns','Seigneurs du Croc rouge'],
 ['엘다 유산 연합','ELTHA Heritage Union','Unión del Legado ELTHA','エルサ遺産連合','埃尔萨遗产联盟','ELTHA-Erbenbund','Union de l’héritage ELTHA'],
 ['카빌라 군체','Kabila Hive','Enjambre Kabila','カビラ群体','卡比拉虫群','Kabila-Schwarm','Essaim Kabila'],
 ['야민 부족 연맹','Yamin Tribal Confederation','Confederación Tribal de Yamin','ヤミン部族連盟','亚敏部落联盟','Yamin-Stammesbund','Confédération tribale de Yamin'],
 ['테라 변경 공화국','Terran Frontier Republic','República de la Frontera Terrana','テラ辺境共和国','泰拉边境共和国','Terranische Grenzrepublik','République frontalière terrienne'],
 ['킹덤 선봉대','Kingdom Vanguard','Vanguardia de Kingdom','キングダム先鋒隊','金德姆先锋军','Kingdom-Vorhut','Avant-garde de Kingdom'],
 ['우마르 고왕국','Umar Old Kingdom','Antiguo Reino de Umar','ウマル古王国','乌马尔古王国','Altes Königreich Umar','Ancien Royaume d’Umar'],
 ['미르 용제국','Mir Dragon Empire','Imperio Dracónico de Mir','ミル竜帝国','米尔巨龙帝国','Drachenreich Mir','Empire draconique de Mir'],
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
 'Flotilla Jiphaeng':'Legión del Orden',
 'Flottille Jiphaeng':'Légion de l’Ordre',
} as Record<string,string>)[name]??name;
