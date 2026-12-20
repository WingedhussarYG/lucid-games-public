# -*- coding: utf-8 -*-
"""The wiki's own explanatory prose, in the seven site languages.

Game terms (names of civilisations, units, buildings, modes, maps, missions ...) are NOT here:
they come from the games' own translation catalogues through the data export.
Order of every tuple: ko, en, es, ja, zh, fr, de.
"""
LANGS = ['ko', 'en', 'es', 'ja', 'zh', 'fr', 'de']
LANG_NAMES = {'ko': '한국어', 'en': 'English (UK)', 'es': 'Español', 'ja': '日本語', 'zh': '简体中文', 'fr': 'Français', 'de': 'Deutsch'}
HTML_LANG = {'ko': 'ko', 'en': 'en-GB', 'es': 'es', 'ja': 'ja', 'zh': 'zh-Hans', 'fr': 'fr', 'de': 'de'}

TX = {}


def T(key, *v):
    assert len(v) == 7, key
    assert key not in TX, key
    TX[key] = v


# ---------------------------------------------------------------- chrome
T('site', '루시드 게임', 'Lucid Games', 'Lucid Games', 'Lucid Games', 'Lucid Games', 'Lucid Games', 'Lucid Games')
T('edition', '일반 공개판', 'Public edition', 'Edición pública', '一般公開版', '公开版', 'Édition publique', 'Öffentliche Ausgabe')
T('wiki', '공략 위키', 'Strategy wiki', 'Wiki de estrategia', '攻略ウィキ', '攻略维基', 'Wiki de stratégie', 'Strategie-Wiki')
T('home', '← 홈으로', '← Home', '← Inicio', '← ホームへ', '← 返回首页', '← Accueil', '← Startseite')
T('play', '게임 실행', 'Play the game', 'Jugar', 'ゲームをプレイ', '开始游戏', 'Jouer', 'Spielen')
T('language', '언어', 'Language', 'Idioma', '言語', '语言', 'Langue', 'Sprache')
T('contents', '목차', 'Contents', 'Contenido', '目次', '目录', 'Sommaire', 'Inhalt')
T('gsearch', '위키 전체 검색', 'Search the whole wiki', 'Buscar en todo el wiki', 'ウィキ全体を検索', '搜索整个维基', 'Rechercher dans tout le wiki', 'Im ganzen Wiki suchen')
T('pfilter', '이 페이지에서 찾기', 'Filter this page', 'Filtrar esta página', 'このページ内を絞り込み', '筛选本页', 'Filtrer cette page', 'Diese Seite filtern')
T('pcount', '{n} / {m}개 표시', 'showing {n} of {m}', '{n} de {m}', '{m}件中{n}件を表示', '显示 {n} / {m}', '{n} sur {m}', '{n} von {m}')
T('none', '찾는 내용이 없습니다.', 'Nothing matches.', 'Sin resultados.', '該当する項目がありません。', '没有匹配的内容。', 'Aucun résultat.', 'Keine Treffer.')
T('theme_auto', '화면: 자동', 'Theme: auto', 'Tema: auto', '配色: 自動', '主题：自动', 'Thème : auto', 'Design: Auto')
T('theme_light', '화면: 밝게', 'Theme: light', 'Tema: claro', '配色: ライト', '主题：浅色', 'Thème : clair', 'Design: Hell')
T('theme_dark', '화면: 어둡게', 'Theme: dark', 'Tema: oscuro', '配色: ダーク', '主题：深色', 'Thème : sombre', 'Design: Dunkel')
T('generated', '이 문서는 공개판 게임 데이터에서 자동으로 만들었습니다. 수치는 게임 코드가 실제로 쓰는 값입니다.',
  'These pages are generated from the public edition’s game data. The figures are the values the game code actually uses.',
  'Estas páginas se generan a partir de los datos del juego de la edición pública. Las cifras son los valores que usa el código del juego.',
  'このページは一般公開版のゲームデータから自動生成しています。数値はゲームのコードが実際に使う値です。',
  '本页由公开版游戏数据自动生成，数值即游戏代码实际使用的值。',
  'Ces pages sont générées à partir des données de jeu de l’édition publique. Les chiffres sont ceux que le code du jeu utilise réellement.',
  'Diese Seiten werden aus den Spieldaten der öffentlichen Ausgabe erzeugt. Die Zahlen sind die Werte, die der Spielcode tatsächlich verwendet.')
T('version', '게임 버전', 'Game version', 'Versión del juego', 'ゲームバージョン', '游戏版本', 'Version du jeu', 'Spielversion')
T('other_langs', '다른 언어', 'Other languages', 'Otros idiomas', '他の言語', '其他语言', 'Autres langues', 'Weitere Sprachen')
T('hub_lead', '루시드 게임 일반 공개판의 실시간 전략 게임 두 편을 다룹니다. 진영과 문명, 게임 모드, 캠페인, 유닛·건물·연구 자료를 게임 데이터 그대로 정리했습니다.',
  'A guide to the two real-time strategy games of the Lucid Games public edition: factions and civilisations, game modes, campaigns, and reference tables for units, buildings and research, taken straight from the game data.',
  'Guía de los dos juegos de estrategia en tiempo real de la edición pública de Lucid Games: facciones y civilizaciones, modos de juego, campañas y tablas de unidades, edificios e investigaciones, tomadas directamente de los datos del juego.',
  'Lucid Games 一般公開版のリアルタイムストラテジー2作品の攻略資料です。陣営と文明、ゲームモード、キャンペーン、ユニット・建物・研究のデータをゲームデータそのままにまとめました。',
  'Lucid Games 公开版两款即时战略游戏的攻略资料：阵营与文明、游戏模式、战役，以及直接取自游戏数据的单位、建筑、研究参考表。',
  'Guide des deux jeux de stratégie en temps réel de l’édition publique de Lucid Games : factions et civilisations, modes de jeu, campagnes et tableaux de référence des unités, bâtiments et recherches, tirés directement des données du jeu.',
  'Leitfaden zu den beiden Echtzeit-Strategiespielen der öffentlichen Ausgabe von Lucid Games: Fraktionen und Zivilisationen, Spielmodi, Kampagnen sowie Referenztabellen zu Einheiten, Gebäuden und Forschung, direkt aus den Spieldaten.')
T('sections', '문서', 'Pages', 'Páginas', 'ページ', '页面', 'Pages', 'Seiten')

# page names
T('p_overview', '개요와 기본', 'Overview and basics', 'Resumen y conceptos básicos', '概要と基本', '概览与基础', 'Présentation et bases', 'Überblick und Grundlagen')
T('p_civs', '문명', 'Civilisations', 'Civilizaciones', '文明', '文明', 'Civilisations', 'Zivilisationen')
T('p_civs_anc', '고대 문명', 'Ancient civilisations', 'Civilizaciones antiguas', '古代文明', '古代文明', 'Civilisations antiques', 'Antike Zivilisationen')
T('p_modes', '게임 모드와 설정', 'Game modes and setup', 'Modos de juego y configuración', 'ゲームモードと設定', '游戏模式与设置', 'Modes de jeu et réglages', 'Spielmodi und Einstellungen')
T('p_tactical', '전술 전투', 'Tactical combat', 'Combate táctico', '戦術戦闘', '战术战斗', 'Combat tactique', 'Taktisches Gefecht')
T('p_campaigns', '캠페인', 'Campaigns', 'Campañas', 'キャンペーン', '战役', 'Campagnes', 'Kampagnen')
T('p_ref', '자료실', 'Reference', 'Referencia', 'データ集', '资料库', 'Référence', 'Referenz')
T('p_factions', '진영', 'Factions', 'Facciones', '陣営', '阵营', 'Factions', 'Fraktionen')
T('p_conquest', '캠페인과 도시 경영', 'Campaign and city management', 'Campaña y gestión de ciudades', 'キャンペーンと都市経営', '战役与城市经营', 'Campagne et gestion des villes', 'Kampagne und Stadtverwaltung')

# generic labels
T('name', '이름', 'Name', 'Nombre', '名前', '名称', 'Nom', 'Name')
T('kind', '분류', 'Type', 'Tipo', '分類', '类别', 'Type', 'Typ')
T('cost', '비용', 'Cost', 'Coste', 'コスト', '费用', 'Coût', 'Kosten')
T('time', '시간(초)', 'Time (s)', 'Tiempo (s)', '時間(秒)', '时间(秒)', 'Temps (s)', 'Zeit (s)')
T('hp', '체력', 'HP', 'PV', '体力', '生命', 'PV', 'LP')
T('atk', '공격', 'Attack', 'Ataque', '攻撃', '攻击', 'Attaque', 'Angriff')
T('armor', '방어(근/원)', 'Armour (melee/ranged)', 'Armadura (c. a c./dist.)', '防御(近/遠)', '防御(近/远)', 'Armure (mêlée/dist.)', 'Rüstung (Nah/Fern)')
T('range', '사거리', 'Range', 'Alcance', '射程', '射程', 'Portée', 'Reichweite')
T('speed', '속도', 'Speed', 'Velocidad', '速度', '速度', 'Vitesse', 'Tempo')
T('reload', '공격 간격(초)', 'Reload (s)', 'Recarga (s)', '攻撃間隔(秒)', '攻击间隔(秒)', 'Recharge (s)', 'Nachladen (s)')
T('los', '시야', 'Sight', 'Visión', '視界', '视野', 'Vue', 'Sicht')
T('built_at', '생산 건물', 'Produced at', 'Se produce en', '生産施設', '生产建筑', 'Produit à', 'Produziert in')
T('age', '시대', 'Age', 'Edad', '時代', '时代', 'Âge', 'Zeitalter')
T('level', '기술 레벨', 'Tech level', 'Nivel tecnológico', '技術レベル', '科技等级', 'Niveau technologique', 'Technologiestufe')
T('effect', '효과', 'Effect', 'Efecto', '効果', '效果', 'Effet', 'Wirkung')
T('requires', '선행 조건', 'Requires', 'Requiere', '前提', '前置条件', 'Prérequis', 'Voraussetzung')
T('size', '크기(칸)', 'Size (tiles)', 'Tamaño (casillas)', '大きさ(マス)', '占地(格)', 'Taille (cases)', 'Größe (Felder)')
T('pop', '인구', 'Population', 'Población', '人口', '人口', 'Population', 'Bevölkerung')
T('desc', '설명', 'Description', 'Descripción', '説明', '说明', 'Description', 'Beschreibung')
T('map', '지도', 'Map', 'Mapa', 'マップ', '地图', 'Carte', 'Karte')
T('category', '종류', 'Category', 'Categoría', '種類', '种类', 'Catégorie', 'Kategorie')
T('notes', '비고', 'Notes', 'Notas', '備考', '备注', 'Notes', 'Hinweise')
T('value', '값', 'Value', 'Valor', '値', '数值', 'Valeur', 'Wert')
T('option', '항목', 'Option', 'Opción', '項目', '选项', 'Option', 'Option')
T('choices', '선택지', 'Choices', 'Opciones', '選択肢', '可选值', 'Choix', 'Auswahl')
T('yes', '예', 'yes', 'sí', 'あり', '是', 'oui', 'ja')
T('none_', '없음', 'none', 'ninguno', 'なし', '无', 'aucun', 'keine')
T('upgrade', '단계 연구 비용', 'Upgrade cost', 'Coste de mejora', 'アップグレード費用', '升级费用', 'Coût d’amélioration', 'Aufwertungskosten')
T('drop', '자원 하차', 'Drop-off', 'Entrega de recursos', '資源の納入', '资源存放', 'Dépôt de ressources', 'Rohstoffabgabe')
T('garrison', '주둔', 'Garrison', 'Guarnición', '駐留', '驻扎', 'Garnison', 'Garnison')
T('count', '수', 'Count', 'Cantidad', '数', '数量', 'Nombre', 'Anzahl')
T('seconds', '{n}초', '{n} s', '{n} s', '{n}秒', '{n}秒', '{n} s', '{n} s')
T('minutes', '{n}분', '{n} min', '{n} min', '{n}分', '{n}分钟', '{n} min', '{n} Min.')
T('free', '무료', 'free', 'gratis', '無料', '免费', 'gratuit', 'kostenlos')
T('from_age', '{age}부터', 'from {age}', 'desde {age}', '{age}から', '自{age}起', 'à partir de {age}', 'ab {age}')
T('see_ref', '전체 수치는 자료실에서 볼 수 있습니다.', 'Full figures are in the reference.', 'Las cifras completas están en la referencia.', 'すべての数値はデータ集にあります。', '完整数值见资料库。', 'Tous les chiffres figurent dans la référence.', 'Alle Zahlen stehen in der Referenz.')
T('game_text', '게임 안 설명', 'In-game description', 'Descripción del juego', 'ゲーム内の説明', '游戏内说明', 'Description en jeu', 'Beschreibung im Spiel')
T('as_coded', '코드에 구현된 규칙', 'Rules as implemented', 'Reglas tal como están implementadas', '実装されているルール', '实际实现的规则', 'Règles telles qu’implémentées', 'Regeln laut Implementierung')

# unit categories (the data's "cat" field)
T('cat_infantry', '보병', 'Infantry', 'Infantería', '歩兵', '步兵', 'Infanterie', 'Infanterie')
T('cat_archer', '궁병', 'Archer', 'Arquero', '弓兵', '弓兵', 'Archer', 'Bogenschütze')
T('cat_gunner', '화약 보병', 'Gunner', 'Arcabucero', '火器兵', '火器兵', 'Arquebusier', 'Schütze')
T('cat_cavalry', '기병', 'Cavalry', 'Caballería', '騎兵', '骑兵', 'Cavalerie', 'Kavallerie')
T('cat_horsearcher', '기마 궁병', 'Mounted archer', 'Arquero a caballo', '弓騎兵', '弓骑兵', 'Archer monté', 'Berittener Schütze')
T('cat_elephant', '코끼리', 'Elephant', 'Elefante', '象兵', '象兵', 'Éléphant', 'Elefant')
T('cat_camel', '낙타', 'Camel', 'Camello', 'ラクダ兵', '骆驼兵', 'Chamelier', 'Kamel')
T('cat_siege', '공성', 'Siege', 'Asedio', '攻城', '攻城', 'Siège', 'Belagerung')
T('cat_ship', '선박', 'Ship', 'Barco', '艦船', '船只', 'Navire', 'Schiff')
T('cat_monk', '성직·술사', 'Cleric / caster', 'Clérigo / hechicero', '聖職・術者', '神职／术士', 'Clerc / lanceur', 'Kleriker / Zauberer')
T('cat_villager', '일꾼', 'Worker', 'Trabajador', '労働者', '工人', 'Ouvrier', 'Arbeiter')
T('cat_herdable', '가축', 'Livestock', 'Ganado', '家畜', '牲畜', 'Bétail', 'Vieh')
T('cat_other', '기타', 'Other', 'Otro', 'その他', '其他', 'Autre', 'Sonstige')
T('cat_vehicle', '차량·기갑', 'Vehicle', 'Vehículo', '車両・機甲', '载具', 'Véhicule', 'Fahrzeug')
T('cat_air', '공중', 'Air', 'Aéreo', '航空', '空中', 'Aérien', 'Luft')
T('cat_medic', '의무', 'Medic', 'Médico', '衛生', '医疗', 'Soignant', 'Sanitäter')

# ---------------------------------------------------------------- World of Realms: overview
T('wor_lead', '역사 속 문명을 이끄는 실시간 전략 게임입니다. 주민으로 자원을 모아 시대를 올리고, 군대를 길러 상대를 무너뜨립니다.',
  'A real-time strategy game of historical civilisations: gather resources with villagers, advance through the ages and raise an army to bring your rivals down.',
  'Un juego de estrategia en tiempo real de civilizaciones históricas: recoge recursos con aldeanos, avanza de edad y forma un ejército para derrotar a tus rivales.',
  '歴史上の文明を率いるリアルタイムストラテジーです。住民で資源を集めて時代を進め、軍を育てて相手を打ち破ります。',
  '带领历史文明的即时战略游戏：用村民采集资源、推进时代，训练军队击败对手。',
  'Un jeu de stratégie en temps réel de civilisations historiques : récoltez des ressources avec vos villageois, changez d’âge et levez une armée pour abattre vos rivaux.',
  'Ein Echtzeit-Strategiespiel historischer Zivilisationen: Mit Dorfbewohnern Rohstoffe sammeln, durch die Zeitalter aufsteigen und mit einer Armee die Rivalen bezwingen.')
T('at_a_glance', '한눈에 보기', 'At a glance', 'De un vistazo', 'ひと目でわかる', '速览', 'En bref', 'Auf einen Blick')
T('n_civs', '문명', 'Civilisations', 'Civilizaciones', '文明', '文明', 'Civilisations', 'Zivilisationen')
T('n_civs_v', '{n}개 (일반 게임 {a} · 고대 전용 {b})', '{n} ({a} in standard games · {b} ancient-only)', '{n} ({a} en partidas estándar · {b} solo antiguas)', '{n}(通常ゲーム {a} · 古代専用 {b})', '{n}（普通对局 {a} · 仅古代 {b}）', '{n} ({a} en partie standard · {b} uniquement antiques)', '{n} ({a} im Standardspiel · {b} nur Antike)')
T('n_units', '생산 계열에 나오는 유닛', 'Units in the production rosters', 'Unidades en las líneas de producción', '生産系列に登場するユニット', '生产序列中的单位', 'Unités des lignes de production', 'Einheiten in den Produktionslinien')
T('n_modes', '스커미시 모드', 'Skirmish modes', 'Modos de escaramuza', 'スカーミッシュモード', '遭遇战模式', 'Modes d’escarmouche', 'Gefechtsmodi')
T('n_camps', '캠페인', 'Campaigns', 'Campañas', 'キャンペーン', '战役', 'Campagnes', 'Kampagnen')
T('n_camps_v', '{n}개 · 임무 {m}개', '{n} · {m} missions', '{n} · {m} misiones', '{n} · ミッション {m}', '{n} 个 · {m} 个任务', '{n} · {m} missions', '{n} · {m} Missionen')
T('n_maps', '스커미시 지도', 'Skirmish maps', 'Mapas de escaramuza', 'スカーミッシュマップ', '遭遇战地图', 'Cartes d’escarmouche', 'Gefechtskarten')
T('resources', '자원', 'Resources', 'Recursos', '資源', '资源', 'Ressources', 'Rohstoffe')
T('res_note', '자원은 네 가지입니다. 일꾼이 모은 자원은 아래 건물에 내려놓아야 쌓입니다.',
  'There are four resources. What workers gather counts only once it is dropped off at one of the buildings below.',
  'Hay cuatro recursos. Lo que recogen los trabajadores solo cuenta al entregarlo en uno de los edificios siguientes.',
  '資源は4種類です。労働者が集めた資源は、下の建物に納めて初めて加算されます。',
  '资源共四种。工人采集的资源须送到下列建筑才会入账。',
  'Il y a quatre ressources. Ce que récoltent les ouvriers n’est compté qu’une fois déposé dans l’un des bâtiments ci-dessous.',
  'Es gibt vier Rohstoffe. Gesammeltes zählt erst, wenn Arbeiter es an einem der folgenden Gebäude abliefern.')
T('ages', '시대', 'Ages', 'Edades', '時代', '时代', 'Âges', 'Zeitalter')
T('ages_note', '시대를 올리면 새 건물과 병종 단계가 열립니다. 고대 문명은 같은 네 단계를 다른 이름으로 부릅니다.',
  'Advancing an age unlocks new buildings and unit tiers. Ancient civilisations use the same four steps under different names.',
  'Avanzar de edad desbloquea nuevos edificios y niveles de unidades. Las civilizaciones antiguas usan los mismos cuatro pasos con otros nombres.',
  '時代を進めると新しい建物と兵種の段階が解禁されます。古代文明は同じ4段階を別の名前で呼びます。',
  '提升时代可解锁新建筑和兵种阶段。古代文明使用相同的四个阶段，只是名称不同。',
  'Changer d’âge débloque de nouveaux bâtiments et paliers d’unités. Les civilisations antiques suivent les quatre mêmes étapes sous d’autres noms.',
  'Ein neues Zeitalter schaltet weitere Gebäude und Einheitenstufen frei. Antike Zivilisationen nutzen dieselben vier Stufen unter anderen Namen.')
T('age_general', '일반 문명', 'Standard civilisations', 'Civilizaciones estándar', '通常の文明', '普通文明', 'Civilisations standard', 'Standard-Zivilisationen')
T('age_ancient', '고대 문명', 'Ancient civilisations', 'Civilizaciones antiguas', '古代文明', '古代文明', 'Civilisations antiques', 'Antike Zivilisationen')
T('age_cost', '올리는 비용', 'Cost to advance', 'Coste para avanzar', '進化コスト', '升级费用', 'Coût du passage', 'Kosten des Aufstiegs')
T('start', '시작', 'start', 'inicio', '開始時', '初始', 'départ', 'Start')
T('controls', '조작과 기본 개념', 'Controls and core concepts', 'Controles y conceptos básicos', '操作と基本概念', '操作与基本概念', 'Commandes et notions de base', 'Steuerung und Grundbegriffe')
T('cheats', '치트 코드', 'Cheat codes', 'Códigos de trucos', 'チートコード', '作弊码', 'Codes de triche', 'Cheatcodes')
T('cheats_note', '싱글 플레이에서 쓰는 치트입니다. 게임 중 Enter로 채팅창을 열고 코드를 입력합니다. 아래 설명은 게임 도움말과 같습니다.',
  'Cheats for single-player games. During a game press Enter to open the chat box and type the code. The descriptions below match the in-game help.',
  'Trucos para partidas de un jugador. Durante la partida pulsa Intro para abrir el chat y escribe el código. Las descripciones coinciden con la ayuda del juego.',
  'シングルプレイ用のチートです。ゲーム中に Enter でチャット欄を開き、コードを入力します。説明はゲーム内ヘルプと同じです。',
  '单人游戏使用的作弊码。游戏中按 Enter 打开聊天框并输入代码。下面的说明与游戏内帮助一致。',
  'Codes de triche pour les parties en solo. En jeu, appuyez sur Entrée pour ouvrir la discussion et tapez le code. Les descriptions reprennent l’aide du jeu.',
  'Cheats für Einzelspielerpartien. Im Spiel mit Enter das Chatfeld öffnen und den Code eingeben. Die Beschreibungen entsprechen der Hilfe im Spiel.')
T('cheat_code', '코드', 'Code', 'Código', 'コード', '代码', 'Code', 'Code')
T('controls_note', '아래는 게임의 도움말 화면에 실린 내용입니다.', 'The list below is the game’s own help screen.', 'La lista siguiente es la pantalla de ayuda del propio juego.', '以下はゲーム内ヘルプ画面の内容です。', '以下为游戏内帮助界面的内容。', 'La liste ci-dessous reprend l’écran d’aide du jeu.', 'Die folgende Liste stammt vom Hilfebildschirm des Spiels.')
T('research', '연구', 'Research', 'Investigación', '研究', '研究', 'Recherche', 'Forschung')
T('studies_note', '연구는 다섯 분야로 나뉩니다. 공통 분야는 모든 문명이 연구하고, 문명마다 주 분야 하나(3단계까지)와 부 분야 하나(2단계까지)가 더 열립니다. 분야 이름은 이 위키가 붙인 것이고, 연구 이름과 효과는 게임 데이터입니다.',
  'Research falls into five fields. Every civilisation has the common field, plus one primary field (all three steps) and one secondary field (first two steps). The field names are this wiki’s own labels; study names and effects are game data.',
  'La investigación se divide en cinco campos. Todas las civilizaciones tienen el campo común, además de un campo principal (los tres pasos) y uno secundario (los dos primeros). Los nombres de los campos son etiquetas de este wiki; los nombres y efectos de los estudios son datos del juego.',
  '研究は5分野に分かれます。共通分野は全文明が研究でき、文明ごとに主分野1つ(3段階まで)と副分野1つ(2段階まで)が加わります。分野名はこのウィキが付けたもので、研究名と効果はゲームデータです。',
  '研究分为五个领域。所有文明都可研究通用领域，此外每个文明还有一个主领域（三级全开）和一个副领域（前两级）。领域名称为本维基所起，研究名称与效果取自游戏数据。',
  'La recherche se répartit en cinq domaines. Chaque civilisation dispose du domaine commun, d’un domaine principal (les trois étapes) et d’un domaine secondaire (les deux premières). Les noms de domaine sont ceux de ce wiki ; les noms et effets des études viennent des données du jeu.',
  'Die Forschung gliedert sich in fünf Felder. Jede Zivilisation hat das gemeinsame Feld, dazu ein Hauptfeld (alle drei Stufen) und ein Nebenfeld (die ersten zwei). Die Feldnamen stammen von diesem Wiki; Namen und Wirkungen der Studien sind Spieldaten.')
T('field', '분야', 'Field', 'Campo', '分野', '领域', 'Domaine', 'Feld')
T('field0', '공통', 'Common', 'Común', '共通', '通用', 'Commun', 'Gemeinsam')
T('field1', '농경·치수', 'Farming and waterworks', 'Agricultura y obras hidráulicas', '農耕・治水', '农耕与水利', 'Agriculture et hydraulique', 'Ackerbau und Wasserbau')
T('field2', '성곽·수비', 'Fortification and garrison', 'Fortificación y guarnición', '城郭・守備', '城防与守备', 'Fortification et garnison', 'Befestigung und Garnison')
T('field3', '교역·수운', 'Trade and shipping', 'Comercio y navegación', '交易・水運', '贸易与水运', 'Commerce et navigation', 'Handel und Schifffahrt')
T('field4', '보급·행군', 'Supply and march', 'Suministro y marcha', '補給・行軍', '补给与行军', 'Ravitaillement et marche', 'Nachschub und Marsch')
T('step', '단계', 'Step', 'Paso', '段階', '阶段', 'Étape', 'Stufe')
T('civ_count', '문명 수(주/부)', 'Civilisations (primary/secondary)', 'Civilizaciones (principal/secundario)', '文明数(主/副)', '文明数(主/副)', 'Civilisations (principal/secondaire)', 'Zivilisationen (Haupt/Neben)')
T('other_research', '그 밖의 연구', 'Other research', 'Otras investigaciones', 'その他の研究', '其他研究', 'Autres recherches', 'Weitere Forschung')
T('commanders', '지휘관', 'Commanders', 'Comandantes', '指揮官', '指挥官', 'Commandants', 'Kommandanten')
T('commanders_note', '모든 문명은 {castle}에서 지휘관을 생산합니다({age}부터, {cost}, {time}초). 지휘관은 한 번에 한 명만 둘 수 있습니다. 캠페인에 해상 지휘관이 있는 문명({n}개)은 {dock}에서 제독도 생산합니다.',
  'Every civilisation trains its commander at the {castle} (from {age}; {cost}; {time} s). Only one commander can be fielded at a time. Civilisations with a naval leader in their campaign ({n}) also train an admiral at the {dock}.',
  'Cada civilización entrena a su comandante en {castle} (desde {age}; {cost}; {time} s). Solo puede haber un comandante a la vez. Las civilizaciones con un jefe naval en su campaña ({n}) entrenan además un almirante en {dock}.',
  'すべての文明は{castle}で指揮官を生産します({age}から、{cost}、{time}秒)。指揮官は同時に1人だけです。キャンペーンに海上の指揮官がいる文明({n})は{dock}で提督も生産できます。',
  '所有文明都在{castle}训练指挥官（自{age}起，{cost}，{time}秒）。同一时间只能拥有一名指挥官。战役中有海上将领的文明（{n}个）还可在{dock}训练海军将领。',
  'Chaque civilisation forme son commandant à : {castle} (à partir de {age} ; {cost} ; {time} s). Un seul commandant à la fois. Les civilisations ayant un chef naval dans leur campagne ({n}) forment aussi un amiral à : {dock}.',
  'Jede Zivilisation bildet ihren Kommandanten hier aus: {castle} (ab {age}; {cost}; {time} s). Es kann nur ein Kommandant gleichzeitig im Feld stehen. Zivilisationen mit einem Seeführer in ihrer Kampagne ({n}) bilden zusätzlich einen Admiral aus: {dock}.')
T('more_pages', '이어서 읽기', 'Continue reading', 'Seguir leyendo', '続けて読む', '继续阅读', 'Pour aller plus loin', 'Weiterlesen')

# ---------------------------------------------------------------- civilisations
T('civs_lead', '문명마다 강점, 개인 보너스 두 가지, 팀 보너스 하나, 고유 유닛, 지휘관, 대기념물이 다릅니다. 아래 수치와 생산 계열은 게임이 실제로 쓰는 표에서 뽑았습니다.',
  'Each civilisation has its own strengths, two personal bonuses, one team bonus, unique units, a commander and a wonder. The figures and production lines below come from the tables the game actually uses.',
  'Cada civilización tiene sus puntos fuertes, dos bonificaciones propias, una de equipo, unidades únicas, un comandante y una maravilla. Las cifras y líneas de producción proceden de las tablas que usa el juego.',
  '文明ごとに強み、個別ボーナス2つ、チームボーナス1つ、固有ユニット、指揮官、大記念建造物が異なります。以下の数値と生産系列はゲームが実際に使う表から取り出したものです。',
  '每个文明都有各自的强项、两项个人加成、一项团队加成、特色单位、指挥官和大型纪念建筑。以下数值与生产序列取自游戏实际使用的数据表。',
  'Chaque civilisation a ses points forts, deux bonus personnels, un bonus d’équipe, des unités uniques, un commandant et une merveille. Les chiffres et lignes de production ci-dessous proviennent des tables réellement utilisées par le jeu.',
  'Jede Zivilisation hat eigene Stärken, zwei persönliche Boni, einen Teambonus, einzigartige Einheiten, einen Kommandanten und ein Wunder. Zahlen und Produktionslinien stammen aus den Tabellen, die das Spiel tatsächlich nutzt.')
T('civs_pool_general', '일반 게임에서 고를 수 있는 문명 {n}개입니다.', 'The {n} civilisations available in standard games.', 'Las {n} civilizaciones disponibles en partidas estándar.', '通常ゲームで選べる文明 {n} です。', '普通对局中可选的 {n} 个文明。', 'Les {n} civilisations disponibles en partie standard.', 'Die {n} Zivilisationen des Standardspiels.')
T('civs_pool_ancient', '설정에서 문명 묶음을 고대 문명으로 바꾸면 고를 수 있는 문명 {n}개입니다. 시대 이름이 다르고 화약 병종이 없습니다.',
  'The {n} civilisations available when the civilisation set is switched to ancient. They use different age names and have no gunpowder units.',
  'Las {n} civilizaciones disponibles al cambiar el conjunto de civilizaciones a antiguas. Usan otros nombres de edad y no tienen unidades de pólvora.',
  '設定で文明セットを古代文明に切り替えると選べる文明 {n} です。時代名が異なり、火薬兵種はありません。',
  '将文明组切换为古代文明后可选的 {n} 个文明。时代名称不同，且没有火药兵种。',
  'Les {n} civilisations disponibles quand l’ensemble de civilisations est réglé sur « antiques ». Elles ont d’autres noms d’âges et aucune unité à poudre.',
  'Die {n} Zivilisationen, die zur Wahl stehen, wenn der Zivilisationssatz auf „antik“ gestellt ist. Sie haben andere Zeitalternamen und keine Schießpulvereinheiten.')
T('bonuses', '문명 보너스', 'Civilisation bonuses', 'Bonificaciones de civilización', '文明ボーナス', '文明加成', 'Bonus de civilisation', 'Zivilisationsboni')
T('team_bonus', '팀 보너스', 'Team bonus', 'Bonificación de equipo', 'チームボーナス', '团队加成', 'Bonus d’équipe', 'Teambonus')
T('wonder', '대기념물', 'Wonder', 'Maravilla', '大記念建造物', '大型纪念建筑', 'Merveille', 'Wunder')
T('wor_no_ancient', '고대전 사용 불가', 'Unavailable in ancient battles', 'No disponible en batallas antiguas',
  '古代戦では使用不可', '古代战役中不可用', 'Indisponible dans les batailles antiques', 'In antiken Schlachten nicht verfügbar')
T('wor_no_roster', '연구 가능한 문명 없음', 'No civilisation can research this', 'Ninguna civilización puede investigarla',
  '研究できる文明なし', '没有文明可研究', 'Aucune civilisation ne peut effectuer cette recherche', 'Keine Zivilisation kann dies erforschen')
T('wor_gaema_lance', '기수는 화약통이 없는 장창으로 찌릅니다.', 'The rider thrusts with a long lance without a powder tube.',
  'El jinete ataca con una lanza larga sin tubo de pólvora.', '騎手は火薬筒の付いていない長槍で突きます。', '骑手使用不带火药筒的长矛刺击。',
  'Le cavalier frappe avec une longue lance sans tube à poudre.', 'Der Reiter stößt mit einer langen Lanze ohne Pulverrohr zu.')
T('uu', '고유 유닛', 'Unique units', 'Unidades únicas', '固有ユニット', '特色单位', 'Unités uniques', 'Einzigartige Einheiten')
T('ut', '고유 기술', 'Unique technologies', 'Tecnologías únicas', '固有技術', '特色科技', 'Technologies uniques', 'Einzigartige Technologien')
T('commander', '지휘관', 'Commander', 'Comandante', '指揮官', '指挥官', 'Commandant', 'Kommandant')
T('admiral', '제독', 'Admiral', 'Almirante', '提督', '海军将领', 'Amiral', 'Admiral')
T('fields', '연구 분야', 'Research fields', 'Campos de investigación', '研究分野', '研究领域', 'Domaines de recherche', 'Forschungsfelder')
T('fields_v', '주: {a} · 부: {b}', 'primary: {a} · secondary: {b}', 'principal: {a} · secundario: {b}', '主: {a} · 副: {b}', '主：{a} · 副：{b}', 'principal : {a} · secondaire : {b}', 'Haupt: {a} · Neben: {b}')
T('unique_blds', '고유 건물', 'Unique buildings', 'Edificios únicos', '固有建物', '特色建筑', 'Bâtiments uniques', 'Einzigartige Gebäude')
T('replaces', '{a} 대신', 'replaces {a}', 'sustituye a {a}', '{a}の代わり', '取代{a}', 'remplace {a}', 'ersetzt {a}')
T('roster', '생산 계열', 'Production lines', 'Líneas de producción', '生産系列', '生产序列', 'Lignes de production', 'Produktionslinien')
T('roster_note', '화살표는 같은 계열의 다음 단계입니다. 괄호 안은 그 단계가 열리는 시대입니다.',
  'Arrows lead to the next tier of the same line; the age that unlocks each tier is in brackets.',
  'Las flechas llevan al siguiente nivel de la misma línea; entre paréntesis, la edad que lo desbloquea.',
  '矢印は同じ系列の次の段階です。括弧内はその段階が解禁される時代です。',
  '箭头指向同一序列的下一阶段，括号内为解锁该阶段的时代。',
  'Les flèches mènent au palier suivant de la même ligne ; l’âge qui le débloque est entre parenthèses.',
  'Pfeile führen zur nächsten Stufe derselben Linie; in Klammern steht das freischaltende Zeitalter.')
T('howto', '운영 메모', 'How to play', 'Cómo jugar', '運用メモ', '打法要点', 'Comment jouer', 'Spielhinweise')
T('howto_note', '아래 메모는 보너스와 생산 계열 데이터를 기계적으로 견준 결과이며, 대전 시뮬레이션에 근거한 평가는 아닙니다.',
  'These notes are a mechanical comparison of bonus and roster data, not an assessment based on simulated matches.',
  'Estas notas son una comparación mecánica de los datos de bonificaciones y líneas, no una valoración basada en partidas simuladas.',
  '以下のメモはボーナスと生産系列のデータを機械的に比べた結果で、対戦シミュレーションに基づく評価ではありません。',
  '以下要点是对加成与生产序列数据的机械比较，并非基于模拟对局的评价。',
  'Ces notes résultent d’une comparaison mécanique des bonus et des lignes de production, et non d’une évaluation fondée sur des parties simulées.',
  'Diese Hinweise sind ein mechanischer Vergleich der Bonus- und Liniendaten, keine Bewertung auf Grundlage simulierter Partien.')
T('h_mil', '군사 보너스: {x}. 이 병종을 주력으로 삼을 때 보너스가 온전히 적용됩니다.',
  'Military bonuses: {x}. Build your army around these unit types to get their full value.',
  'Bonificaciones militares: {x}. Basa tu ejército en estos tipos de unidad para aprovecharlas del todo.',
  '軍事ボーナス: {x}。この兵種を主力にするとボーナスを最大限に活かせます。',
  '军事加成：{x}。以这些兵种为主力才能充分发挥加成。',
  'Bonus militaires : {x}. Bâtissez votre armée autour de ces types d’unités pour en tirer tout le bénéfice.',
  'Militärboni: {x}. Wer die Armee um diese Einheitentypen aufbaut, nutzt sie voll aus.')
T('h_eco', '경제·운영 보너스: {x}.', 'Economy and support bonuses: {x}.', 'Bonificaciones económicas y de apoyo: {x}.', '経済・運営ボーナス: {x}。', '经济与运营加成：{x}。', 'Bonus d’économie et de soutien : {x}.', 'Wirtschafts- und Unterstützungsboni: {x}.')
T('h_full', '최종 단계까지 올릴 수 있는 계열({n}개): {x}.', 'Lines that reach their final tier ({n}): {x}.', 'Líneas que llegan a su último nivel ({n}): {x}.', '最終段階まで上げられる系列({n}): {x}。', '可升到最终阶段的序列（{n}条）：{x}。', 'Lignes atteignant leur dernier palier ({n}) : {x}.', 'Linien bis zur letzten Stufe ({n}): {x}.')
T('h_short', '같은 묶음의 문명 대부분보다 일찍 멈추는 계열(도달 단계/최대 단계): {x}.', 'Lines that stop earlier than in most civilisations of its set (tiers reached/maximum): {x}.', 'Líneas que se detienen antes que en la mayoría de civilizaciones de su conjunto (niveles alcanzados/máximo): {x}.', '同じセットの多くの文明より早く止まる系列(到達段階/最大段階): {x}。', '比同组多数文明更早停止的序列（已达阶段/最高阶段）：{x}。', 'Lignes qui s’arrêtent plus tôt que dans la plupart des civilisations de son ensemble (paliers atteints/maximum) : {x}.', 'Linien, die früher enden als bei den meisten Zivilisationen der Gruppe (erreichte Stufen/Maximum): {x}.')
T('h_missing', '다른 문명 대부분이 쓰지만 이 문명에는 없는 계열: {x}.', 'Lines most other civilisations have but this one lacks: {x}.', 'Líneas que tienen la mayoría de civilizaciones y esta no: {x}.', '他の文明の多くが持つがこの文明にない系列: {x}。', '多数文明拥有而本文明缺少的序列：{x}。', 'Lignes que la plupart des autres civilisations ont mais pas celle-ci : {x}.', 'Linien, die die meisten anderen Zivilisationen haben, diese aber nicht: {x}.')
T('h_uu', '고유 유닛 생산: {x}.', 'Unique unit production: {x}.', 'Producción de unidades únicas: {x}.', '固有ユニットの生産: {x}。', '特色单位生产：{x}。', 'Production des unités uniques : {x}.', 'Produktion der einzigartigen Einheiten: {x}.')
T('h_navy_many', '해상 계열이 {n}개로 많은 편입니다(같은 묶음 중앙값 {m}). 물 지도에서 선택지가 넓습니다.',
  'A broad navy: {n} naval lines (median of its set: {m}). Plenty of options on water maps.',
  'Marina amplia: {n} líneas navales (mediana de su conjunto: {m}). Muchas opciones en mapas de agua.',
  '海上系列が {n} と多めです(同じセットの中央値 {m})。水マップで選択肢が広がります。',
  '海军序列较多，共 {n} 条（同组中位数 {m}），在水域地图上选择更丰富。',
  'Marine étoffée : {n} lignes navales (médiane de son ensemble : {m}). Beaucoup d’options sur les cartes maritimes.',
  'Breite Flotte: {n} Schiffslinien (Median der Gruppe: {m}). Viele Optionen auf Wasserkarten.')
T('h_navy_few', '해상 계열이 {n}개로 적은 편입니다(같은 묶음 중앙값 {m}). 물 지도에서는 선택지가 좁습니다.',
  'A thin navy: {n} naval lines (median of its set: {m}). Fewer options on water maps.',
  'Marina escasa: {n} líneas navales (mediana de su conjunto: {m}). Menos opciones en mapas de agua.',
  '海上系列が {n} と少なめです(同じセットの中央値 {m})。水マップでは選択肢が狭くなります。',
  '海军序列较少，仅 {n} 条（同组中位数 {m}），在水域地图上选择有限。',
  'Marine réduite : {n} lignes navales (médiane de son ensemble : {m}). Moins d’options sur les cartes maritimes.',
  'Schmale Flotte: {n} Schiffslinien (Median der Gruppe: {m}). Weniger Optionen auf Wasserkarten.')
T('h_gun', '화약 병종: {x}.', 'Gunpowder units: {x}.', 'Unidades de pólvora: {x}.', '火薬兵種: {x}。', '火药兵种：{x}。', 'Unités à poudre : {x}.', 'Schießpulvereinheiten: {x}.')
T('h_nogun', '화약 병종이 없습니다.', 'No gunpowder units.', 'Sin unidades de pólvora.', '火薬兵種はありません。', '没有火药兵种。', 'Aucune unité à poudre.', 'Keine Schießpulvereinheiten.')
T('h_start', '시작 조건이 다릅니다: {x}.', 'Different start: {x}.', 'Inicio distinto: {x}.', '開始条件が異なります: {x}。', '开局条件不同：{x}。', 'Départ différent : {x}.', 'Abweichender Start: {x}.')
T('h_start_vil', '주민 {n}명 추가, 시작 자원 {r} 감소', '{n} extra villagers, starting resources reduced by {r}', '{n} aldeanos más, recursos iniciales reducidos en {r}', '住民 {n} 人追加、初期資源 {r} 減少', '额外 {n} 名村民，初始资源减少 {r}', '{n} villageois supplémentaires, ressources de départ réduites de {r}', '{n} zusätzliche Dorfbewohner, Startrohstoffe um {r} verringert')

# ---------------------------------------------------------------- modes
T('modes_lead', '스커미시의 모든 모드와 설정 항목입니다. 모드마다 게임 안 설명을 먼저 싣고, 이어서 코드가 실제로 판정하는 규칙을 적었습니다.',
  'Every skirmish mode and setup option. For each mode the in-game description comes first, followed by the rules the code actually enforces.',
  'Todos los modos de escaramuza y opciones de configuración. Para cada modo aparece primero la descripción del juego y después las reglas que aplica realmente el código.',
  'スカーミッシュの全モードと設定項目です。モードごとにゲーム内の説明を載せ、続いてコードが実際に判定しているルールを記しました。',
  '遭遇战的全部模式与设置项。每个模式先列出游戏内说明，再写明代码实际判定的规则。',
  'Tous les modes d’escarmouche et les réglages. Pour chaque mode, la description du jeu d’abord, puis les règles réellement appliquées par le code.',
  'Alle Gefechtsmodi und Einstellungen. Zu jedem Modus steht zuerst die Beschreibung im Spiel, danach die Regeln, die der Code tatsächlich anwendet.')
T('modes', '게임 모드', 'Game modes', 'Modos de juego', 'ゲームモード', '游戏模式', 'Modes de jeu', 'Spielmodi')
T('setup', '게임 설정', 'Game setup', 'Configuración de partida', 'ゲーム設定', '对局设置', 'Réglages de partie', 'Spieleinstellungen')
T('common_rules', '모든 모드에 공통인 규칙', 'Rules common to all modes', 'Reglas comunes a todos los modos', '全モード共通のルール', '所有模式通用的规则', 'Règles communes à tous les modes', 'Regeln für alle Modi')
T('m_year', '게임 속 1년은 게임 시간 {s}초입니다. 아래의 "년"은 모두 이 단위입니다.',
  'One in-game year is {s} seconds of game time; every “year” below uses this unit.',
  'Un año del juego equivale a {s} segundos de tiempo de juego; todos los «años» siguientes usan esta unidad.',
  'ゲーム内の1年はゲーム時間 {s} 秒です。以下の「年」はすべてこの単位です。',
  '游戏中的 1 年为游戏时间 {s} 秒，下文的“年”均按此计算。',
  'Une année de jeu vaut {s} secondes de temps de jeu ; toutes les « années » ci-dessous utilisent cette unité.',
  'Ein Spieljahr entspricht {s} Sekunden Spielzeit; alle „Jahre“ unten nutzen diese Einheit.')
T('m_conquest', '정복: 적 팀을 모두 탈락시키면 승리합니다. 가축을 뺀 유닛과 경작지류를 뺀 건물이 하나도 남지 않은 플레이어는 탈락합니다.',
  'Conquest: you win when every enemy team is eliminated. A player is eliminated once they have no units (livestock excluded) and no buildings (fields excluded) left.',
  'Conquista: ganas cuando todos los equipos enemigos quedan eliminados. Un jugador queda eliminado cuando no le quedan unidades (sin contar el ganado) ni edificios (sin contar los campos).',
  '征服: 敵チームをすべて脱落させると勝利です。家畜を除くユニットと、畑類を除く建物が1つも残っていないプレイヤーは脱落します。',
  '征服：淘汰所有敌方队伍即获胜。除牲畜外没有任何单位、除农田类外没有任何建筑的玩家即被淘汰。',
  'Conquête : vous gagnez quand toutes les équipes ennemies sont éliminées. Un joueur est éliminé lorsqu’il ne lui reste aucune unité (hors bétail) ni aucun bâtiment (hors champs).',
  'Eroberung: Sieg, sobald alle gegnerischen Teams ausgeschieden sind. Ein Spieler scheidet aus, wenn er keine Einheiten (Vieh ausgenommen) und keine Gebäude (Felder ausgenommen) mehr besitzt.')
T('m_allies', '남은 플레이어가 모두 서로 동맹이면(게임 중 외교로 맺은 동맹 포함) 함께 승리합니다.',
  'If all surviving players are allied with one another (including alliances made through diplomacy during the game), they win together.',
  'Si todos los jugadores supervivientes son aliados entre sí (incluidas las alianzas pactadas durante la partida), ganan juntos.',
  '残ったプレイヤー全員が互いに同盟なら(ゲーム中の外交で結んだ同盟を含む)、共同で勝利します。',
  '若剩余玩家彼此全部结盟（包括对局中通过外交结成的同盟），则共同获胜。',
  'Si tous les joueurs survivants sont alliés entre eux (y compris par la diplomatie en cours de partie), ils gagnent ensemble.',
  'Sind alle verbliebenen Spieler miteinander verbündet (auch durch Diplomatie während der Partie), gewinnen sie gemeinsam.')
T('m_treaty', '휴전: 설정한 시간이 지날 때까지 컴퓨터는 공격대를 보내지 않습니다. 코드에서 사람 플레이어의 공격 명령 자체를 막지는 않습니다.',
  'Treaty: until the chosen time has passed, computer players send no attack waves. The code does not block a human player’s attack orders as such.',
  'Tregua: hasta que pase el tiempo elegido, la IA no envía oleadas de ataque. El código no bloquea como tal las órdenes de ataque del jugador humano.',
  '休戦: 設定した時間が過ぎるまでコンピューターは攻撃部隊を送りません。人間プレイヤーの攻撃命令そのものはコード上では止められません。',
  '休战：在设定时间结束前，电脑不会派出进攻部队。代码并未禁止人类玩家下达攻击命令。',
  'Trêve : jusqu’à la fin de la durée choisie, l’IA n’envoie aucune vague d’attaque. Le code ne bloque pas en soi les ordres d’attaque du joueur humain.',
  'Waffenruhe: Bis die gewählte Zeit abgelaufen ist, schickt der Computer keine Angriffswellen. Angriffsbefehle menschlicher Spieler sperrt der Code nicht.')
T('m_ai_wave', '난이도는 컴퓨터가 공격에 나서는 최소 병력 수를 바꿉니다: {x} (시대가 하나 오를 때마다 +2).',
  'Difficulty changes the army size at which a computer player attacks: {x} (+2 per age reached).',
  'La dificultad cambia el tamaño del ejército con el que ataca la IA: {x} (+2 por cada edad alcanzada).',
  '難易度によって、コンピューターが攻撃に出る最小兵力が変わります: {x}(時代が1つ進むごとに +2)。',
  '难度决定电脑发动进攻所需的最少兵力：{x}（每提升一个时代 +2）。',
  'La difficulté modifie la taille d’armée à partir de laquelle l’IA attaque : {x} (+2 par âge atteint).',
  'Der Schwierigkeitsgrad ändert die Truppenstärke, ab der der Computer angreift: {x} (+2 je erreichtem Zeitalter).')
T('m_random_wor', '추가 승리 조건이 없습니다. 스커미시에서 유물 보관 승리는 «{relic}» 모드, 대기념물 승리는 «{wonderrace}» 모드에만 있습니다. 대기념물을 {years}년 지키는 승리는 캠페인에만 적용됩니다.',
  'No extra victory condition. In skirmish, the relic victory exists only in “{relic}” and the wonder victory only in “{wonderrace}”. Holding a wonder for {years} years wins only in campaigns.',
  'Sin condición de victoria adicional. En escaramuza, la victoria por reliquias solo existe en «{relic}» y la de maravilla solo en «{wonderrace}». Conservar una maravilla {years} años solo da la victoria en campañas.',
  '追加の勝利条件はありません。スカーミッシュでは、聖遺物保管による勝利は「{relic}」、大記念建造物による勝利は「{wonderrace}」だけにあります。大記念建造物を {years} 年守る勝利はキャンペーンのみです。',
  '没有额外胜利条件。遭遇战中，圣物胜利只存在于“{relic}”模式，纪念建筑胜利只存在于“{wonderrace}”模式。守住纪念建筑 {years} 年获胜仅适用于战役。',
  'Aucune condition de victoire supplémentaire. En escarmouche, la victoire par reliques n’existe que dans « {relic} » et celle par merveille que dans « {wonderrace} ». Tenir une merveille {years} ans ne fait gagner qu’en campagne.',
  'Keine zusätzliche Siegbedingung. Im Gefecht gibt es den Reliktsieg nur in „{relic}“ und den Wundersieg nur in „{wonderrace}“. Ein Wunder {years} Jahre zu halten, bringt nur in Kampagnen den Sieg.')
T('m_random_cw', '추가 승리 조건이 없습니다. 유물 보관 승리는 «{relic}» 모드에만 있고, «{wonderrace}» 모드에서는 가장 먼저 기념물을 완성한 플레이어가 승리합니다.',
  'No extra victory condition. The relic victory exists only in “{relic}”; in “{wonderrace}” the first player to complete a monument wins.',
  'Sin condición de victoria adicional. La victoria por reliquias solo existe en «{relic}»; en «{wonderrace}» gana el primer jugador que complete un monumento.',
  '追加の勝利条件はありません。聖遺物保管による勝利は「{relic}」だけにあり、「{wonderrace}」では最初に記念碑を完成させたプレイヤーが勝利します。',
  '没有额外胜利条件。圣物胜利只存在于“{relic}”模式；在“{wonderrace}”模式中，最先建成纪念碑的玩家获胜。',
  'Aucune condition de victoire supplémentaire. La victoire par reliques n’existe que dans « {relic} » ; dans « {wonderrace} », le premier joueur à achever un monument l’emporte.',
  'Keine zusätzliche Siegbedingung. Den Reliktsieg gibt es nur in „{relic}“; in „{wonderrace}“ gewinnt, wer zuerst ein Monument fertigstellt.')
T('m_culture', '정복 승리에 더해, 완성한 {wonder} 건물을 {years}년(약 {sec}초) 동안 지키면 승리합니다. 건물을 잃으면 시계가 0으로 돌아갑니다.',
  'In addition to conquest, a completed {wonder} that stands for {years} years (about {sec} s) wins. Losing it resets the clock to zero.',
  'Además de la conquista, gana quien mantenga en pie un edificio {wonder} terminado durante {years} años (unos {sec} s). Si lo pierde, el reloj vuelve a cero.',
  '征服勝利に加え、完成した{wonder}を {years} 年(約 {sec} 秒)守り抜くと勝利します。失うと時計は 0 に戻ります。',
  '除征服外，建成的{wonder}保持 {years} 年（约 {sec} 秒）即获胜。建筑被毁则计时归零。',
  'En plus de la conquête, un bâtiment {wonder} achevé qui tient {years} ans (environ {sec} s) donne la victoire. Le perdre remet l’horloge à zéro.',
  'Zusätzlich zur Eroberung gewinnt, wessen fertiges Gebäude „{wonder}“ {years} Jahre (rund {sec} s) steht. Geht es verloren, beginnt die Uhr bei null.')
T('m_relicwin', '정복 승리에 더해, 한 팀이 지도의 유물을 모두 보관 건물에 넣고 {years}년(약 {sec}초)을 지키면 승리합니다. 보관 건물은 {mon}이며, 그 건물이 없는 진영은 {castle}, 그것도 없으면 {tc}입니다. 하나라도 잃으면 시계가 0으로 돌아갑니다.',
  'In addition to conquest, a team that keeps every relic on the map stored for {years} years (about {sec} s) wins. Relics are stored in the {mon}; factions without it use the {castle}, and failing that the {tc}. Losing any relic resets the clock.',
  'Además de la conquista, gana el equipo que guarde todas las reliquias del mapa durante {years} años (unos {sec} s). Las reliquias se guardan en {mon}; las facciones que no lo tienen usan {castle} y, si tampoco, {tc}. Perder una reliquia reinicia el reloj.',
  '征服勝利に加え、1チームがマップ上の聖遺物をすべて保管して {years} 年(約 {sec} 秒)守ると勝利します。保管先は{mon}、それを持たない陣営は{castle}、それもなければ{tc}です。1つでも失うと時計は 0 に戻ります。',
  '除征服外，一支队伍将地图上的全部圣物存放并守住 {years} 年（约 {sec} 秒）即获胜。圣物存放于{mon}；没有该建筑的阵营使用{castle}，再没有则使用{tc}。失去任一圣物计时归零。',
  'En plus de la conquête, l’équipe qui garde toutes les reliques de la carte pendant {years} ans (environ {sec} s) gagne. Les reliques se déposent ici : {mon} ; les factions qui n’en ont pas utilisent {castle}, ou à défaut {tc}. Perdre une relique remet l’horloge à zéro.',
  'Zusätzlich zur Eroberung gewinnt das Team, das alle Relikte der Karte {years} Jahre (rund {sec} s) verwahrt. Verwahrt wird hier: {mon}; Fraktionen ohne dieses Gebäude nutzen {castle}, ersatzweise {tc}. Geht ein Relikt verloren, beginnt die Uhr neu.')
T('m_regicide', '모든 플레이어가 왕 1기, {castle} 1채, 주민 4명을 추가로 받고 시작합니다. 왕이 죽으면 그 플레이어는 즉시 탈락합니다. 컴퓨터의 왕은 시작하자마자 {castle} 안에 들어갑니다.',
  'Every player starts with a king, one {castle} and four extra villagers. A player whose king dies is eliminated at once. Computer players garrison their king in the {castle} straight away.',
  'Cada jugador empieza con un rey, un edificio {castle} y cuatro aldeanos más. Quien pierde a su rey queda eliminado al instante. La IA guarnece a su rey en {castle} nada más empezar.',
  '全プレイヤーが王1体、{castle} 1つ、追加の住民4人を持って開始します。王が死ぬとそのプレイヤーは即座に脱落します。コンピューターの王は開始直後に{castle}へ入ります。',
  '所有玩家开局额外获得 1 名国王、1 座{castle}和 4 名村民。国王阵亡的玩家立即被淘汰。电脑的国王开局即进驻{castle}。',
  'Chaque joueur commence avec un roi, un bâtiment {castle} et quatre villageois supplémentaires. Le joueur dont le roi meurt est éliminé aussitôt. L’IA met son roi en garnison ({castle}) dès le départ.',
  'Jeder Spieler beginnt mit einem König, einem Gebäude „{castle}“ und vier zusätzlichen Dorfbewohnern. Stirbt der König, scheidet der Spieler sofort aus. Der Computer quartiert seinen König sofort ein ({castle}).')
T('m_deathmatch', '시작 자원은 {res}로 고정됩니다. "시작 자원" 설정은 적용되지 않습니다. 승리 조건은 정복입니다.',
  'Starting resources are fixed at {res}; the starting-resources option is ignored. Victory is by conquest.',
  'Los recursos iniciales son fijos: {res}; la opción de recursos iniciales se ignora. Se gana por conquista.',
  '初期資源は {res} に固定され、「初期資源」設定は無視されます。勝利条件は征服です。',
  '初始资源固定为 {res}，“初始资源”设置无效。胜利条件为征服。',
  'Les ressources de départ sont fixées à {res} ; l’option de ressources de départ est ignorée. La victoire s’obtient par conquête.',
  'Die Startrohstoffe stehen fest: {res}; die Einstellung „Startrohstoffe“ wird ignoriert. Gewonnen wird durch Eroberung.')
T('m_frontierwars', '모든 플레이어가 {age}에서 시작합니다. {lumber} 옆에 나무꾼 6명, {mining} 옆에 금 광부 3명, {mill} 옆에 채집꾼 3명, 일꾼이 붙은 {farm} 최대 5곳, {house} 4채, {barracks} 1채가 주어지고 자원은 {res}로 맞춰집니다.',
  'Everyone starts in {age} with 6 woodcutters at a {lumber}, 3 gold miners at a {mining}, 3 foragers at a {mill}, up to 5 staffed {farm} plots, 4 × {house} and 1 × {barracks}; resources are set to {res}.',
  'Todos empiezan en {age} con 6 leñadores junto a {lumber}, 3 mineros de oro junto a {mining}, 3 recolectores junto a {mill}, hasta 5 × {farm} con trabajadores, 4 × {house} y 1 × {barracks}; los recursos se fijan en {res}.',
  '全員が{age}で開始します。{lumber}のそばに木こり6人、{mining}のそばに金鉱夫3人、{mill}のそばに採集者3人、働き手つきの{farm}最大5か所、{house} 4軒、{barracks} 1棟が与えられ、資源は {res} になります。',
  '所有玩家从{age}开始：{lumber}旁 6 名伐木工，{mining}旁 3 名金矿工，{mill}旁 3 名采集者，最多 5 处配有工人的{farm}，4 座{house}和 1 座{barracks}；资源设为 {res}。',
  'Tout le monde commence à l’âge « {age} » avec 6 bûcherons près de : {lumber}, 3 mineurs d’or près de : {mining}, 3 cueilleurs près de : {mill}, jusqu’à 5 × {farm} avec leurs ouvriers, 4 × {house} et 1 × {barracks} ; les ressources sont fixées à {res}.',
  'Alle starten im Zeitalter „{age}“ mit 6 Holzfällern ({lumber}), 3 Goldschürfern ({mining}), 3 Sammlern ({mill}), bis zu 5 × {farm} samt Arbeitern, 4 × {house} und 1 × {barracks}; die Rohstoffe werden auf {res} gesetzt.')
T('m_sudden', '{tc} 건물은 한 채만 가질 수 있고 추가 건설이 막혀 있습니다. 게임 시작 1초 뒤부터, {tc} 건물이 하나도 없는 플레이어는 탈락합니다.',
  'Only one {tc} may exist and building another is blocked. From one second into the game, a player with no {tc} is eliminated.',
  'Solo puede existir un edificio {tc} y no se puede construir otro. Desde el primer segundo de partida, el jugador que no tenga {tc} queda eliminado.',
  '{tc}は1つしか持てず、追加建設はできません。開始1秒後から、{tc}を1つも持たないプレイヤーは脱落します。',
  '{tc}只能拥有一座，无法再建。开局 1 秒之后，没有{tc}的玩家即被淘汰。',
  'Un seul bâtiment {tc} est autorisé et il est impossible d’en construire un autre. Dès la première seconde, le joueur sans {tc} est éliminé.',
  'Es darf nur ein Gebäude „{tc}“ geben; ein weiteres lässt sich nicht bauen. Ab der ersten Spielsekunde scheidet aus, wer kein „{tc}“ besitzt.')
T('m_wonderrace', '시작할 때 모든 플레이어가 서로 동맹으로 묶이고 외교가 잠겨 전투가 일어나지 않습니다. 가장 먼저 {wonder} 건물을 완성한 플레이어의 팀이 승리합니다.',
  'At the start every player is allied with every other and diplomacy is locked, so there is no fighting. The team of the first player to complete a {wonder} wins.',
  'Al empezar todos los jugadores quedan aliados entre sí y la diplomacia se bloquea, de modo que no hay combates. Gana el equipo del primer jugador que termine un edificio {wonder}.',
  '開始時に全プレイヤーが互いに同盟となり外交が固定されるため、戦闘は起きません。最初に{wonder}を完成させたプレイヤーのチームが勝利します。',
  '开局时所有玩家互为同盟且外交锁定，因此不会发生战斗。最先建成{wonder}的玩家所在队伍获胜。',
  'Au départ tous les joueurs sont alliés entre eux et la diplomatie est verrouillée : il n’y a donc aucun combat. L’équipe du premier joueur à achever un bâtiment {wonder} l’emporte.',
  'Zu Beginn sind alle Spieler miteinander verbündet und die Diplomatie ist gesperrt, es wird also nicht gekämpft. Es gewinnt das Team des Spielers, der zuerst ein Gebäude „{wonder}“ fertigstellt.')
T('m_defend', '1번 플레이어의 팀이 수비, 나머지 전원이 공격이며 외교는 잠깁니다. 모두 {age}에서 시작합니다. 수비 측은 본진에서 8~12칸 떨어진 곳에 완성된 {wonder} 건물과 자원 {dres}를, 공격 측은 자원 {ares}를 받습니다. 수비 측 {wonder} 건물이 하나도 남지 않거나 수비 팀이 탈락하면 공격 승리, {min}분({sec}초)을 버티거나 공격 팀이 모두 탈락하면 수비 승리입니다.',
  'Player 1’s team defends, everyone else attacks, and diplomacy is locked. All start in {age}. Each defender gets a finished {wonder} 8–12 tiles from their base and {dres}; each attacker gets {ares}. Attackers win when no defending {wonder} is left or the defenders are eliminated; defenders win by lasting {min} minutes ({sec} s) or eliminating the attackers.',
  'El equipo del jugador 1 defiende, los demás atacan y la diplomacia queda bloqueada. Todos empiezan en {age}. Cada defensor recibe un edificio {wonder} terminado a 8–12 casillas de su base y {dres}; cada atacante recibe {ares}. Los atacantes ganan si no queda ningún {wonder} defensor o si los defensores son eliminados; los defensores ganan si aguantan {min} minutos ({sec} s) o eliminan a los atacantes.',
  'プレイヤー1のチームが守備、それ以外の全員が攻撃で、外交は固定されます。全員が{age}で開始します。守備側は本拠から8〜12マス離れた場所に完成済みの{wonder}と資源 {dres} を、攻撃側は資源 {ares} を受け取ります。守備側の{wonder}が1つも残らないか守備チームが脱落すれば攻撃側の勝利、{min} 分({sec} 秒)耐えるか攻撃チームが全滅すれば守備側の勝利です。',
  '1 号玩家所在队伍防守，其余全部进攻，外交锁定。所有人从{age}开始。防守方在距基地 8–12 格处获得一座已建成的{wonder}及资源 {dres}，进攻方获得资源 {ares}。防守方的{wonder}全部被毁或防守队伍被淘汰则进攻方获胜；坚持 {min} 分钟（{sec} 秒）或进攻队伍全部被淘汰则防守方获胜。',
  'L’équipe du joueur 1 défend, tous les autres attaquent et la diplomatie est verrouillée. Tous commencent à l’âge « {age} ». Chaque défenseur reçoit un bâtiment {wonder} achevé à 8–12 cases de sa base et {dres} ; chaque attaquant reçoit {ares}. Les attaquants gagnent s’il ne reste aucun {wonder} défenseur ou si les défenseurs sont éliminés ; les défenseurs gagnent en tenant {min} minutes ({sec} s) ou en éliminant les attaquants.',
  'Das Team von Spieler 1 verteidigt, alle anderen greifen an, die Diplomatie ist gesperrt. Alle starten im Zeitalter „{age}“. Jeder Verteidiger erhält ein fertiges Gebäude „{wonder}“ 8–12 Felder von seiner Basis sowie {dres}; jeder Angreifer erhält {ares}. Die Angreifer gewinnen, wenn kein „{wonder}“ der Verteidiger mehr steht oder diese ausgeschieden sind; die Verteidiger gewinnen nach {min} Minuten ({sec} s) oder wenn alle Angreifer ausgeschieden sind.')
T('m_koth', '지도 한가운데에 기념비가 놓입니다. 기념비에서 4.5칸 안에 한 팀의 군사 유닛이나 주민만 있으면 그 팀이 기념비를 차지합니다. 한 번 차지하면 다른 팀이 같은 방식으로 빼앗을 때까지 시계가 계속 흐르고, {years}년(약 {sec}초)을 채우면 승리합니다. 빼앗긴 팀의 시계는 0으로 돌아갑니다.',
  'A monument stands at the centre of the map. A team takes it when only its military units or villagers are within 4.5 tiles. Once taken, the clock keeps running until another team takes it the same way; {years} years (about {sec} s) wins. A team that loses the monument has its clock reset to zero.',
  'En el centro del mapa hay un monumento. Un equipo lo toma cuando solo sus unidades militares o aldeanos están a 4,5 casillas o menos. Una vez tomado, el reloj sigue corriendo hasta que otro equipo lo tome igual; {years} años (unos {sec} s) dan la victoria. El equipo que lo pierde ve su reloj a cero.',
  'マップ中央に記念碑が置かれます。記念碑から4.5マス以内に1チームの軍事ユニットか住民だけがいると、そのチームが占有します。一度占有すると、他チームが同じ方法で奪うまで時計は進み続け、{years} 年(約 {sec} 秒)で勝利です。奪われたチームの時計は 0 に戻ります。',
  '地图正中有一座纪念碑。当碑周围 4.5 格内只有一支队伍的军事单位或村民时，该队伍即占领纪念碑。占领后计时持续进行，直到别的队伍以同样方式夺走；累计 {years} 年（约 {sec} 秒）即获胜。被夺走的队伍计时归零。',
  'Un monument se dresse au centre de la carte. Une équipe le prend lorsque seules ses unités militaires ou ses villageois se trouvent à 4,5 cases ou moins. Une fois pris, l’horloge continue jusqu’à ce qu’une autre équipe le prenne de la même manière ; {years} ans (environ {sec} s) donnent la victoire. L’équipe qui le perd voit son horloge remise à zéro.',
  'In der Kartenmitte steht ein Monument. Ein Team nimmt es ein, wenn sich im Umkreis von 4,5 Feldern nur seine Militäreinheiten oder Dorfbewohner befinden. Danach läuft die Uhr weiter, bis ein anderes Team es auf dieselbe Weise übernimmt; {years} Jahre (rund {sec} s) bringen den Sieg. Wer das Monument verliert, dessen Uhr steht wieder auf null.')
T('m_relic', '유물은 지도 한가운데에 하나만 놓입니다. 한 팀이 유물을 {mon} 건물에 넣어 {years}년(약 {sec}초) 동안 지키면 승리합니다. 유물을 잃으면 시계가 0으로 돌아갑니다.',
  'There is a single relic, at the centre of the map. A team that keeps it stored in a {mon} for {years} years (about {sec} s) wins; losing it resets the clock.',
  'Solo hay una reliquia, en el centro del mapa. Gana el equipo que la guarde en un edificio {mon} durante {years} años (unos {sec} s); perderla reinicia el reloj.',
  '聖遺物はマップ中央に1つだけ置かれます。1チームが聖遺物を{mon}に入れて {years} 年(約 {sec} 秒)守ると勝利です。失うと時計は 0 に戻ります。',
  '地图正中只有一件圣物。一支队伍将其存入{mon}并守住 {years} 年（约 {sec} 秒）即获胜；失去圣物计时归零。',
  'Il n’y a qu’une relique, au centre de la carte. L’équipe qui la garde dans un bâtiment {mon} pendant {years} ans (environ {sec} s) gagne ; la perdre remet l’horloge à zéro.',
  'Es gibt ein einziges Relikt in der Kartenmitte. Das Team, das es {years} Jahre (rund {sec} s) im Gebäude „{mon}“ verwahrt, gewinnt; geht es verloren, beginnt die Uhr neu.')
T('m_turbo', '채집과 건설 속도가 2배이고 생산·연구에 걸리는 시간이 절반입니다. "시작 자원"이 가장 낮은 단계이면 {res}로 올려서 시작합니다. 승리 조건은 정복입니다.',
  'Gathering and construction run at double speed and training and research take half as long. If starting resources are on the lowest setting they are raised to {res}. Victory is by conquest.',
  'La recolección y la construcción van al doble de velocidad y la producción y la investigación tardan la mitad. Si los recursos iniciales están en el nivel más bajo, suben a {res}. Se gana por conquista.',
  '採集と建設の速度が2倍になり、生産と研究にかかる時間が半分になります。「初期資源」が最低設定の場合は {res} に引き上げて開始します。勝利条件は征服です。',
  '采集与建造速度加倍，生产与研究所需时间减半。若“初始资源”为最低档，则提高到 {res}。胜利条件为征服。',
  'La récolte et la construction vont deux fois plus vite, la production et la recherche durent moitié moins. Si les ressources de départ sont au réglage le plus bas, elles passent à {res}. La victoire s’obtient par conquête.',
  'Sammeln und Bauen laufen doppelt so schnell, Ausbildung und Forschung dauern halb so lang. Stehen die Startrohstoffe auf der niedrigsten Stufe, werden sie auf {res} angehoben. Gewonnen wird durch Eroberung.')
T('m_br', '건물 없이 군대만으로 시작합니다. 자기 진영의 생산 계열에서 무작위로 뽑은 유닛 14기(첫 유닛은 고유 유닛이 있으면 그 유닛)와 {monk} 1기를 받고, 자원은 0, 시대는 {age}입니다. 안전 지대의 반지름은 지도 너비의 72%에서 시작해 초당 0.09%씩 줄어들어 8%에서 멈추며, 밖에 있는 유닛은 초당 체력 6을 잃습니다. 유닛이 하나도 없는 플레이어는 탈락하고, 마지막까지 남은 팀이 승리합니다.',
  'You start with an army and no buildings: 14 units drawn at random from your production lines (the first is your unique unit, if you have one) plus one {monk}; resources are 0 and the age is {age}. The safe zone’s radius starts at 72% of the map width, shrinks by 0.09% of the width per second and stops at 8%; units outside it lose 6 HP per second. A player with no units is eliminated and the last team standing wins.',
  'Empiezas con un ejército y sin edificios: 14 unidades elegidas al azar de tus líneas de producción (la primera es tu unidad única, si la tienes) y 1 × {monk}; recursos a 0 y edad {age}. El radio de la zona segura empieza en el 72 % del ancho del mapa, se reduce un 0,09 % del ancho por segundo y se detiene en el 8 %; las unidades de fuera pierden 6 PV por segundo. El jugador sin unidades queda eliminado y gana el último equipo en pie.',
  '建物なしで軍だけを持って開始します。自陣営の生産系列から無作為に選ばれた14体(固有ユニットがあれば最初の1体はそれ)と{monk} 1体を受け取り、資源は 0、時代は{age}です。安全地帯の半径はマップ幅の72%から始まり、毎秒幅の0.09%ずつ縮んで8%で止まります。外にいるユニットは毎秒体力6を失います。ユニットを1体も持たないプレイヤーは脱落し、最後まで残ったチームが勝利します。',
  '开局只有军队，没有建筑：从本阵营生产序列中随机抽取 14 个单位（若有特色单位，第一个即为该单位）外加 1 个{monk}；资源为 0，时代为{age}。安全区半径从地图宽度的 72% 开始，每秒缩小宽度的 0.09%，缩到 8% 为止；区外单位每秒损失 6 点生命。没有任何单位的玩家被淘汰，最后留存的队伍获胜。',
  'Vous commencez avec une armée et aucun bâtiment : 14 unités tirées au hasard de vos lignes de production (la première est votre unité unique, si vous en avez une) plus 1 × {monk} ; ressources à 0, âge « {age} ». Le rayon de la zone sûre part de 72 % de la largeur de la carte, diminue de 0,09 % de la largeur par seconde et s’arrête à 8 % ; les unités à l’extérieur perdent 6 PV par seconde. Un joueur sans unité est éliminé et la dernière équipe en lice gagne.',
  'Man startet mit einer Armee und ohne Gebäude: 14 zufällig aus den eigenen Produktionslinien gezogene Einheiten (die erste ist die einzigartige Einheit, falls vorhanden) plus 1 × {monk}; Rohstoffe 0, Zeitalter „{age}“. Der Radius der sicheren Zone beginnt bei 72 % der Kartenbreite, schrumpft pro Sekunde um 0,09 % der Breite und endet bei 8 %; Einheiten außerhalb verlieren 6 LP pro Sekunde. Wer keine Einheiten mehr hat, scheidet aus; das letzte verbliebene Team gewinnt.')
T('m_tac_link', '규칙이 많아 아래에 따로 정리했습니다.', 'The rules are extensive and have their own section below.', 'Las reglas son extensas y tienen su propia sección más abajo.', 'ルールが多いため、下に別の節を設けました。', '规则较多，另见下方专节。', 'Les règles sont nombreuses et font l’objet d’une section ci-dessous.', 'Die Regeln sind umfangreich und stehen in einem eigenen Abschnitt weiter unten.')
T('s_players', '플레이어', 'Players', 'Jugadores', 'プレイヤー', '玩家', 'Joueurs', 'Spieler')
T('s_players_v', '2~8명. 사람은 한 명이고 나머지는 컴퓨터입니다. 각자 문명(또는 무작위), 팀(없음 또는 1~4), 색을 고릅니다.',
  '2 to 8. One human, the rest computer players. Each picks a civilisation (or random), a team (none or 1–4) and a colour.',
  'De 2 a 8. Un humano y el resto IA. Cada uno elige civilización (o aleatoria), equipo (ninguno o 1–4) y color.',
  '2〜8人。人間は1人で残りはコンピューターです。それぞれ文明(またはランダム)、チーム(なし、または1〜4)、色を選びます。',
  '2–8 人。一名人类玩家，其余为电脑。各自选择文明（或随机）、队伍（无或 1–4）和颜色。',
  'De 2 à 8. Un humain, les autres dirigés par l’IA. Chacun choisit une civilisation (ou aléatoire), une équipe (aucune ou 1–4) et une couleur.',
  '2 bis 8. Ein Mensch, der Rest Computerspieler. Jeder wählt Zivilisation (oder Zufall), Team (keins oder 1–4) und Farbe.')
T('s_players_cw', '2~8명. 사람은 한 명이고 나머지는 컴퓨터입니다. 각자 진영(또는 무작위), 팀(없음 또는 1~4), 색을 고릅니다.',
  '2 to 8. One human, the rest computer players. Each picks a faction (or random), a team (none or 1–4) and a colour.',
  'De 2 a 8. Un humano y el resto IA. Cada uno elige facción (o aleatoria), equipo (ninguno o 1–4) y color.',
  '2〜8人。人間は1人で残りはコンピューターです。それぞれ陣営(またはランダム)、チーム(なし、または1〜4)、色を選びます。',
  '2–8 人。一名人类玩家，其余为电脑。各自选择阵营（或随机）、队伍（无或 1–4）和颜色。',
  'De 2 à 8. Un humain, les autres dirigés par l’IA. Chacun choisit une faction (ou aléatoire), une équipe (aucune ou 1–4) et une couleur.',
  '2 bis 8. Ein Mensch, der Rest Computerspieler. Jeder wählt Fraktion (oder Zufall), Team (keins oder 1–4) und Farbe.')
T('s_map_v', '{n}종, 분류: {cats}. 목록은 자료실에 있습니다.', '{n} maps in these categories: {cats}. The full list is in the reference.', '{n} mapas en estas categorías: {cats}. La lista completa está en la referencia.', '{n} 種。分類: {cats}。一覧はデータ集にあります。', '共 {n} 张，分类：{cats}。完整列表见资料库。', '{n} cartes dans ces catégories : {cats}. La liste complète figure dans la référence.', '{n} Karten in diesen Kategorien: {cats}. Die vollständige Liste steht in der Referenz.')
T('s_default', '기본값 {x}', 'default {x}', 'por defecto {x}', '既定値 {x}', '默认 {x}', 'par défaut {x}', 'Standard {x}')
T('s_side', '한 변 {n}칸', '{n} tiles per side', '{n} casillas por lado', '1辺 {n} マス', '边长 {n} 格', '{n} cases de côté', '{n} Felder Kantenlänge')
T('s_civset', '문명 묶음', 'Civilisation set', 'Conjunto de civilizaciones', '文明セット', '文明组', 'Ensemble de civilisations', 'Zivilisationssatz')

# ---------------------------------------------------------------- tactical combat
T('tac_lead', '스커미시 전용 모드입니다. 주민과 채집이 없고, 본부와 거점을 두고 분대 단위로 싸웁니다. 이 절의 수치는 전술 전투 조정값 파일에서 읽어 옵니다.',
  'A skirmish-only mode with no villagers and no gathering: you fight over a headquarters and control points with squads. The figures in this section are read from the mode’s tuning file.',
  'Modo exclusivo de escaramuza, sin aldeanos ni recolección: se lucha por un cuartel general y puntos de control con escuadras. Las cifras de esta sección se leen del archivo de ajustes del modo.',
  'スカーミッシュ専用のモードです。住民と採集はなく、本部と拠点をめぐって分隊単位で戦います。この節の数値はモードの調整値ファイルから読み込んでいます。',
  '仅限遭遇战的模式：没有村民和采集，围绕总部与据点以小队为单位作战。本节数值取自该模式的调整值文件。',
  'Mode réservé à l’escarmouche, sans villageois ni récolte : on se bat par escouades pour un quartier général et des points de contrôle. Les chiffres de cette section sont lus dans le fichier de réglage du mode.',
  'Ein reiner Gefechtsmodus ohne Dorfbewohner und Sammeln: Gekämpft wird mit Trupps um ein Hauptquartier und Kontrollpunkte. Die Zahlen dieses Abschnitts stammen aus der Abstimmungsdatei des Modus.')
T('tac_setup', '설정 화면의 안내', 'Notes on the setup screen', 'Notas de la pantalla de configuración', '設定画面の案内', '设置界面的说明', 'Notes de l’écran de réglages', 'Hinweise im Einstellungsbildschirm')
T('tac_setup2', '시작 자원·시작 시대·인구 한도는 쓰지 않습니다. 시작 위치는 고정이고, 샌드박스와 함께 쓸 수 없습니다. 지도는 아래 {n}종으로 제한됩니다(물로 갈린 지도, 섬, 유랑, 길이 막힌 숲, 실제 지형 제외).',
  'Starting resources, starting age and population limit are not used. Start positions are fixed and sandbox is unavailable. Maps are limited to the {n} below (no water-divided, island, nomad, closed-forest or real-terrain maps).',
  'No se usan los recursos iniciales, la edad inicial ni el límite de población. Las posiciones iniciales son fijas y no hay modo libre. Los mapas se limitan a los {n} siguientes (sin mapas divididos por agua, de islas, nómadas, de bosque cerrado ni de terreno real).',
  '初期資源・開始時代・人口上限は使いません。開始位置は固定で、サンドボックスとは併用できません。マップは下の {n} 種に限られます(水で分断されたマップ、島、遊牧、道のふさがった森、実在地形を除く)。',
  '不使用初始资源、初始时代和人口上限。出生位置固定，且不能与沙盒同时使用。地图限于下列 {n} 张（不含被水域分隔、岛屿、游牧、封闭森林和真实地形地图）。',
  'Les ressources de départ, l’âge de départ et la limite de population ne servent pas. Les positions de départ sont fixes et le bac à sable indisponible. Les cartes se limitent aux {n} ci-dessous (ni cartes coupées par l’eau, ni îles, ni nomade, ni forêt fermée, ni terrain réel).',
  'Startrohstoffe, Startzeitalter und Bevölkerungslimit werden nicht verwendet. Die Startpositionen sind fest und die Sandbox nicht verfügbar. Zur Wahl stehen nur die {n} Karten unten (keine wassergeteilten, Insel-, Nomaden-, geschlossenen Wald- oder Echtgelände-Karten).')
T('tac_victory', '승리 조건', 'Victory', 'Victoria', '勝利条件', '胜利条件', 'Victoire', 'Sieg')
T('tac_v1', '팀마다 승리 점수 {start}으로 시작합니다. 본부가 파괴된 플레이어와, 팀 점수가 0이 된 플레이어는 탈락하며 한 팀만 남으면 그 팀이 승리합니다.',
  'Each team starts with {start} victory points. A player whose headquarters is destroyed, or whose team’s score reaches 0, is eliminated; the last team left wins.',
  'Cada equipo empieza con {start} puntos de victoria. Queda eliminado el jugador cuyo cuartel general es destruido o cuyo equipo llega a 0 puntos; gana el último equipo que quede.',
  '各チームは勝利点 {start} で開始します。本部を破壊されたプレイヤー、チームの点数が 0 になったプレイヤーは脱落し、最後に残ったチームが勝利します。',
  '每队以 {start} 点胜利分开局。总部被摧毁或所在队伍分数归零的玩家被淘汰，最后剩下的队伍获胜。',
  'Chaque équipe commence avec {start} points de victoire. Un joueur dont le quartier général est détruit, ou dont l’équipe tombe à 0, est éliminé ; la dernière équipe restante gagne.',
  'Jedes Team beginnt mit {start} Siegpunkten. Ein Spieler, dessen Hauptquartier zerstört wird oder dessen Team auf 0 fällt, scheidet aus; das letzte verbliebene Team gewinnt.')
T('tac_v2', '점수 감소: 상대 팀 가운데 승리 거점을 가장 많이 가진 팀보다 내 승리 거점이 적으면, 차이 1마다 초당 {vp}점을 잃습니다. 전체 거점 수가 상대보다 적으면 초당 {maj}점을 더 잃습니다. 휴전 시간 동안에는 줄지 않습니다.',
  'Score drain: for each victory point fewer than the best-placed opposing team holds, you lose {vp} points per second; holding fewer control points in total than an opponent costs a further {maj} per second. Nothing drains during a treaty.',
  'Pérdida de puntos: por cada punto de victoria menos que el mejor equipo rival pierdes {vp} puntos por segundo; tener menos puntos de control en total que un rival cuesta {maj} más por segundo. Durante la tregua no se pierde nada.',
  '点数の減少: 相手チームのうち勝利拠点を最も多く持つチームより自分の勝利拠点が少ないと、差1つにつき毎秒 {vp} 点を失います。拠点の総数が相手より少ないと、さらに毎秒 {maj} 点を失います。休戦中は減りません。',
  '分数流失：己方胜利据点每比持有最多的敌队少 1 个，每秒损失 {vp} 分；据点总数少于对手时，每秒再损失 {maj} 分。休战期间不流失。',
  'Perte de points : pour chaque point de victoire de moins que l’équipe adverse la mieux placée, vous perdez {vp} point par seconde ; tenir moins de points de contrôle au total qu’un adversaire coûte encore {maj} par seconde. Rien ne se perd pendant une trêve.',
  'Punkteverlust: Für jeden Siegpunkt, den man weniger hält als das bestplatzierte gegnerische Team, verliert man {vp} Punkte pro Sekunde; wer insgesamt weniger Kontrollpunkte hält als ein Gegner, verliert weitere {maj} pro Sekunde. Während einer Waffenruhe fällt nichts weg.')
T('tac_hq', '본부와 방어', 'Headquarters and defences', 'Cuartel general y defensas', '本部と防衛', '总部与防御', 'Quartier général et défenses', 'Hauptquartier und Verteidigung')
T('tac_hq1', '본부는 문명의 대기념물입니다. 체력은 기념물 기본값의 {hp}배, 근접·원거리 방어 +{arm}, 받는 피해는 모두 {dmg}%로 줄어듭니다. 공격력 {atk}, 사거리 {rng}, 화살 {arrows}발로 스스로 쏩니다.',
  'The headquarters is your civilisation’s wonder. It has {hp}× the wonder’s base HP, +{arm} melee and ranged armour, and takes only {dmg}% of all damage. It shoots back: attack {atk}, range {rng}, {arrows} arrows.',
  'El cuartel general es la maravilla de tu civilización. Tiene {hp}× los PV base de la maravilla, +{arm} de armadura cuerpo a cuerpo y a distancia, y solo recibe el {dmg} % de todo el daño. Dispara: ataque {atk}, alcance {rng}, {arrows} flechas.',
  '本部は文明の大記念建造物です。体力は記念物の基本値の {hp} 倍、近接・遠距離防御 +{arm}、受けるダメージはすべて {dmg}% に軽減されます。攻撃力 {atk}、射程 {rng}、矢 {arrows} 本で自ら射撃します。',
  '总部即本文明的大型纪念建筑：生命为其基础值的 {hp} 倍，近战与远程防御 +{arm}，所受伤害一律降为 {dmg}%。它会自行射击：攻击 {atk}，射程 {rng}，{arrows} 支箭。',
  'Le quartier général est la merveille de votre civilisation. Il a {hp}× les PV de base de la merveille, +{arm} d’armure de mêlée et à distance, et ne subit que {dmg} % de tous les dégâts. Il riposte : attaque {atk}, portée {rng}, {arrows} flèches.',
  'Das Hauptquartier ist das Wunder der eigenen Zivilisation. Es hat das {hp}-Fache der Basis-LP des Wunders, +{arm} Nah- und Fernkampfrüstung und erleidet nur {dmg} % allen Schadens. Es schießt selbst: Angriff {atk}, Reichweite {rng}, {arrows} Pfeile.')
T('tac_hq2', '본부 둘레에 본부 방어탑 {n}기가 함께 놓입니다(체력 ×{hp}, 공격력 ×{atk}, 사거리 +{rng}, 화살 {arrows}발, 방어 +{arm}).',
  'It starts with {n} headquarters towers around it (HP ×{hp}, attack ×{atk}, range +{rng}, {arrows} arrows, armour +{arm}).',
  'Empieza rodeado de {n} torres del cuartel general (PV ×{hp}, ataque ×{atk}, alcance +{rng}, {arrows} flechas, armadura +{arm}).',
  '本部の周囲には本部防衛塔 {n} 基が配置されます(体力 ×{hp}、攻撃力 ×{atk}、射程 +{rng}、矢 {arrows} 本、防御 +{arm})。',
  '总部周围开局布置 {n} 座总部防御塔（生命 ×{hp}，攻击 ×{atk}，射程 +{rng}，{arrows} 支箭，防御 +{arm}）。',
  'Il commence entouré de {n} tours de quartier général (PV ×{hp}, attaque ×{atk}, portée +{rng}, {arrows} flèches, armure +{arm}).',
  'Es beginnt mit {n} Hauptquartiertürmen ringsum (LP ×{hp}, Angriff ×{atk}, Reichweite +{rng}, {arrows} Pfeile, Rüstung +{arm}).')
T('tac_start', '시작 병력: 지휘관 1기와 분대 {n}개(보병, 궁병 순으로 먼저 고름). 모든 플레이어는 기술 1단계에서 시작합니다.',
  'Starting force: one commander and {n} squads (infantry first, then archers). Everyone starts at tech tier 1.',
  'Fuerza inicial: un comandante y {n} escuadras (primero infantería, luego arqueros). Todos empiezan en el nivel técnico 1.',
  '開始戦力: 指揮官1体と分隊 {n} 個(歩兵、弓兵の順に優先)。全プレイヤーは技術1段階から始まります。',
  '初始兵力：1 名指挥官和 {n} 支小队（优先步兵，其次弓兵）。所有玩家从科技 1 级开始。',
  'Forces de départ : un commandant et {n} escouades (infanterie d’abord, puis archers). Tout le monde commence au palier technique 1.',
  'Startstreitmacht: ein Kommandant und {n} Trupps (zuerst Infanterie, dann Bogenschützen). Alle beginnen auf Technikstufe 1.')
T('tac_points', '거점', 'Control points', 'Puntos de control', '拠点', '据点', 'Points de contrôle', 'Kontrollpunkte')
T('tac_p1', '지도 한가운데에 승리 거점 하나가 놓이고, 플레이어마다 같은 상대 위치에 거점이 한 벌씩 더 놓입니다. 한 벌의 크기는 지도 한 변이 144칸 미만이면 2개, 144칸 이상이면 3개, 200칸 이상이면 4개이며, 전체가 9개를 넘지 않도록 줄입니다. 걸어서 닿을 수 없는 자리의 묶음은 통째로 빠집니다.',
  'One victory point sits at the centre of the map, and each player gets the same set of points at the same relative positions: 2 per player on maps under 144 tiles a side, 3 from 144 and 4 from 200, reduced so that the total never exceeds 9. A set that cannot be reached on foot is dropped for everyone.',
  'Hay un punto de victoria en el centro del mapa y cada jugador recibe el mismo juego de puntos en las mismas posiciones relativas: 2 por jugador en mapas de menos de 144 casillas de lado, 3 desde 144 y 4 desde 200, reducidos para que el total no pase de 9. Un juego inalcanzable a pie se descarta para todos.',
  'マップ中央に勝利拠点が1つ置かれ、プレイヤーごとに同じ相対位置へ拠点が1組ずつ追加されます。1組の数は、マップの1辺が144マス未満なら2、144マス以上なら3、200マス以上なら4で、合計が9を超えないよう減らされます。徒歩で到達できない位置の組は丸ごと除かれます。',
  '地图正中设一个胜利据点，并在每名玩家的相同相对位置各放一组据点：边长不足 144 格时每人 2 个，144 格起 3 个，200 格起 4 个，并削减至总数不超过 9 个。步行无法到达的一组会整体取消。',
  'Un point de victoire se trouve au centre de la carte, et chaque joueur reçoit le même jeu de points aux mêmes positions relatives : 2 par joueur sur les cartes de moins de 144 cases de côté, 3 à partir de 144 et 4 à partir de 200, réduits pour que le total ne dépasse jamais 9. Un jeu inaccessible à pied est retiré pour tout le monde.',
  'In der Kartenmitte liegt ein Siegpunkt, dazu erhält jeder Spieler denselben Satz Punkte an denselben relativen Positionen: 2 pro Spieler auf Karten unter 144 Feldern Kantenlänge, 3 ab 144 und 4 ab 200, gekürzt, damit es insgesamt nie mehr als 9 sind. Ein zu Fuß unerreichbarer Satz entfällt für alle.')
T('tac_p2', '점령: 거점에서 {r}칸 안에 한 팀의 군사 유닛만 있으면 진행됩니다(퇴각 중인 유닛 제외). 중립 거점은 유닛 하나로 {sec}초가 걸리고, 인원이 한 명 늘 때마다 15%씩 빨라져 최대 {max}배까지 빨라집니다. 적이 가진 거점은 속도가 {enemy}배이고 진행도가 {neu}%에 이르면 먼저 중립이 됩니다. 두 팀이 함께 있으면 멈추고, 아무도 없으면 진행도가 {decay}초에 걸쳐 사라집니다.',
  'Capturing: progress runs while only one team’s military units are within {r} tiles (retreating units do not count). A neutral point takes {sec} s with one unit; each extra unit adds 15% speed, up to {max}×. An enemy-held point is captured at {enemy}× speed and turns neutral first at {neu}% progress. Progress stops while two teams are present and decays over {decay} s when nobody is.',
  'Captura: avanza mientras solo haya unidades militares de un equipo a {r} casillas o menos (las que se retiran no cuentan). Un punto neutral tarda {sec} s con una unidad; cada unidad extra añade un 15 % de velocidad, hasta {max}×. Un punto enemigo se captura a velocidad {enemy}× y primero pasa a neutral al {neu} %. El progreso se detiene si hay dos equipos y se pierde en {decay} s si no hay nadie.',
  '占領: 拠点から {r} マス以内に1チームの軍事ユニットだけがいると進行します(退却中のユニットは除く)。中立拠点はユニット1体で {sec} 秒かかり、1体増えるごとに15%速くなって最大 {max} 倍になります。敵の拠点は速度が {enemy} 倍で、進行度が {neu}% に達するとまず中立になります。2チームが同時にいると止まり、誰もいないと進行度は {decay} 秒かけて消えます。',
  '占领：当据点 {r} 格内只有一支队伍的军事单位时开始推进（撤退中的单位不计）。中立据点由 1 个单位占领需 {sec} 秒，每多 1 个单位加快 15%，最高 {max} 倍。敌方据点的占领速度为 {enemy} 倍，进度达到 {neu}% 时先变为中立。两队同时在场则停滞，无人时进度在 {decay} 秒内消退。',
  'Capture : la progression avance tant que seules les unités militaires d’une équipe se trouvent à {r} cases ou moins (les unités en retraite ne comptent pas). Un point neutre demande {sec} s avec une unité ; chaque unité de plus ajoute 15 % de vitesse, jusqu’à {max}×. Un point ennemi se capture à vitesse {enemy}× et devient d’abord neutre à {neu} %. La progression s’arrête si deux équipes sont présentes et s’efface en {decay} s s’il n’y a personne.',
  'Einnahme: Der Fortschritt läuft, solange nur Militäreinheiten eines Teams im Umkreis von {r} Feldern stehen (Einheiten auf dem Rückzug zählen nicht). Ein neutraler Punkt braucht mit einer Einheit {sec} s; jede weitere Einheit bringt 15 % Tempo, bis maximal {max}×. Ein gegnerischer Punkt wird mit {enemy}× Tempo eingenommen und bei {neu} % zunächst neutral. Stehen zwei Teams dort, ruht der Fortschritt; ist niemand da, verfällt er binnen {decay} s.')
T('tac_res', '자원과 수입', 'Resources and income', 'Recursos e ingresos', '資源と収入', '资源与收入', 'Ressources et revenus', 'Rohstoffe und Einkommen')
T('tac_r1', '자원은 세 가지이며 채집 없이 초마다 들어옵니다. 시작 보유량과 수입은 아래 표와 같습니다. 팀원이 있으면 거점 수입은 살아 있는 팀원 수로 나눕니다. 컴퓨터의 수입 배율은 난이도 순으로 {ai}입니다.',
  'There are three resources, all arriving every second without gathering. Starting stock and income are in the table below. With team-mates, income from points is divided by the number of living team members. Computer players’ income is multiplied by {ai} (by difficulty).',
  'Hay tres recursos, que llegan cada segundo sin recolección. Las reservas iniciales y los ingresos están en la tabla. Con compañeros de equipo, los ingresos de los puntos se dividen entre los miembros vivos. Los ingresos de la IA se multiplican por {ai} (según la dificultad).',
  '資源は3種類で、採集なしに毎秒入ってきます。初期保有量と収入は下の表のとおりです。チームメイトがいる場合、拠点からの収入は生存しているチーム人数で割ります。コンピューターの収入倍率は難易度順に {ai} です。',
  '资源共三种，无需采集，每秒自动到账。初始持有量与收入见下表。有队友时，据点收入按存活队友人数平分。电脑的收入倍率按难度依次为 {ai}。',
  'Il y a trois ressources, qui arrivent chaque seconde sans récolte. Stock de départ et revenus figurent dans le tableau ci-dessous. Avec des coéquipiers, le revenu des points est divisé par le nombre de membres encore en vie. Le revenu de l’IA est multiplié par {ai} (selon la difficulté).',
  'Es gibt drei Rohstoffe, die ohne Sammeln jede Sekunde eingehen. Startbestand und Einkommen zeigt die Tabelle. Mit Teamkameraden wird das Einkommen aus Punkten durch die Zahl der lebenden Teammitglieder geteilt. Computerspieler erhalten das {ai}-Fache (nach Schwierigkeitsgrad).')
T('tac_res_h_start', '시작', 'Start', 'Inicio', '初期', '初始', 'Départ', 'Start')
T('tac_res_h_base', '기본(초당)', 'Base (per s)', 'Base (por s)', '基本(毎秒)', '基础(每秒)', 'Base (par s)', 'Basis (pro s)')
T('tac_res_h_point', '거점 수입(초당)', 'From points (per s)', 'De los puntos (por s)', '拠点収入(毎秒)', '据点收入(每秒)', 'Des points (par s)', 'Aus Punkten (pro s)')
T('tac_res_pt', '{kind} 1곳당 +{n}', '+{n} per {kind}', '+{n} por cada {kind}', '{kind} 1か所につき +{n}', '每个{kind} +{n}', '+{n} par {kind}', '+{n} je {kind}')
T('tac_res_any', '거점 1곳당 +{n} (종류 무관)', '+{n} per point of any kind', '+{n} por punto de cualquier tipo', '拠点1か所につき +{n}(種類問わず)', '每个据点 +{n}（不限种类）', '+{n} par point, quel qu’il soit', '+{n} je Punkt beliebiger Art')
T('tac_build', '건설', 'Construction', 'Construcción', '建設', '建造', 'Construction', 'Bau')
T('tac_b1', '일꾼이 없어 건물은 스스로 올라갑니다. 생산 건물은 본부에서 {hq}칸 안에만, 방어탑은 본부 둘레나 점령한 거점에서 {pt}칸 안에, 전진기지는 점령한 거점 둘레에만 지을 수 있습니다. 생산 건물은 종류마다 {per}채, 방어탑은 {tw}기, 전진기지는 {fwd}곳까지입니다.',
  'With no workers, buildings raise themselves. Production buildings must stand within {hq} tiles of the headquarters, towers near the headquarters or within {pt} tiles of a point you hold, and forward bases only next to a point you hold. Limits: {per} of each production building, {tw} towers, {fwd} forward bases.',
  'Sin trabajadores, los edificios se levantan solos. Los edificios de producción deben estar a {hq} casillas o menos del cuartel general; las torres, junto al cuartel o a {pt} casillas de un punto propio; las bases avanzadas, solo junto a un punto propio. Límites: {per} de cada edificio de producción, {tw} torres, {fwd} bases avanzadas.',
  '労働者がいないため、建物は自動で建ち上がります。生産施設は本部から {hq} マス以内、防衛塔は本部の周囲か占領した拠点から {pt} マス以内、前進基地は占領した拠点の周囲にのみ建てられます。上限は生産施設が種類ごとに {per}、防衛塔 {tw}、前進基地 {fwd} です。',
  '没有工人，建筑会自行建成。生产建筑只能建在总部 {hq} 格内，防御塔可建在总部周围或己方据点 {pt} 格内，前进基地只能建在己方据点旁。上限：每种生产建筑 {per} 座，防御塔 {tw} 座，前进基地 {fwd} 处。',
  'Faute d’ouvriers, les bâtiments s’élèvent seuls. Les bâtiments de production doivent se trouver à {hq} cases ou moins du quartier général, les tours près du quartier général ou à {pt} cases d’un point tenu, et les bases avancées uniquement près d’un point tenu. Limites : {per} de chaque bâtiment de production, {tw} tours, {fwd} bases avancées.',
  'Ohne Arbeiter errichten sich Gebäude von selbst. Produktionsgebäude müssen höchstens {hq} Felder vom Hauptquartier stehen, Türme am Hauptquartier oder höchstens {pt} Felder von einem gehaltenen Punkt, vorgeschobene Basen nur an einem gehaltenen Punkt. Grenzen: {per} je Produktionsgebäude, {tw} Türme, {fwd} vorgeschobene Basen.')
T('tac_tier', '기술 단계', 'Tech tier', 'Nivel técnico', '技術段階', '科技等级', 'Palier technique', 'Technikstufe')
T('tac_build_sec', '건설 시간(초)', 'Build time (s)', 'Tiempo de construcción (s)', '建設時間(秒)', '建造时间(秒)', 'Temps de construction (s)', 'Bauzeit (s)')
T('tac_squads', '분대', 'Squads', 'Escuadras', '分隊', '小队', 'Escouades', 'Trupps')
T('tac_s1', '유닛은 분대로 생산합니다. 정원은 {budget} ÷ 유닛 한 기의 총비용을 반올림한 값이며 병종별 범위로 자릅니다: 보병·궁병·화약 보병 3~6, 기병·낙타·기마 궁병 2~4, 코끼리 1~2, 체력 220 이상인 유닛은 최대 2, 공성·성직자는 1.',
  'Units are trained as squads. Squad size is {budget} divided by one unit’s total cost, rounded and clamped by type: infantry, archers and gunners 3–6; cavalry, camels and mounted archers 2–4; elephants 1–2; any unit with 220 HP or more at most 2; siege and clerics 1.',
  'Las unidades se entrenan por escuadras. El tamaño es {budget} dividido por el coste total de una unidad, redondeado y limitado por tipo: infantería, arqueros y arcabuceros 3–6; caballería, camellos y arqueros a caballo 2–4; elefantes 1–2; toda unidad con 220 PV o más, máximo 2; asedio y clérigos 1.',
  'ユニットは分隊で生産します。定員は {budget} ÷ ユニット1体の総コストを四捨五入した値で、兵種ごとの範囲に収めます: 歩兵・弓兵・火器兵 3〜6、騎兵・ラクダ兵・弓騎兵 2〜4、象兵 1〜2、体力220以上のユニットは最大2、攻城・聖職者は1。',
  '单位以小队形式生产。编制 = {budget} ÷ 单个单位总费用（四舍五入），并按兵种限定范围：步兵、弓兵、火器兵 3–6；骑兵、骆驼兵、弓骑兵 2–4；象兵 1–2；生命 220 以上的单位最多 2；攻城与神职 1。',
  'Les unités sont formées par escouades. L’effectif vaut {budget} divisé par le coût total d’une unité, arrondi et borné selon le type : infanterie, archers et arquebusiers 3–6 ; cavalerie, chameliers et archers montés 2–4 ; éléphants 1–2 ; toute unité de 220 PV ou plus, 2 au maximum ; siège et clercs 1.',
  'Einheiten werden als Trupps ausgebildet. Die Truppstärke ist {budget} geteilt durch die Gesamtkosten einer Einheit, gerundet und je Typ begrenzt: Infanterie, Bogenschützen und Schützen 3–6; Kavallerie, Kamele und berittene Schützen 2–4; Elefanten 1–2; Einheiten mit 220 LP oder mehr höchstens 2; Belagerung und Kleriker 1.')
T('tac_s2', '분대 비용은 정원 × 유닛 한 기 비용 × {mul}이며 5 단위로 맞춥니다. 식량과 나무는 보급으로, 금과 석재는 전략 물자로 바뀌고, 근접 보병은 전부 보급으로 냅니다. 생산 시간은 {base}초 + 인원 × {per}초입니다.',
  'A squad costs size × one unit’s cost × {mul}, rounded to the nearest 5. Food and wood costs become supply, gold and stone become strategic material; melee infantry pay everything in supply. Training takes {base} s plus {per} s per member.',
  'Una escuadra cuesta tamaño × coste de una unidad × {mul}, redondeado a múltiplos de 5. La comida y la madera pasan a suministro, el oro y la piedra a material estratégico; la infantería cuerpo a cuerpo lo paga todo en suministro. El entrenamiento tarda {base} s más {per} s por miembro.',
  '分隊のコストは 定員 × ユニット1体のコスト × {mul} で、5単位に丸めます。食料と木は補給に、金と石は戦略物資に換算され、近接歩兵はすべて補給で支払います。生産時間は {base} 秒 + 人数 × {per} 秒です。',
  '小队费用 = 编制 × 单个单位费用 × {mul}，取整到 5。食物与木材计为补给，黄金与石料计为战略物资；近战步兵全部以补给支付。训练时间为 {base} 秒 + 每名成员 {per} 秒。',
  'Une escouade coûte effectif × coût d’une unité × {mul}, arrondi au multiple de 5. Nourriture et bois deviennent du ravitaillement, or et pierre du matériel stratégique ; l’infanterie de mêlée paie tout en ravitaillement. La formation dure {base} s plus {per} s par membre.',
  'Ein Trupp kostet Stärke × Kosten einer Einheit × {mul}, auf Fünfer gerundet. Nahrung und Holz werden zu Nachschub, Gold und Stein zu strategischem Material; Nahkampfinfanterie zahlt alles in Nachschub. Die Ausbildung dauert {base} s plus {per} s je Mitglied.')
T('tac_s3', '분대 한도는 {base} + (기술 단계 − 1) × {tier} + 팀이 점령한 거점 수이며 최대 {max}입니다. 지휘관은 한도에 들지 않습니다.',
  'The squad cap is {base} + (tech tier − 1) × {tier} + the number of points your team holds, up to {max}. The commander does not count.',
  'El límite de escuadras es {base} + (nivel técnico − 1) × {tier} + los puntos que tiene tu equipo, hasta {max}. El comandante no cuenta.',
  '分隊の上限は {base} + (技術段階 − 1) × {tier} + チームが占領している拠点数で、最大 {max} です。指揮官は上限に含まれません。',
  '小队上限 = {base} + （科技等级 − 1）× {tier} + 本队占领的据点数，最高 {max}。指挥官不计入上限。',
  'Le plafond d’escouades vaut {base} + (palier technique − 1) × {tier} + le nombre de points tenus par votre équipe, jusqu’à {max}. Le commandant ne compte pas.',
  'Das Trupplimit beträgt {base} + (Technikstufe − 1) × {tier} + die Zahl der vom Team gehaltenen Punkte, höchstens {max}. Der Kommandant zählt nicht mit.')
T('tac_rr', '퇴각과 보충', 'Retreat and reinforcement', 'Retirada y refuerzos', '退却と補充', '撤退与补充', 'Retraite et renforts', 'Rückzug und Verstärkung')
T('tac_rr1', '퇴각한 분대는 가장 가까운 본부나 전진기지로 이동 속도 {spd}배로 물러나며 받는 피해가 {dmg}%로 줄어듭니다. 도착하거나 {max}초가 지날 때까지 다른 명령을 받지 않습니다.',
  'A retreating squad falls back to the nearest headquarters or forward base at {spd}× speed and takes only {dmg}% damage. It accepts no other orders until it arrives or {max} s have passed.',
  'Una escuadra en retirada se repliega al cuartel general o base avanzada más cercano a velocidad {spd}× y solo recibe el {dmg} % del daño. No acepta otras órdenes hasta llegar o hasta que pasen {max} s.',
  '退却した分隊は最寄りの本部か前進基地へ移動速度 {spd} 倍で下がり、受けるダメージは {dmg}% に減ります。到着するか {max} 秒が過ぎるまで他の命令を受けません。',
  '撤退的小队以 {spd} 倍速度退往最近的总部或前进基地，所受伤害降为 {dmg}%。在抵达或经过 {max} 秒之前不接受其他命令。',
  'Une escouade en retraite se replie vers le quartier général ou la base avancée la plus proche à vitesse {spd}× et ne subit que {dmg} % des dégâts. Elle n’accepte aucun autre ordre avant d’arriver ou avant {max} s.',
  'Ein Trupp auf dem Rückzug weicht mit {spd}-fachem Tempo zum nächsten Hauptquartier oder zur nächsten vorgeschobenen Basis zurück und erleidet nur {dmg} % Schaden. Bis zur Ankunft oder bis {max} s vergangen sind, nimmt er keine anderen Befehle an.')
T('tac_rr2', '보충은 본부나 전진기지에서 {r}칸 안에서만 됩니다. 한 명의 값은 분대 비용의 인원당 몫 × {mul}이고 {sec}초마다 한 명씩 도착합니다. 같은 범위 안에서는 초당 최대 체력의 {heal}%씩 회복합니다.',
  'Reinforcing works only within {r} tiles of a headquarters or forward base. Each member costs the squad’s per-member price × {mul}, and one arrives every {sec} s. Within the same radius units also heal {heal}% of maximum HP per second.',
  'Solo se puede reforzar a {r} casillas o menos de un cuartel general o base avanzada. Cada miembro cuesta la parte por miembro del precio de la escuadra × {mul}, y llega uno cada {sec} s. En ese mismo radio las unidades recuperan además un {heal} % de sus PV máximos por segundo.',
  '補充は本部か前進基地から {r} マス以内でのみ可能です。1人あたりの費用は分隊コストの1人分 × {mul} で、{sec} 秒ごとに1人ずつ到着します。同じ範囲内では毎秒最大体力の {heal}% ずつ回復します。',
  '补充只能在总部或前进基地 {r} 格内进行。每名成员的费用为小队人均价格 × {mul}，每 {sec} 秒到达一人。在同一范围内，单位每秒还会恢复最大生命的 {heal}%。',
  'Le renfort n’est possible qu’à {r} cases ou moins d’un quartier général ou d’une base avancée. Chaque membre coûte la part par membre du prix de l’escouade × {mul}, et il en arrive un toutes les {sec} s. Dans ce même rayon, les unités récupèrent aussi {heal} % de leurs PV maximum par seconde.',
  'Verstärkung gibt es nur im Umkreis von {r} Feldern um ein Hauptquartier oder eine vorgeschobene Basis. Jedes Mitglied kostet den Pro-Kopf-Anteil des Trupppreises × {mul}; alle {sec} s trifft eines ein. Im selben Umkreis heilen Einheiten außerdem {heal} % ihrer maximalen LP pro Sekunde.')
T('tac_vet', '숙련도', 'Veterancy', 'Veteranía', '熟練度', '熟练度', 'Vétérance', 'Erfahrung')
T('tac_vet1', '분대가 준 피해가 경험치로 쌓입니다(건물에 준 피해는 {bld}%만). 단계마다 체력 +{hp}%, 공격력 +{atk}%, 공격 간격 −{rel}%입니다.',
  'Damage dealt by a squad becomes experience (damage to buildings counts {bld}%). Each rank gives +{hp}% HP, +{atk}% attack and −{rel}% reload time.',
  'El daño infligido por una escuadra se convierte en experiencia (el daño a edificios cuenta un {bld} %). Cada rango da +{hp} % de PV, +{atk} % de ataque y −{rel} % de tiempo de recarga.',
  '分隊が与えたダメージが経験値になります(建物へのダメージは {bld}% のみ)。段階ごとに体力 +{hp}%、攻撃力 +{atk}%、攻撃間隔 −{rel}% です。',
  '小队造成的伤害累积为经验（对建筑的伤害只计 {bld}%）。每升一级：生命 +{hp}%，攻击 +{atk}%，攻击间隔 −{rel}%。',
  'Les dégâts infligés par une escouade deviennent de l’expérience (les dégâts aux bâtiments comptent pour {bld} %). Chaque rang donne +{hp} % de PV, +{atk} % d’attaque et −{rel} % de temps de recharge.',
  'Der von einem Trupp verursachte Schaden wird zu Erfahrung (Schaden an Gebäuden zählt zu {bld} %). Jeder Rang bringt +{hp} % LP, +{atk} % Angriff und −{rel} % Nachladezeit.')
T('tac_rank', '단계', 'Rank', 'Rango', '段階', '等级', 'Rang', 'Rang')
T('tac_xp', '필요 누적 경험치', 'Total experience needed', 'Experiencia total necesaria', '必要累計経験値', '所需累计经验', 'Expérience totale requise', 'Benötigte Gesamterfahrung')
T('tac_tiers', '기술 단계와 지휘관', 'Tech tiers and the commander', 'Niveles técnicos y comandante', '技術段階と指揮官', '科技等级与指挥官', 'Paliers techniques et commandant', 'Technikstufen und Kommandant')
T('tac_t1', '기술 단계는 본부에서 올립니다. 단계가 오르면 모든 생산 계열이 그 단계의 유닛으로 바뀌고(이미 있는 분대 포함) 따로 연구할 필요가 없습니다.',
  'Tech tiers are raised at the headquarters. When a tier is reached every production line switches to that tier’s unit, existing squads included; nothing has to be researched separately.',
  'Los niveles técnicos se suben en el cuartel general. Al alcanzar un nivel, todas las líneas de producción pasan a la unidad de ese nivel, incluidas las escuadras existentes; no hay que investigar nada aparte.',
  '技術段階は本部で上げます。段階が上がるとすべての生産系列がその段階のユニットに切り替わり(既存の分隊も含む)、個別の研究は不要です。',
  '科技等级在总部提升。升级后所有生产序列（包括已有小队）都会换成该等级的单位，无需另行研究。',
  'Les paliers techniques se montent au quartier général. Une fois un palier atteint, toutes les lignes de production passent à l’unité de ce palier, escouades existantes comprises ; rien n’est à rechercher séparément.',
  'Technikstufen werden im Hauptquartier erhöht. Mit einer neuen Stufe wechseln alle Produktionslinien auf die Einheit dieser Stufe, bestehende Trupps eingeschlossen; gesonderte Forschung ist nicht nötig.')
T('tac_t2', '지휘관이 쓰러지면 본부에서 다시 부를 수 있습니다: {cost}, {sec}초.',
  'A fallen commander can be called again at the headquarters: {cost}, {sec} s.',
  'Un comandante caído puede volver a llamarse en el cuartel general: {cost}, {sec} s.',
  '指揮官が倒れた場合は本部で再召喚できます: {cost}、{sec} 秒。',
  '指挥官阵亡后可在总部重新召唤：{cost}，{sec} 秒。',
  'Un commandant tombé peut être rappelé au quartier général : {cost}, {sec} s.',
  'Ein gefallener Kommandant kann im Hauptquartier erneut gerufen werden: {cost}, {sec} s.')
T('tac_hints', '게임 안 안내문', 'In-game hints', 'Indicaciones del juego', 'ゲーム内の案内文', '游戏内提示', 'Indications en jeu', 'Hinweise im Spiel')
T('tac_maps', '고를 수 있는 지도', 'Maps available', 'Mapas disponibles', '選べるマップ', '可选地图', 'Cartes disponibles', 'Verfügbare Karten')
T('tac_units', '분대 정원 표', 'Squad sizes', 'Tamaño de las escuadras', '分隊定員表', '小队编制表', 'Effectifs des escouades', 'Truppstärken')
T('tac_units_note', '전술 전투에서 생산할 수 있는 유닛 전체의 정원과 생산 시간입니다.', 'Squad size and training time for every unit that can be produced in tactical combat.', 'Tamaño de escuadra y tiempo de entrenamiento de todas las unidades que se pueden producir en combate táctico.', '戦術戦闘で生産できる全ユニットの定員と生産時間です。', '战术战斗中可生产的全部单位的编制与训练时间。', 'Effectif et temps de formation de toutes les unités productibles en combat tactique.', 'Truppstärke und Ausbildungszeit aller im taktischen Gefecht produzierbaren Einheiten.')
T('tac_size', '분대 정원', 'Squad size', 'Tamaño de escuadra', '分隊定員', '小队编制', 'Effectif', 'Truppstärke')
T('tac_tuning', '조정값 전체', 'All tuning values', 'Todos los valores de ajuste', '調整値一覧', '全部调整值', 'Toutes les valeurs de réglage', 'Alle Abstimmungswerte')
T('tac_tuning_note', '조정값 파일을 그대로 읽은 표입니다. 이름은 코드의 식별자입니다.', 'The tuning file as read; names are identifiers in the code.', 'El archivo de ajustes tal cual; los nombres son identificadores del código.', '調整値ファイルをそのまま読み込んだ表です。名前はコード内の識別子です。', '按原样读取的调整值文件，名称为代码中的标识符。', 'Le fichier de réglage tel que lu ; les noms sont des identifiants du code.', 'Die Abstimmungsdatei wie gelesen; die Namen sind Bezeichner im Code.')
T('tac_supply', '보급', 'Supply', 'Suministro', '補給', '补给', 'Ravitaillement', 'Nachschub')
T('tac_strategic', '전략 물자', 'Strategic material', 'Material estratégico', '戦略物資', '战略物资', 'Matériel stratégique', 'Strategisches Material')
T('tac_command', '지휘력', 'Command', 'Mando', '指揮力', '指挥力', 'Commandement', 'Führung')
T('tac_missing', '전술 전투 모드의 조정값 파일을 읽지 못해 이 절을 만들 수 없었습니다.', 'The tactical mode’s tuning file could not be read, so this section could not be generated.', 'No se pudo leer el archivo de ajustes del modo táctico, así que no se pudo generar esta sección.', '戦術戦闘モードの調整値ファイルを読み込めなかったため、この節を生成できませんでした。', '未能读取战术模式的调整值文件，无法生成本节。', 'Le fichier de réglage du mode tactique n’a pas pu être lu ; cette section n’a donc pas été générée.', 'Die Abstimmungsdatei des Taktikmodus konnte nicht gelesen werden, daher fehlt dieser Abschnitt.')

# ---------------------------------------------------------------- tactical combat (The Colliding Worlds)
T('cwt_lead',
  '스커미시 전용 모드입니다. 일꾼과 채집이 없고, 본부와 거점을 두고 분대 단위로 싸웁니다. 건물과 규칙은 진영 계열과 상관없이 같습니다. 이 절의 수치는 전술 전투 조정값 파일에서 읽어 옵니다.',
  'A skirmish-only mode with no workers and no gathering: you fight over a headquarters and control points with squads. Buildings and rules are the same for every faction family. The figures in this section are read from the mode’s tuning file.',
  'Un modo solo de escaramuza, sin obreros ni recolección: se lucha por un cuartel general y por puntos de control con escuadras. Los edificios y las reglas son iguales para todas las familias de facciones. Las cifras de esta sección se leen del archivo de ajustes del modo.',
  'スカーミッシュ専用モードです。作業員も採集もなく、本部と拠点をめぐって分隊単位で戦います。建物とルールは陣営系統に関係なく共通です。この節の数値は戦術戦闘の調整値ファイルから読み込んでいます。',
  '仅限遭遇战的模式。没有工人和采集，围绕总部和据点以分队为单位作战。建筑和规则对所有阵营系列都相同。本节数值读取自该模式的调整值文件。',
  'Un mode réservé à l’escarmouche, sans ouvriers ni récolte : on se bat par escouades autour d’un quartier général et de points de contrôle. Bâtiments et règles sont identiques pour toutes les familles de factions. Les chiffres de cette section sont lus dans le fichier de réglage du mode.',
  'Ein reiner Gefechtsmodus ohne Arbeiter und ohne Sammeln: Gekämpft wird mit Trupps um ein Hauptquartier und um Kontrollpunkte. Gebäude und Regeln sind für alle Fraktionsfamilien gleich. Die Zahlen dieses Abschnitts stammen aus der Abstimmungsdatei des Modus.')
T('cwt_setup2',
  '시작 위치·시작 자원·시작 기술 레벨·인구 한도·샌드박스 항목은 나오지 않습니다. 시작 위치는 고정이고 샌드박스는 꺼집니다. 지도는 아래 {n}종으로 제한됩니다. 배가 필요한 지도, 길이 막힌 지도, 떠돌이 시작, 실제 지형, 무작위 고르기 항목은 빠지고, 본부와 거점을 고르게 놓기 어려운 지도 {d}종도 따로 빠집니다.',
  'The start position, starting resources, starting tech level, population limit and sandbox options are not shown. Start positions are fixed and sandbox is off. Maps are limited to the {n} below: maps that need ships, maps with blocked paths, nomad starts, real-terrain maps and the random-pick entries are left out, and so are {d} further maps on which headquarters and points cannot be placed evenly.',
  'No se muestran las opciones de posición inicial, recursos iniciales, nivel técnico inicial, límite de población ni sandbox. Las posiciones iniciales son fijas y el sandbox queda desactivado. Los mapas se limitan a los {n} de abajo: quedan fuera los que requieren barcos, los de caminos bloqueados, los de inicio nómada, los de terreno real y las entradas de elección aleatoria, además de otros {d} mapas en los que no se pueden colocar de forma equilibrada los cuarteles y los puntos.',
  '開始位置・開始資源・開始技術レベル・人口上限・サンドボックスの項目は表示されません。開始位置は固定で、サンドボックスはオフになります。マップは下記の {n} 種に限られます。船が必要なマップ、道が塞がったマップ、放浪スタート、実在地形、ランダム選択の項目は除外され、本部と拠点を均等に置きにくいマップ {d} 種も別途除外されます。',
  '不显示起始位置、起始资源、起始科技等级、人口上限和沙盒选项。起始位置固定，沙盒关闭。地图限于下列 {n} 张：需要船只的地图、道路被堵的地图、流浪开局、真实地形以及随机选择项均被排除，另有 {d} 张难以均衡放置总部和据点的地图也被排除。',
  'Les options de position de départ, de ressources de départ, de niveau technique de départ, de limite de population et de bac à sable ne sont pas affichées. Les positions de départ sont fixes et le bac à sable est désactivé. Les cartes se limitent aux {n} ci-dessous : sont exclues celles qui exigent des navires, celles aux passages bloqués, les départs nomades, les cartes de terrain réel et les entrées de choix aléatoire, ainsi que {d} autres cartes où quartiers généraux et points ne peuvent pas être placés équitablement.',
  'Startposition, Startressourcen, Start-Techstufe, Bevölkerungslimit und Sandbox werden nicht angezeigt. Die Startpositionen sind fest und die Sandbox ist aus. Zur Wahl stehen nur die {n} Karten unten: Karten, die Schiffe brauchen, Karten mit versperrten Wegen, Nomadenstarts, Karten mit echtem Gelände und die Zufallseinträge entfallen, ebenso {d} weitere Karten, auf denen sich Hauptquartiere und Punkte nicht gleichmäßig platzieren lassen.')
T('cwt_hq1',
  '본부는 진영의 {wonder}입니다. 체력과 보호막은 기본값의 {hp}배, 근접·원거리 방어 +{arm}이며 받는 피해는 모두 {dmg}%로 줄어듭니다. 지상과 공중을 모두 스스로 쏩니다: 공격력 {atk}, 사거리 {rng}, 한 번에 {shots}발, 공격 간격 2초.',
  'The headquarters is your faction’s {wonder}. It has {hp}× the base HP and shield, +{arm} melee and ranged armour, and takes only {dmg}% of all damage. It fires on both ground and air targets by itself: attack {atk}, range {rng}, {shots} shots at a time, every 2 s.',
  'El cuartel general es el {wonder} de tu facción. Tiene {hp}× los PV y el escudo base, +{arm} de armadura cuerpo a cuerpo y a distancia, y solo recibe el {dmg}% de todo el daño. Dispara por sí mismo a objetivos terrestres y aéreos: ataque {atk}, alcance {rng}, {shots} disparos a la vez, cada 2 s.',
  '本部は陣営の{wonder}です。HPとシールドは基本値の {hp} 倍、近接・遠隔防御 +{arm}、受けるダメージはすべて {dmg}% に軽減されます。地上と空中の両方を自ら射撃します: 攻撃力 {atk}、射程 {rng}、1 回に {shots} 発、攻撃間隔 2 秒。',
  '总部是阵营的{wonder}。生命值和护盾为基础值的 {hp} 倍，近战与远程防御 +{arm}，所受伤害全部降至 {dmg}%。它会自行射击地面和空中目标：攻击力 {atk}，射程 {rng}，每次 {shots} 发，攻击间隔 2 秒。',
  'Le quartier général est le {wonder} de votre faction. Il a {hp}× les PV et le bouclier de base, +{arm} d’armure de mêlée et à distance, et ne subit que {dmg} % de tous les dégâts. Il tire de lui-même sur les cibles au sol et aériennes : attaque {atk}, portée {rng}, {shots} tirs à la fois, toutes les 2 s.',
  'Das Hauptquartier ist das {wonder} deiner Fraktion. Es hat {hp}× die Basis-LP und den Basis-Schild, +{arm} Nah- und Fernkampfrüstung und erleidet nur {dmg} % allen Schadens. Es beschießt selbst Boden- und Luftziele: Angriff {atk}, Reichweite {rng}, {shots} Schüsse auf einmal, alle 2 s.')
T('cwt_hq2',
  '본부 네 귀퉁이에 대지 방어탑 {n}기, 옆면 가운데에 대공 방어 시설 {aa}기가 함께 놓입니다(체력·보호막 ×{hp}, 공격력 ×{atk}, 사거리 +{rng}, 한 번에 {shots}발, 방어 +{arm}). 대공 방어 건물이 없는 진영은 대공 시설 없이 본부 사격만으로 공중을 막습니다. 이 시설들은 직접 짓는 방어 시설 한도에 들지 않습니다.',
  'It starts with {n} ground-defence towers at its corners and {aa} anti-air emplacements at the middle of its sides (HP and shield ×{hp}, attack ×{atk}, range +{rng}, {shots} shots at a time, armour +{arm}). A faction without an anti-air building gets no emplacements and relies on the headquarters’ own fire against aircraft. These starting defences do not count towards the limit on defences you build.',
  'Empieza con {n} torres de defensa terrestre en sus esquinas y {aa} emplazamientos antiaéreos en el centro de sus lados (PV y escudo ×{hp}, ataque ×{atk}, alcance +{rng}, {shots} disparos a la vez, armadura +{arm}). Una facción sin edificio antiaéreo no recibe emplazamientos y depende del fuego del propio cuartel contra las aeronaves. Estas defensas iniciales no cuentan para el límite de defensas que construyes.',
  '本部の四隅に対地防衛塔 {n} 基、側面中央に対空防衛施設 {aa} 基が一緒に置かれます(HP・シールド ×{hp}、攻撃力 ×{atk}、射程 +{rng}、1 回に {shots} 発、防御 +{arm})。対空防衛建物を持たない陣営には対空施設が置かれず、本部の射撃だけで空中を防ぎます。これらの施設は自分で建てる防衛施設の上限に含まれません。',
  '总部四角配有 {n} 座对地防御塔，侧面中央配有 {aa} 座防空设施（生命值与护盾 ×{hp}，攻击力 ×{atk}，射程 +{rng}，每次 {shots} 发，防御 +{arm}）。没有防空建筑的阵营不配防空设施，只靠总部自身火力防空。这些设施不计入自建防御设施的上限。',
  'Il commence avec {n} tours de défense au sol à ses angles et {aa} emplacements antiaériens au milieu de ses côtés (PV et bouclier ×{hp}, attaque ×{atk}, portée +{rng}, {shots} tirs à la fois, armure +{arm}). Une faction sans bâtiment antiaérien n’a pas d’emplacements et ne compte que sur le tir du quartier général contre les aéronefs. Ces défenses de départ ne comptent pas dans la limite des défenses que vous construisez.',
  'Zu Beginn stehen {n} Bodenabwehrtürme an seinen Ecken und {aa} Flugabwehrstellungen in der Mitte seiner Seiten (LP und Schild ×{hp}, Angriff ×{atk}, Reichweite +{rng}, {shots} Schüsse auf einmal, Rüstung +{arm}). Eine Fraktion ohne Flugabwehrgebäude erhält keine Stellungen und wehrt Flieger nur mit dem Feuer des Hauptquartiers ab. Diese Startverteidigung zählt nicht zum Limit selbst gebauter Verteidigungsanlagen.')
T('cwt_start',
  '시작 병력: 지휘관 1기와 분대 {n}개. 분대는 기본 사격 보병, 근접 돌입병, 그 밖의 보병 순으로 고릅니다. 모든 플레이어는 기술 1단계에서 시작합니다.',
  'Starting force: one commander and {n} squads, chosen in the order line infantry, melee infantry, other infantry. Everyone starts at tech tier 1.',
  'Fuerza inicial: un comandante y {n} escuadras, elegidas en el orden infantería de línea, infantería cuerpo a cuerpo, otra infantería. Todos empiezan en el nivel técnico 1.',
  '初期戦力: 指揮官 1 体と分隊 {n} 個。分隊は基本射撃歩兵、近接突入兵、その他の歩兵の順に選ばれます。全プレイヤーが技術 1 段階から始まります。',
  '初始兵力：1 名指挥官和 {n} 个分队，按基础射击步兵、近战突击兵、其他步兵的顺序选取。所有玩家从科技 1 级开始。',
  'Force de départ : un commandant et {n} escouades, choisies dans l’ordre infanterie de ligne, infanterie de mêlée, autre infanterie. Tout le monde commence au niveau technique 1.',
  'Startstreitmacht: ein Kommandant und {n} Trupps, gewählt in der Reihenfolge Linieninfanterie, Nahkampfinfanterie, übrige Infanterie. Alle beginnen auf Techstufe 1.')
T('cwt_p2',
  '점령: 거점에서 {r}칸 안에 한 팀의 지상 전투 유닛만 있으면 진행됩니다. 비행 유닛, 함선, 땅속에 숨은 유닛, 환영, 수송 중이거나 퇴각 중인 유닛은 점령하지도 막지도 못합니다. 중립 거점은 유닛 하나로 {sec}초가 걸리고, 한 기 늘 때마다 15%씩 빨라져 최대 {max}배입니다. 적이 가진 거점은 속도가 {enemy}배이고 진행도가 {neu}%에 이르면 먼저 중립이 됩니다. 두 팀이 함께 있으면 멈추고, 주인만 남으면 상대가 쌓은 진행도가 두 배 속도로 지워지며, 아무도 없으면 {decay}초에 걸쳐 사라집니다.',
  'Capturing: progress runs while only one team’s ground combat units are within {r} tiles. Flying units, ships, dug-in units, illusions, and units that are being transported or are retreating neither capture nor block. A neutral point takes {sec} s with one unit; each extra unit adds 15% speed, up to {max}×. An enemy-held point is captured at {enemy}× speed and turns neutral first at {neu}% progress. Progress stops while two teams are present, is wiped at double speed when only the owner is present, and decays over {decay} s when nobody is.',
  'Captura: el progreso avanza mientras solo las unidades terrestres de combate de un equipo estén a {r} casillas o menos. Las unidades voladoras, los barcos, las unidades enterradas, las ilusiones y las unidades transportadas o en retirada ni capturan ni bloquean. Un punto neutral tarda {sec} s con una unidad; cada unidad adicional añade un 15% de velocidad, hasta {max}×. Un punto enemigo se captura a velocidad {enemy}× y pasa primero a neutral al {neu}% de progreso. El progreso se detiene con dos equipos presentes, se borra al doble de velocidad si solo está el dueño y decae en {decay} s si no hay nadie.',
  '占領: 拠点から {r} マス以内に 1 チームの地上戦闘ユニットだけがいると進行します。飛行ユニット、艦船、地中に潜ったユニット、幻影、輸送中または撤退中のユニットは占領も妨害もできません。中立拠点はユニット 1 体で {sec} 秒かかり、1 体増えるごとに 15% 速くなって最大 {max} 倍です。敵の拠点は速度が {enemy} 倍で、進行度が {neu}% に達するとまず中立になります。2 チームが同時にいると止まり、所有者だけが残ると相手の進行度が 2 倍の速さで消え、誰もいないと {decay} 秒かけて消えます。',
  '占领：据点 {r} 格内只有一个队伍的地面战斗单位时推进。飞行单位、舰船、地下隐匿单位、幻象以及运输中或撤退中的单位既不能占领也不能阻止。中立据点由 1 个单位占领需 {sec} 秒，每多 1 个单位加快 15%，最多 {max} 倍。敌方据点的速度为 {enemy} 倍，进度达到 {neu}% 时先变为中立。两队同时在场时停止；只有所有者在场时，对方的进度以两倍速度清除；无人时在 {decay} 秒内消退。',
  'Capture : la progression avance tant que seules les unités de combat terrestres d’une équipe se trouvent à {r} cases ou moins. Les unités volantes, les navires, les unités enfouies, les illusions et les unités transportées ou en retraite ne capturent pas et ne bloquent pas. Un point neutre demande {sec} s avec une unité ; chaque unité supplémentaire ajoute 15 % de vitesse, jusqu’à {max}×. Un point ennemi se capture à vitesse {enemy}× et devient d’abord neutre à {neu} % de progression. La progression s’arrête quand deux équipes sont présentes, s’efface deux fois plus vite quand seul le propriétaire est présent et retombe en {decay} s quand il n’y a personne.',
  'Einnahme: Der Fortschritt läuft, solange nur Boden-Kampfeinheiten eines Teams innerhalb von {r} Feldern stehen. Fliegende Einheiten, Schiffe, eingegrabene Einheiten, Illusionen sowie transportierte oder sich zurückziehende Einheiten nehmen weder ein noch blockieren sie. Ein neutraler Punkt braucht mit einer Einheit {sec} s; jede weitere Einheit bringt 15 % Tempo, bis zu {max}×. Ein feindlicher Punkt wird mit {enemy}× Tempo eingenommen und wird bei {neu} % Fortschritt zuerst neutral. Sind zwei Teams anwesend, steht der Fortschritt; ist nur der Besitzer da, wird er doppelt so schnell gelöscht; ist niemand da, verfällt er über {decay} s.')
T('cwt_b1',
  '일꾼이 없어 건물은 스스로 올라갑니다. 생산 건물은 넷이며 유닛을 원래 생산 건물이 아니라 역할로 나눕니다. 진영에 없는 생산 건물의 유닛은 다른 생산 건물로 넘어가고, 맡을 유닛이 없는 건물은 지을 수 없습니다. 생산 건물은 본부에서 {hq}칸 안에만, 방어 시설은 본부 둘레나 점령한 거점에서 {pt}칸 안에, 전진기지는 점령한 거점 둘레에만 지을 수 있습니다. 한도는 생산 건물 종류마다 {per}채, 방어 시설은 대지·대공을 합쳐 {tw}기, 전진기지 {fwd}곳입니다.',
  'With no workers, buildings raise themselves. There are four production buildings, and units are assigned to them by role rather than by their usual building. If a faction lacks one of them, its units move to another production building; a building with nothing to produce cannot be built. Production buildings must stand within {hq} tiles of the headquarters, defences near the headquarters or within {pt} tiles of a point you hold, and forward bases only next to a point you hold. Limits: {per} of each production building, {tw} defences (ground and anti-air together), {fwd} forward bases.',
  'Sin obreros, los edificios se levantan solos. Hay cuatro edificios de producción y las unidades se reparten entre ellos por función, no por su edificio habitual. Si a una facción le falta uno, sus unidades pasan a otro edificio de producción; un edificio sin nada que producir no se puede construir. Los edificios de producción deben estar a {hq} casillas o menos del cuartel general, las defensas cerca del cuartel o a {pt} casillas de un punto propio, y las bases avanzadas solo junto a un punto propio. Límites: {per} de cada edificio de producción, {tw} defensas (terrestres y antiaéreas en total), {fwd} bases avanzadas.',
  '作業員がいないため、建物は自動で建ちます。生産建物は 4 種類で、ユニットは本来の生産建物ではなく役割で振り分けられます。陣営にない生産建物のユニットは別の生産建物に回され、生産するユニットがない建物は建てられません。生産建物は本部から {hq} マス以内にのみ、防衛施設は本部の周囲か占領した拠点から {pt} マス以内に、前進基地は占領した拠点の周囲にのみ建てられます。上限は生産建物が種類ごとに {per} 棟、防衛施設が対地・対空合わせて {tw} 基、前進基地が {fwd} か所です。',
  '没有工人，建筑会自行建成。生产建筑共四种，单位按职能而非原本的生产建筑分配。阵营没有的生产建筑，其单位转到其他生产建筑；没有可生产单位的建筑无法建造。生产建筑只能建在总部 {hq} 格内，防御设施建在总部周围或己方据点 {pt} 格内，前进基地只能建在己方据点周围。上限：每种生产建筑 {per} 座，防御设施对地与防空合计 {tw} 座，前进基地 {fwd} 处。',
  'Sans ouvriers, les bâtiments s’élèvent tout seuls. Il y a quatre bâtiments de production et les unités y sont réparties par rôle, non selon leur bâtiment habituel. Si une faction n’en possède pas un, ses unités passent à un autre bâtiment de production ; un bâtiment qui n’a rien à produire ne peut pas être construit. Les bâtiments de production doivent se trouver à {hq} cases ou moins du quartier général, les défenses près du quartier général ou à {pt} cases d’un point que vous tenez, et les bases avancées uniquement près d’un point que vous tenez. Limites : {per} de chaque bâtiment de production, {tw} défenses (sol et antiaérien confondus), {fwd} bases avancées.',
  'Ohne Arbeiter errichten sich Gebäude selbst. Es gibt vier Produktionsgebäude, und Einheiten werden ihnen nach Rolle zugeteilt, nicht nach ihrem üblichen Gebäude. Fehlt einer Fraktion eines davon, wandern dessen Einheiten in ein anderes Produktionsgebäude; ein Gebäude ohne Einheiten kann nicht gebaut werden. Produktionsgebäude müssen innerhalb von {hq} Feldern um das Hauptquartier stehen, Verteidigungsanlagen am Hauptquartier oder innerhalb von {pt} Feldern um einen eigenen Punkt, vorgeschobene Basen nur an einem eigenen Punkt. Limits: {per} je Produktionsgebäude, {tw} Verteidigungsanlagen (Boden und Flugabwehr zusammen), {fwd} vorgeschobene Basen.')
T('cwt_produces', '맡는 일', 'Role', 'Función', '役割', '职能', 'Rôle', 'Aufgabe')
T('cwt_pr_inf', '보병·정예 부류의 지상 유닛', 'ground units of the infantry and elite classes', 'unidades terrestres de las clases infantería y élite', '歩兵・精鋭区分の地上ユニット', '步兵和精锐类的地面单位', 'unités terrestres des classes infanterie et élite', 'Bodeneinheiten der Klassen Infanterie und Elite')
T('cwt_pr_fast', '기동 부류의 지상 유닛', 'ground units of the mobile class', 'unidades terrestres de la clase móvil', '機動区分の地上ユニット', '机动类的地面单位', 'unités terrestres de la classe mobile', 'Bodeneinheiten der Klasse Beweglich')
T('cwt_pr_heavy', '중장비·초대형 부류의 지상 유닛', 'ground units of the heavy and very large classes', 'unidades terrestres de las clases pesada y muy grande', '重装備・超大型区分の地上ユニット', '重型和超大型类的地面单位', 'unités terrestres des classes lourde et très grande', 'Bodeneinheiten der Klassen Schwer und Sehr groß')
T('cwt_pr_air', '비행 유닛 전부(부류와 무관)', 'all flying units, whatever their class', 'todas las unidades voladoras, sea cual sea su clase', '飛行ユニットすべて(区分を問わず)', '所有飞行单位（不论类别）', 'toutes les unités volantes, quelle que soit leur classe', 'alle fliegenden Einheiten, unabhängig von der Klasse')
T('cwt_pr_tw', '대지 방어', 'ground defence', 'defensa terrestre', '対地防衛', '对地防御', 'défense au sol', 'Bodenabwehr')
T('cwt_pr_aa', '대공 방어', 'anti-air defence', 'defensa antiaérea', '対空防衛', '防空', 'défense antiaérienne', 'Flugabwehr')
T('cwt_pr_fwd', '퇴각·보충·회복 거점', 'a place to retreat to, reinforce and heal', 'lugar para retirarse, reforzar y curarse', '撤退・補充・回復の拠点', '撤退、补充和恢复的据点', 'lieu de retraite, de renfort et de soin', 'Ort für Rückzug, Verstärkung und Heilung')
T('cwt_s1',
  '유닛은 분대로 생산합니다. 정원은 {budget} ÷ 유닛 한 기의 총비용(값이 없는 유닛은 80으로 봄)을 반올림해 아래 표의 부류별 범위로 자릅니다. 한 기 체력이 {big} 이상이면 중장비 부류로, 체력이 {huge} 이상이거나 몸집 반경이 {rad} 이상이면 초대형 부류로 올라갑니다. 일꾼, 함선, 수송·탐지 전용 유닛과 영웅 계열은 생산하지 않습니다.',
  'Units are trained as squads. Squad size is {budget} divided by one unit’s total cost (a unit with no cost counts as 80), rounded and clamped to the range of its class in the table below. A unit with {big} HP or more moves up to the heavy class; one with {huge} HP or more, or a body radius of {rad} or more, becomes very large. Workers, ships, pure transport or detector units and hero lines are not produced.',
  'Las unidades se entrenan en escuadras. El tamaño es {budget} dividido por el coste total de una unidad (una unidad sin coste cuenta como 80), redondeado y ajustado al rango de su clase en la tabla de abajo. Una unidad con {big} PV o más sube a la clase pesada; con {huge} PV o más, o un radio de cuerpo de {rad} o más, pasa a muy grande. No se producen obreros, barcos, unidades solo de transporte o detección ni líneas de héroes.',
  'ユニットは分隊で生産します。定員は {budget} ÷ ユニット 1 体の総コスト(コストのないユニットは 80 とみなす)を四捨五入し、下表の区分ごとの範囲に収めます。1 体の HP が {big} 以上なら重装備区分に、HP が {huge} 以上または体の半径が {rad} 以上なら超大型区分に上がります。作業員、艦船、輸送・探知専用ユニット、英雄系列は生産しません。',
  '单位以分队为单位生产。编制为 {budget} ÷ 单个单位的总费用（无费用的单位按 80 计），四舍五入后按下表各类别的范围截取。单体生命值达到 {big} 归入重型类；生命值达到 {huge} 或体型半径达到 {rad} 归入超大型类。工人、舰船、纯运输或侦测单位以及英雄系列不生产。',
  'Les unités sont formées par escouades. L’effectif vaut {budget} divisé par le coût total d’une unité (une unité sans coût compte pour 80), arrondi puis borné par la plage de sa classe dans le tableau ci-dessous. Une unité de {big} PV ou plus passe en classe lourde ; avec {huge} PV ou plus, ou un rayon de corps de {rad} ou plus, elle devient très grande. Ouvriers, navires, unités de pur transport ou de détection et lignées de héros ne sont pas produits.',
  'Einheiten werden als Trupps ausgebildet. Die Truppgröße ist {budget} geteilt durch die Gesamtkosten einer Einheit (eine Einheit ohne Kosten zählt als 80), gerundet und auf den Bereich ihrer Klasse in der Tabelle unten begrenzt. Eine Einheit mit {big} LP oder mehr rückt in die schwere Klasse auf; mit {huge} LP oder mehr oder einem Körperradius ab {rad} gilt sie als sehr groß. Arbeiter, Schiffe, reine Transport- oder Aufklärungseinheiten und Heldenlinien werden nicht produziert.')
T('cwt_s2',
  '분대 비용은 정원 × 유닛 한 기 비용 × {mul}(1기 분대는 × {solo})이며 5 단위로 맞춥니다. 원래 비용의 앞 두 자원은 보급 물자로, 뒤 두 자원은 전략 물자로 바뀝니다. 기본 사격 보병과 근접 돌입병은 전부 보급 물자로 내고, 그 밖의 분대도 값의 {min}% 이상을 보급 물자로 냅니다. 원래 값이 없는 유닛은 체력 × {hpv}(최소 {minv})로 값을 매깁니다. 생산 시간은 {base}초 + 인원 × {per}초이고 초대형은 {hugeadd}초가 더 붙습니다.',
  'A squad costs size × one unit’s cost × {mul} (× {solo} for single-unit squads), rounded to the nearest 5. The first two resources of the normal cost become supply and the last two become strategic material. Line infantry and melee infantry pay everything in supply, and every other squad pays at least {min}% of its price in supply. A unit with no normal cost is priced at HP × {hpv} (at least {minv}). Training takes {base} s plus {per} s per member, and {hugeadd} s more for very large units.',
  'Una escuadra cuesta tamaño × coste de una unidad × {mul} (× {solo} en escuadras de una sola unidad), redondeado a múltiplos de 5. Los dos primeros recursos del coste normal se convierten en suministro y los dos últimos en material estratégico. La infantería de línea y la de cuerpo a cuerpo lo pagan todo en suministro, y las demás escuadras pagan al menos el {min}% de su precio en suministro. Una unidad sin coste normal se valora en PV × {hpv} (mínimo {minv}). El entrenamiento tarda {base} s más {per} s por miembro, y {hugeadd} s más para las unidades muy grandes.',
  '分隊コストは定員 × ユニット 1 体のコスト × {mul}(1 体分隊は × {solo})で、5 単位に丸めます。本来のコストの前 2 つの資源は補給物資に、後ろ 2 つの資源は戦略物資に変わります。基本射撃歩兵と近接突入兵はすべて補給物資で支払い、その他の分隊も価格の {min}% 以上を補給物資で支払います。本来コストのないユニットは HP × {hpv}(最低 {minv})で値付けされます。生産時間は {base} 秒 + 人数 × {per} 秒で、超大型はさらに {hugeadd} 秒かかります。',
  '分队费用为编制 × 单个单位费用 × {mul}（单体分队为 × {solo}），取整到 5 的倍数。原费用的前两种资源折算为补给物资，后两种折算为战略物资。基础射击步兵和近战突击兵全部以补给物资支付，其他分队也至少有 {min}% 的价格以补给物资支付。原本没有费用的单位按生命值 × {hpv}（最低 {minv}）定价。生产时间为 {base} 秒 + 人数 × {per} 秒，超大型另加 {hugeadd} 秒。',
  'Une escouade coûte effectif × coût d’une unité × {mul} (× {solo} pour une escouade d’une seule unité), arrondi au multiple de 5. Les deux premières ressources du coût normal deviennent du ravitaillement et les deux dernières du matériel stratégique. L’infanterie de ligne et l’infanterie de mêlée paient tout en ravitaillement, et les autres escouades paient au moins {min} % de leur prix en ravitaillement. Une unité sans coût normal est évaluée à PV × {hpv} (au moins {minv}). La formation dure {base} s plus {per} s par membre, et {hugeadd} s de plus pour les très grandes unités.',
  'Ein Trupp kostet Größe × Kosten einer Einheit × {mul} (× {solo} bei Ein-Einheiten-Trupps), auf Vielfache von 5 gerundet. Die ersten beiden Ressourcen der normalen Kosten werden zu Nachschub, die letzten beiden zu strategischem Material. Linien- und Nahkampfinfanterie zahlen alles in Nachschub, alle anderen Trupps mindestens {min} % ihres Preises. Eine Einheit ohne normale Kosten wird mit LP × {hpv} (mindestens {minv}) bewertet. Die Ausbildung dauert {base} s plus {per} s je Mitglied, bei sehr großen Einheiten {hugeadd} s mehr.')
T('cwt_huge',
  '초대형 부류의 유닛과, 원래 고급 기술 시설이나 유물이 있어야 만드는 유닛은 기술 {tier}단계가 되어야 생산할 수 있습니다. 초대형 분대는 동시에 {max}개까지입니다(생산 예약 포함, 지휘관 제외).',
  'Very large units, and units that normally need the advanced technology facility or relics, can be produced only at tech tier {tier}. You may have at most {max} very large squads at once (queued ones included, the commander excluded).',
  'Las unidades muy grandes, y las que normalmente requieren la instalación de tecnología avanzada o reliquias, solo se pueden producir en el nivel técnico {tier}. Puedes tener como máximo {max} escuadras muy grandes a la vez (incluidas las que están en cola, sin contar al comandante).',
  '超大型区分のユニットと、本来は高度技術施設や遺物が必要なユニットは、技術 {tier} 段階にならないと生産できません。超大型分隊は同時に {max} 個までです(生産予約を含み、指揮官は除く)。',
  '超大型类单位，以及原本需要高级科技设施或遗物才能制造的单位，只有到科技 {tier} 级才能生产。超大型分队同时最多 {max} 个（含生产队列，不含指挥官）。',
  'Les très grandes unités, ainsi que celles qui exigent normalement l’installation de technologie avancée ou des reliques, ne peuvent être produites qu’au niveau technique {tier}. Vous pouvez avoir au plus {max} escouades très grandes à la fois (file de production comprise, commandant exclu).',
  'Sehr große Einheiten sowie Einheiten, die normalerweise die fortgeschrittene Technologieanlage oder Relikte brauchen, lassen sich erst auf Techstufe {tier} produzieren. Höchstens {max} sehr große Trupps gleichzeitig (eingereihte mitgezählt, der Kommandant nicht).')
T('cwt_cmd',
  '지휘관은 진영의 영웅 계열 가운데 하나입니다. {castle}에서 나오는 걸어 다니는 영웅을 먼저 고르고, 없으면 다른 건물의 걸어 다니는 영웅, 그다음 다른 지상 영웅 순입니다. 한 번에 하나만 둘 수 있고 분대 한도에 들지 않으며, 기술 단계가 오르면 지휘관 계열도 그 단계의 유닛으로 바뀝니다.',
  'The commander is one of your faction’s hero lines: a hero on foot from the {castle} is preferred, then a hero on foot from another building, then another ground hero. Only one can exist at a time, it does not count towards the squad cap, and when the tech tier rises the commander line switches to that tier’s unit as well.',
  'El comandante es una de las líneas de héroes de tu facción: se prefiere un héroe a pie del {castle}, después un héroe a pie de otro edificio y luego otro héroe terrestre. Solo puede haber uno a la vez, no cuenta para el límite de escuadras y, al subir el nivel técnico, la línea del comandante también pasa a la unidad de ese nivel.',
  '指揮官は陣営の英雄系列のひとつです。{castle}から出る徒歩の英雄が優先され、なければ他の建物の徒歩の英雄、次にその他の地上英雄の順です。同時に 1 体しか持てず、分隊上限には含まれません。技術段階が上がると指揮官系列もその段階のユニットに変わります。',
  '指挥官是阵营的英雄系列之一：优先选择出自{castle}的步行英雄，其次是其他建筑的步行英雄，再次是其他地面英雄。同时只能有一名，不计入分队上限；科技等级提升后，指挥官系列也会换成该等级的单位。',
  'Le commandant est l’une des lignées de héros de votre faction : un héros à pied issu du bâtiment « {castle} » est préféré, puis un héros à pied d’un autre bâtiment, puis un autre héros terrestre. Il ne peut y en avoir qu’un à la fois, il ne compte pas dans la limite d’escouades et, quand le niveau technique monte, la lignée du commandant passe elle aussi à l’unité de ce niveau.',
  'Der Kommandant ist eine der Heldenlinien deiner Fraktion: Bevorzugt wird ein Held zu Fuß aus dem Gebäude „{castle}“, dann ein Held zu Fuß aus einem anderen Gebäude, dann ein anderer Bodenheld. Es kann immer nur einen geben, er zählt nicht zum Trupplimit, und wenn die Techstufe steigt, wechselt auch die Kommandantenlinie zur Einheit dieser Stufe.')
T('faction', '진영', 'Faction', 'Facción', '陣営', '阵营', 'Faction', 'Fraktion')
T('cwt_cls', '부류', 'Class', 'Clase', '区分', '类别', 'Classe', 'Klasse')
T('cwt_range', '정원 범위', 'Size range', 'Rango de tamaño', '定員の範囲', '编制范围', 'Plage d’effectif', 'Größenbereich')
T('cwt_cls_roles', '해당 역할', 'Roles', 'Funciones', '該当する役割', '对应职能', 'Rôles', 'Rollen')
T('cwt_cls_n', '생산 가능 유닛 수', 'Producible units', 'Unidades producibles', '生産可能ユニット数', '可生产单位数', 'Unités productibles', 'Produzierbare Einheiten')
T('cwt_c0', '보병', 'Infantry', 'Infantería', '歩兵', '步兵', 'Infanterie', 'Infanterie')
T('cwt_c1', '정예', 'Elite', 'Élite', '精鋭', '精锐', 'Élite', 'Elite')
T('cwt_c2', '기동', 'Mobile', 'Móvil', '機動', '机动', 'Mobile', 'Beweglich')
T('cwt_c3', '중장비', 'Heavy', 'Pesada', '重装備', '重型', 'Lourde', 'Schwer')
T('cwt_c4', '초대형', 'Very large', 'Muy grande', '超大型', '超大型', 'Très grande', 'Sehr groß')
T('cwt_r0', '전열 사수, 중보병, 대장갑병, 대공병, 저격병, 근접 돌입병, 자폭병', 'line infantry, heavy infantry, anti-armour, anti-air, snipers, melee infantry, suicide troops', 'infantería de línea, infantería pesada, antiblindaje, antiaérea, francotiradores, cuerpo a cuerpo, suicidas', '戦列射手、重歩兵、対装甲兵、対空兵、狙撃兵、近接突入兵、自爆兵', '战列射手、重步兵、反装甲兵、防空兵、狙击手、近战突击兵、自爆兵', 'infanterie de ligne, infanterie lourde, antiblindage, antiaérien, tireurs d’élite, mêlée, troupes suicide', 'Linieninfanterie, schwere Infanterie, Panzerabwehr, Flugabwehr, Scharfschützen, Nahkämpfer, Selbstmordtruppen')
T('cwt_r1', '정예 보병, 결투병, 술사, 의무병', 'elite infantry, duellists, casters, medics', 'infantería de élite, duelistas, hechiceros, médicos', '精鋭歩兵、決闘兵、術者、衛生兵', '精锐步兵、决斗兵、术士、医疗兵', 'infanterie d’élite, duellistes, lanceurs de sorts, soigneurs', 'Eliteinfanterie, Duellanten, Zauberer, Sanitäter')
T('cwt_r2', '정찰, 기승, 야수, 경차량, 전투기, 공격기', 'scouts, mounted troops, beasts, light vehicles, fighters, gunships', 'exploradores, tropas montadas, bestias, vehículos ligeros, cazas, cañoneras', '偵察、騎乗、野獣、軽車両、戦闘機、攻撃機', '侦察、骑乘、野兽、轻型载具、战斗机、攻击机', 'éclaireurs, troupes montées, bêtes, véhicules légers, chasseurs, appareils d’attaque', 'Späher, Berittene, Bestien, leichte Fahrzeuge, Jäger, Kampfflieger')
T('cwt_r3', '전차, 보행 병기, 포병, 이동 대공, 폭격기 / 체력이 높은 유닛', 'tanks, walkers, artillery, mobile anti-air, bombers; any unit with high HP', 'tanques, caminantes, artillería, antiaéreos móviles, bombarderos; cualquier unidad con muchos PV', '戦車、歩行兵器、砲兵、移動対空、爆撃機 / HP の高いユニット', '坦克、步行机甲、炮兵、机动防空、轰炸机；以及生命值高的单位', 'chars, marcheurs, artillerie, antiaérien mobile, bombardiers ; toute unité à PV élevés', 'Panzer, Läufer, Artillerie, mobile Flugabwehr, Bomber; jede Einheit mit hohen LP')
T('cwt_r4', '돌격 병기, 초중 병기, 주력함, 영웅·지도자 역할 유닛 / 체력이나 몸집이 아주 큰 유닛', 'assault units, super-heavy units, capital ships, units with the hero or leader role; any unit with very high HP or a very large body', 'unidades de asalto, superpesadas, naves capitales, unidades con función de héroe o líder; cualquier unidad con muchísimos PV o cuerpo muy grande', '突撃兵器、超重兵器、主力艦、英雄・指導者役割のユニット / HP や体が非常に大きいユニット', '突击兵器、超重型兵器、主力舰、英雄或领袖职能的单位；以及生命值或体型极大的单位', 'unités d’assaut, super-lourdes, vaisseaux capitaux, unités au rôle de héros ou de meneur ; toute unité à PV très élevés ou au corps très grand', 'Sturmeinheiten, superschwere Einheiten, Großkampfschiffe, Einheiten mit Helden- oder Anführerrolle; jede Einheit mit sehr hohen LP oder sehr großem Körper')
T('cwt_fac', '진영별 요약', 'By faction', 'Por facción', '陣営別まとめ', '各阵营一览', 'Par faction', 'Nach Fraktion')
T('cwt_fac_note',
  '진영마다 지휘관, 본부 대공 방어 시설 유무, 생산 건물별 유닛 종류 수(모든 기술 단계 합계)입니다. — 는 그 건물을 짓지 못한다는 뜻입니다. 유닛별 분대 정원은 각 진영 문서의 유닛 표에 있습니다.',
  'For each faction: its commander, whether its headquarters gets anti-air emplacements, and the number of unit types per production building (all tech tiers together). A dash means the building cannot be built. Squad sizes per unit are in the unit table of each faction’s page.',
  'Para cada facción: su comandante, si su cuartel general recibe emplazamientos antiaéreos y el número de tipos de unidad por edificio de producción (todos los niveles técnicos juntos). Un guion significa que el edificio no se puede construir. El tamaño de escuadra de cada unidad está en la tabla de unidades de la página de cada facción.',
  '陣営ごとの指揮官、本部の対空防衛施設の有無、生産建物ごとのユニット種類数(全技術段階の合計)です。— はその建物を建てられないことを示します。ユニットごとの分隊定員は各陣営ページのユニット表にあります。',
  '各阵营的指挥官、总部是否配有防空设施，以及各生产建筑的单位种类数（所有科技等级合计）。— 表示无法建造该建筑。各单位的分队编制见各阵营页面的单位表。',
  'Pour chaque faction : son commandant, si son quartier général reçoit des emplacements antiaériens, et le nombre de types d’unités par bâtiment de production (tous niveaux techniques confondus). Un tiret signifie que le bâtiment ne peut pas être construit. L’effectif d’escouade de chaque unité figure dans le tableau des unités de la page de chaque faction.',
  'Je Fraktion: ihr Kommandant, ob ihr Hauptquartier Flugabwehrstellungen erhält, und die Zahl der Einheitentypen je Produktionsgebäude (alle Techstufen zusammen). Ein Strich bedeutet, dass das Gebäude nicht gebaut werden kann. Die Truppgröße jeder Einheit steht in der Einheitentabelle auf der Seite der Fraktion.')
T('cwt_hqaa', '본부 대공 시설', 'HQ anti-air', 'Antiaéreos del cuartel', '本部の対空施設', '总部防空设施', 'Antiaérien du QG', 'HQ-Flugabwehr')
T('cwt_col', '전술 분대', 'Tactical squad', 'Escuadra táctica', '戦術分隊', '战术分队', 'Escouade tactique', 'Taktiktrupp')
T('cwt_col_v', '{n}기 · {tier}단계', '{n} · tier {tier}', '{n} · nivel {tier}', '{n} 体 · {tier} 段階', '{n} 个 · {tier} 级', '{n} · niveau {tier}', '{n} · Stufe {tier}')
T('cwt_col_note',
  '전술 분대 칸은 전술 전투에서의 분대 정원과 필요한 기술 단계입니다(— 는 그 모드에서 생산하지 않음).',
  'The tactical squad column gives the squad size and required tech tier in tactical combat (a dash means the unit is not produced in that mode).',
  'La columna de escuadra táctica indica el tamaño de la escuadra y el nivel técnico necesario en combate táctico (un guion significa que la unidad no se produce en ese modo).',
  '戦術分隊の列は、戦術戦闘での分隊定員と必要な技術段階です(— はそのモードで生産しないことを示します)。',
  '战术分队一栏为战术战斗中的分队编制和所需科技等级（— 表示该模式下不生产）。',
  'La colonne « escouade tactique » donne l’effectif de l’escouade et le niveau technique requis en combat tactique (un tiret signifie que l’unité n’est pas produite dans ce mode).',
  'Die Spalte Taktiktrupp nennt Truppgröße und nötige Techstufe im taktischen Gefecht (ein Strich bedeutet: in diesem Modus nicht produziert).')
T('cwt_planets_note',
  '캠페인에서 쓰는 행성 환경 목록입니다. 일부는 스커미시 지도 목록에도 다른 이름으로 실려 있습니다.',
  'The planetary environments used by the campaign. Some of them also appear in the skirmish map list under a different name.',
  'Los entornos planetarios que usa la campaña. Algunos aparecen también en la lista de mapas de escaramuza con otro nombre.',
  'キャンペーンで使う惑星環境の一覧です。一部は別の名前でスカーミッシュのマップ一覧にも載っています。',
  '战役使用的行星环境列表。其中一部分也以其他名称出现在遭遇战地图列表中。',
  'Les environnements planétaires utilisés par la campagne. Certains figurent aussi dans la liste des cartes d’escarmouche sous un autre nom.',
  'Die Planetenumgebungen der Kampagne. Einige stehen unter anderem Namen auch in der Liste der Gefechtskarten.')

# ---------------------------------------------------------------- campaigns (Realms)
T('camp_lead', '캠페인 {n}개, 임무 {m}개를 다루는 시대의 시작 연도 순으로 늘어놓았습니다. 대륙별 쪽에서도 같은 순서입니다. 임무마다 소개, 목표, 공략 요령을 게임에 실린 그대로 옮겼습니다.',
  '{n} campaigns and {m} missions, listed in order of the year each campaign begins. The continent pages follow the same order. Each mission lists its briefing, objectives and tips exactly as the game gives them.',
  '{n} campañas y {m} misiones, ordenadas por el año en que comienza cada campaña. Las páginas por continente siguen el mismo orden. Cada misión recoge su introducción, objetivos y consejos tal como los da el juego.',
  'キャンペーン {n}、ミッション {m} を、扱う時代の始まりの年の順に並べました。大陸別のページも同じ順です。ミッションごとに紹介、目標、攻略のコツをゲーム内の文面のまま載せています。',
  '{n} 个战役、{m} 个任务，按各战役所述时代的起始年份排列，各大洲页面也按同样顺序。每个任务的简介、目标与攻略要点均照录游戏原文。',
  '{n} campagnes et {m} missions, classées selon l’année où commence chaque campagne. Les pages par continent suivent le même ordre. Chaque mission reprend son exposé, ses objectifs et ses conseils tels que le jeu les donne.',
  '{n} Kampagnen und {m} Missionen, geordnet nach dem Jahr, in dem die jeweilige Kampagne beginnt. Die Kontinentseiten folgen derselben Reihenfolge. Jede Mission führt Einweisung, Ziele und Tipps so auf, wie das Spiel sie nennt.')
T('camp_cont', '대륙', 'Continent', 'Continente', '大陸', '大洲', 'Continent', 'Kontinent')
T('camp_chrono', '시간순 전체 목록', 'All campaigns in chronological order', 'Todas las campañas por orden cronológico', '年代順の全キャンペーン', '按时间顺序排列的全部战役', 'Toutes les campagnes par ordre chronologique', 'Alle Kampagnen in zeitlicher Reihenfolge')
T('camp_bycont', '대륙별 쪽', 'Pages by continent', 'Páginas por continente', '大陸別ページ', '各大洲页面', 'Pages par continent', 'Seiten nach Kontinent')
T('camp_rules', '캠페인 규칙', 'Campaign rules', 'Reglas de campaña', 'キャンペーンのルール', '战役规则', 'Règles de campagne', 'Kampagnenregeln')
T('camp_rules1', '임무마다 지도와 시작 지점이 정해져 있어 같은 임무는 늘 같은 지형에서 시작합니다. 인구 한도는 200, 게임 속도는 1배이며 난이도만 고릅니다. 표준 정복 승리는 꺼져 있고, 필수 목표를 모두 이루면 승리합니다.',
  'Each mission has a fixed map and start points, so a mission always begins on the same terrain. The population limit is 200 and the speed ×1; only the difficulty is chosen. Standard conquest victory is off: you win by completing every required objective.',
  'Cada misión tiene mapa y puntos de inicio fijos, así que siempre empieza en el mismo terreno. El límite de población es 200 y la velocidad ×1; solo se elige la dificultad. La victoria por conquista estándar está desactivada: se gana cumpliendo todos los objetivos obligatorios.',
  'ミッションごとにマップと開始地点が決まっており、同じミッションは常に同じ地形で始まります。人口上限は200、ゲーム速度は1倍で、選べるのは難易度だけです。通常の征服勝利は無効で、必須目標をすべて達成すると勝利です。',
  '每个任务的地图和出生点固定，同一任务总在相同地形上开始。人口上限 200，速度 1 倍，只可选择难度。常规征服胜利关闭，完成全部必要目标即获胜。',
  'Chaque mission a une carte et des points de départ fixes : elle commence donc toujours sur le même terrain. La limite de population est de 200 et la vitesse ×1 ; seule la difficulté se choisit. La victoire par conquête standard est désactivée : on gagne en accomplissant tous les objectifs obligatoires.',
  'Jede Mission hat eine feste Karte und feste Startpunkte, beginnt also immer auf demselben Gelände. Bevölkerungslimit 200, Tempo ×1; gewählt wird nur der Schwierigkeitsgrad. Der normale Eroberungssieg ist aus: Gewonnen wird durch Erfüllen aller Pflichtziele.')
T('camp_rules2', '목표 표시: ◆ 필수, ◇ 선택(이루지 않아도 승리), ♥ 보호(잃으면 실패). "나중에 공개"는 앞선 목표를 이뤄야 드러나는 목표입니다.',
  'Objective marks: ◆ required, ◇ optional (not needed to win), ♥ protect (losing it fails the mission). “Revealed later” marks objectives that appear once an earlier one is done.',
  'Marcas de objetivos: ◆ obligatorio, ◇ opcional (no hace falta para ganar), ♥ proteger (perderlo supone fracasar). «Se revela después» indica objetivos que aparecen al cumplir uno anterior.',
  '目標の記号: ◆ 必須、◇ 任意(達成しなくても勝利)、♥ 保護(失うと失敗)。「後で公開」は前の目標を達成すると現れる目標です。',
  '目标标记：◆ 必要，◇ 可选（不完成也能获胜），♥ 保护（失去即失败）。“稍后公开”指完成前置目标后才出现的目标。',
  'Marques des objectifs : ◆ obligatoire, ◇ facultatif (inutile pour gagner), ♥ à protéger (le perdre fait échouer la mission). « Révélé plus tard » signale les objectifs qui apparaissent une fois un précédent accompli.',
  'Zielmarken: ◆ Pflicht, ◇ optional (zum Sieg nicht nötig), ♥ schützen (Verlust bedeutet Scheitern). „Später enthüllt“ kennzeichnet Ziele, die erst nach einem früheren Ziel erscheinen.')
T('camp_index', '캠페인 목록', 'Campaign list', 'Lista de campañas', 'キャンペーン一覧', '战役列表', 'Liste des campagnes', 'Kampagnenliste')
T('missions', '임무', 'Missions', 'Misiones', 'ミッション', '任务', 'Missions', 'Missionen')
T('missions_n', '임무 {n}개', '{n} missions', '{n} misiones', 'ミッション {n}', '{n} 个任务', '{n} missions', '{n} Missionen')
T('civ', '문명', 'Civilisation', 'Civilización', '文明', '文明', 'Civilisation', 'Zivilisation')
T('era', '시기', 'Period', 'Periodo', '時期', '时期', 'Période', 'Zeitraum')
T('brief', '소개', 'Briefing', 'Introducción', '紹介', '简介', 'Exposé', 'Einweisung')
T('objectives', '목표', 'Objectives', 'Objetivos', '目標', '目标', 'Objectifs', 'Ziele')
T('tips', '공략 요령', 'Tips', 'Consejos', '攻略のコツ', '攻略要点', 'Conseils', 'Tipps')
T('optional', '선택', 'optional', 'opcional', '任意', '可选', 'facultatif', 'optional')
T('later', '나중에 공개', 'revealed later', 'se revela después', '後で公開', '稍后公开', 'révélé plus tard', 'später enthüllt')
T('protect', '보호', 'protect', 'proteger', '保護', '保护', 'à protéger', 'schützen')
T('allies', '아군', 'Allies', 'Aliados', '味方', '友军', 'Alliés', 'Verbündete')
T('enemies', '적', 'Enemies', 'Enemigos', '敵', '敌军', 'Ennemis', 'Gegner')
T('neutrals', '중립', 'Neutral', 'Neutrales', '中立', '中立', 'Neutres', 'Neutral')
T('start_age', '시작 시대', 'Starting age', 'Edad inicial', '開始時代', '初始时代', 'Âge de départ', 'Startzeitalter')
T('map_size', '지도 크기', 'Map size', 'Tamaño del mapa', 'マップサイズ', '地图大小', 'Taille de la carte', 'Kartengröße')
T('camp_hist', '캠페인은 역사 기록을 바탕으로 한 게임의 시나리오이며, 인물과 지명은 게임에 실린 표기입니다.',
  'The campaigns are the game’s scenarios based on the historical record; persons and places are named as in the game.',
  'Las campañas son escenarios del juego basados en el registro histórico; las personas y los lugares se nombran como en el juego.',
  'キャンペーンは歴史記録に基づくゲームのシナリオで、人名と地名はゲーム内の表記です。',
  '战役是游戏依据史料编写的剧本，人名和地名沿用游戏中的写法。',
  'Les campagnes sont des scénarios du jeu fondés sur les sources historiques ; personnes et lieux sont nommés comme dans le jeu.',
  'Die Kampagnen sind Szenarien des Spiels auf Grundlage der historischen Überlieferung; Personen und Orte heißen wie im Spiel.')

# ---------------------------------------------------------------- reference
T('ref_lead', '유닛, 건물, 연구, 지도의 수치를 모았습니다. 표 위의 입력란으로 이름이나 분류를 걸러 볼 수 있습니다.',
  'Figures for units, buildings, research and maps. Use the box above the tables to filter by name or type.',
  'Cifras de unidades, edificios, investigaciones y mapas. Usa el cuadro sobre las tablas para filtrar por nombre o tipo.',
  'ユニット、建物、研究、マップの数値を集めました。表の上の入力欄で名前や分類を絞り込めます。',
  '汇集单位、建筑、研究和地图的数值。可用表格上方的输入框按名称或类别筛选。',
  'Chiffres des unités, bâtiments, recherches et cartes. Utilisez le champ au-dessus des tableaux pour filtrer par nom ou type.',
  'Zahlen zu Einheiten, Gebäuden, Forschung und Karten. Über das Feld oberhalb der Tabellen lässt sich nach Name oder Typ filtern.')
T('units', '유닛', 'Units', 'Unidades', 'ユニット', '单位', 'Unités', 'Einheiten')
T('units_note', '기본 수치입니다. 문명 보너스와 연구는 반영하지 않았습니다. 사용 문명 수는 그 유닛이 생산 계열에 들어 있는 문명의 수입니다.',
  'Base figures, before civilisation bonuses and research. “Used by” is the number of civilisations with the unit in a production line.',
  'Cifras base, sin bonificaciones de civilización ni investigaciones. «Usada por» es el número de civilizaciones que tienen la unidad en una línea de producción.',
  '基本数値です。文明ボーナスと研究は反映していません。「使用文明数」はそのユニットを生産系列に持つ文明の数です。',
  '均为基础数值，未计入文明加成与研究。“使用文明数”指生产序列中包含该单位的文明数量。',
  'Chiffres de base, avant bonus de civilisation et recherches. « Utilisée par » indique le nombre de civilisations ayant l’unité dans une ligne de production.',
  'Grundwerte ohne Zivilisationsboni und Forschung. „Genutzt von“ nennt die Zahl der Zivilisationen, die die Einheit in einer Produktionslinie haben.')
T('used_by', '사용 문명 수', 'Used by', 'Usada por', '使用文明数', '使用文明数', 'Utilisée par', 'Genutzt von')
T('buildings', '건물', 'Buildings', 'Edificios', '建物', '建筑', 'Bâtiments', 'Gebäude')
T('techs', '연구', 'Research', 'Investigaciones', '研究', '研究', 'Recherches', 'Forschung')
T('maps', '지도', 'Maps', 'Mapas', 'マップ', '地图', 'Cartes', 'Karten')
T('maps_note', '설정 화면의 지도 목록입니다. 특성 칸은 지도 정의에 켜져 있는 표시입니다.', 'The map list of the setup screen. The traits column shows the flags set in each map’s definition.', 'La lista de mapas de la pantalla de configuración. La columna de rasgos muestra los indicadores activos en la definición de cada mapa.', '設定画面のマップ一覧です。特性の列はマップ定義で有効になっているフラグです。', '设置界面中的地图列表。“特性”一栏为各地图定义中开启的标志。', 'La liste des cartes de l’écran de réglages. La colonne « traits » indique les options activées dans la définition de chaque carte.', 'Die Kartenliste des Einstellungsbildschirms. Die Spalte „Merkmale“ zeigt die in der Kartendefinition gesetzten Schalter.')
T('traits', '특성', 'Traits', 'Rasgos', '特性', '特性', 'Traits', 'Merkmale')
T('f_naval', '물로 갈린 지도', 'divided by water', 'dividido por agua', '水で分断', '被水域分隔', 'coupée par l’eau', 'durch Wasser geteilt')
T('f_island', '플레이어마다 섬', 'one island per player', 'una isla por jugador', 'プレイヤーごとに島', '每人一岛', 'une île par joueur', 'eine Insel je Spieler')
T('f_nomad', '본진 건물 없이 시작', 'no starting base building', 'sin edificio base inicial', '本拠の建物なしで開始', '开局无基地建筑', 'sans bâtiment de base au départ', 'ohne Basisgebäude zu Beginn')
T('f_nolink', '숲으로 막힘', 'closed by forest', 'cerrado por bosque', '森で閉鎖', '被森林封闭', 'fermée par la forêt', 'durch Wald geschlossen')
T('f_real', '실제 지형', 'real terrain', 'terreno real', '実在地形', '真实地形', 'terrain réel', 'echtes Gelände')
T('f_tac', '전술 전투 가능', 'tactical combat', 'combate táctico', '戦術戦闘可', '可用于战术战斗', 'combat tactique', 'taktisches Gefecht')
T('military', '군사 건물', 'military', 'militar', '軍事施設', '军事建筑', 'militaire', 'militärisch')
T('on_water', '물 위에 건설', 'built on water', 'se construye en el agua', '水上に建設', '建于水上', 'construit sur l’eau', 'auf Wasser gebaut')

# ---------------------------------------------------------------- The Colliding Worlds
T('cw_lead', 'SF와 판타지 진영이 맞붙는 실시간 전략 게임입니다. 일꾼으로 네 가지 자원을 모아 기술 레벨을 올리고, 보병·기갑·항공·함선과 영웅을 조합해 싸웁니다.',
  'A real-time strategy game of science-fiction and fantasy factions: gather four resources with workers, raise your tech level and fight with a mix of infantry, armour, aircraft, ships and heroes.',
  'Un juego de estrategia en tiempo real con facciones de ciencia ficción y fantasía: recoge cuatro recursos con trabajadores, sube tu nivel tecnológico y combate combinando infantería, blindados, aviación, naves y héroes.',
  'SFとファンタジーの陣営がぶつかるリアルタイムストラテジーです。労働者で4種の資源を集めて技術レベルを上げ、歩兵・機甲・航空・艦船と英雄を組み合わせて戦います。',
  '科幻与奇幻阵营交锋的即时战略游戏：用工人采集四种资源、提升科技等级，组合步兵、装甲、空军、舰船与英雄作战。',
  'Un jeu de stratégie en temps réel opposant factions de science-fiction et de fantasy : récoltez quatre ressources avec vos ouvriers, montez de niveau technologique et combattez en combinant infanterie, blindés, aviation, navires et héros.',
  'Ein Echtzeit-Strategiespiel mit Science-Fiction- und Fantasy-Fraktionen: Mit Arbeitern vier Rohstoffe sammeln, die Technologiestufe erhöhen und mit Infanterie, Panzern, Fliegern, Schiffen und Helden kämpfen.')
T('n_factions', '진영', 'Factions', 'Facciones', '陣営', '阵营', 'Factions', 'Fraktionen')
T('n_factions_v', '{n}개 (SF {a} · 판타지 {b} · 양쪽 모두 {c})', '{n} ({a} science fiction · {b} fantasy · {c} in both)', '{n} ({a} de ciencia ficción · {b} de fantasía · {c} en ambas)', '{n}(SF {a} · ファンタジー {b} · 両方 {c})', '{n}（科幻 {a} · 奇幻 {b} · 两边皆可 {c}）', '{n} ({a} science-fiction · {b} fantasy · {c} dans les deux)', '{n} ({a} Science-Fiction · {b} Fantasy · {c} in beiden)')
T('n_cw_units', '유닛', 'Units', 'Unidades', 'ユニット', '单位', 'Unités', 'Einheiten')
T('n_cw_camp', '캠페인 모드', 'Campaign modes', 'Modos de campaña', 'キャンペーンモード', '战役模式', 'Modes de campagne', 'Kampagnenmodi')
T('families', '진영 계열', 'Faction families', 'Familias de facciones', '陣営系統', '阵营系别', 'Familles de factions', 'Fraktionsfamilien')
T('fam_sf', 'SF', 'Science fiction', 'Ciencia ficción', 'SF', '科幻', 'Science-fiction', 'Science-Fiction')
T('fam_fantasy', '판타지', 'Fantasy', 'Fantasía', 'ファンタジー', '奇幻', 'Fantasy', 'Fantasy')
T('fam_both', 'SF·판타지 공통', 'Both families', 'Ambas familias', 'SF・ファンタジー共通', '科幻与奇幻通用', 'Les deux familles', 'Beide Familien')
T('levels', '기술 레벨', 'Tech levels', 'Niveles tecnológicos', '技術レベル', '科技等级', 'Niveaux technologiques', 'Technologiestufen')
T('levels_note', '기술 레벨은 네 단계입니다. 올리면 새 건물과 유닛, 연구가 열립니다.', 'There are four tech levels. Each one unlocks new buildings, units and research.', 'Hay cuatro niveles tecnológicos. Cada uno desbloquea nuevos edificios, unidades e investigaciones.', '技術レベルは4段階です。上げると新しい建物、ユニット、研究が解禁されます。', '科技等级共四级，提升后可解锁新的建筑、单位和研究。', 'Il y a quatre niveaux technologiques. Chacun débloque de nouveaux bâtiments, unités et recherches.', 'Es gibt vier Technologiestufen. Jede schaltet neue Gebäude, Einheiten und Forschung frei.')
T('factions_lead', '진영 {n}개를 계열과 진영군으로 묶었습니다. 이름을 누르면 병종 표가 있는 상세 문서로 갑니다.',
  'All {n} factions, grouped by family and faction group. Follow a name for the detailed page with its unit table.',
  'Las {n} facciones, agrupadas por familia y grupo. Pulsa un nombre para ver la página detallada con su tabla de unidades.',
  '陣営 {n} を系統と陣営グループでまとめました。名前を選ぶとユニット表のある詳細ページへ移動します。',
  '全部 {n} 个阵营，按系别与阵营组归类。点击名称可前往带单位表的详细页面。',
  'Les {n} factions, regroupées par famille et par groupe. Suivez un nom pour ouvrir la page détaillée avec son tableau d’unités.',
  'Alle {n} Fraktionen, nach Familie und Fraktionsgruppe geordnet. Ein Klick auf den Namen führt zur Detailseite mit der Einheitentabelle.')
T('group', '진영군', 'Faction group', 'Grupo de facciones', '陣営グループ', '阵营组', 'Groupe de factions', 'Fraktionsgruppe')
T('group_lead', '진영군 «{g}»에 속한 진영 {n}개입니다.', 'The {n} factions of the “{g}” group.', 'Las {n} facciones del grupo «{g}».', '陣営グループ「{g}」に属する陣営 {n} です。', '“{g}”阵营组的 {n} 个阵营。', 'Les {n} factions du groupe « {g} ».', 'Die {n} Fraktionen der Gruppe „{g}“.')
T('family', '계열', 'Family', 'Familia', '系統', '系别', 'Famille', 'Familie')
T('fac_bonuses', '진영 보너스', 'Faction bonuses', 'Bonificaciones de facción', '陣営ボーナス', '阵营加成', 'Bonus de faction', 'Fraktionsboni')
T('doctrines', '고유 연구', 'Faction research', 'Investigaciones de facción', '固有研究', '阵营研究', 'Recherches de faction', 'Fraktionsforschung')
T('tierup', '기술 레벨 올리기 조건', 'Tech level-up requirements', 'Requisitos para subir de nivel tecnológico', '技術レベルを上げる条件', '提升科技等级的条件', 'Conditions pour monter de niveau technologique', 'Voraussetzungen für den Stufenaufstieg')
T('tierup_note', '다음 기술 레벨로 올리려면 표의 연구를 모두 마치고 건물 조건도 채워야 합니다. 연구는 적힌 건물에서 합니다.',
  'To advance to the next tech level, finish every research listed and meet the building condition. Each research is done at the building named.',
  'Para subir al siguiente nivel tecnológico, completa todas las investigaciones indicadas y cumple la condición de edificios. Cada investigación se hace en el edificio indicado.',
  '次の技術レベルへ上げるには、表の研究をすべて終え、建物の条件も満たす必要があります。研究は記載の建物で行います。',
  '要升到下一科技等级，须完成表中列出的全部研究，并满足建筑条件。每项研究都在所列建筑中进行。',
  'Pour passer au niveau technologique suivant, terminez toutes les recherches indiquées et remplissez la condition de bâtiments. Chaque recherche se fait dans le bâtiment indiqué.',
  'Für die nächste Technologiestufe müssen alle aufgeführten Forschungen abgeschlossen und die Gebäudebedingung erfüllt sein. Jede Forschung erfolgt im genannten Gebäude.')
T('tierup_col_res', '필요 연구', 'Required research', 'Investigación necesaria', '必要な研究', '所需研究', 'Recherche requise', 'Benötigte Forschung')
T('tierup_col_bld', '필요 건물', 'Required buildings', 'Edificios necesarios', '必要な建物', '所需建筑', 'Bâtiments requis', 'Benötigte Gebäude')
T('tierup_res', '{b}에서 {r} 연구', 'Research {r} at {b}', 'Investigar {r} en {b}', '{b}で{r}を研究', '在{b}研究{r}', 'Rechercher {r} dans {b}', '{r} in {b} erforschen')
T('tierup_res_nob', '{r} 연구', 'Research {r}', 'Investigar {r}', '{r}を研究', '研究{r}', 'Rechercher {r}', '{r} erforschen')
T('tierup_two', '다음 중 2개 필요: {x}', 'Requires 2 of these: {x}', 'Se necesitan 2 de estos: {x}', '次のうち2つが必要: {x}', '需要以下其中2个：{x}', '2 de ceux-ci requis : {x}', '2 davon erforderlich: {x}')
T('tierup_one', '{x} 하나 필요', 'Requires a single {x}', 'Se necesita uno solo: {x}', '{x}1つが必要', '需要一座{x}', 'Un seul requis : {x}', 'Ein einzelnes {x} nötig')
T('tierup_or', '또는 {x} 하나', 'or a single {x}', 'o bien uno solo: {x}', 'または{x}1つ', '或一座{x}', 'ou un seul : {x}', 'oder ein einzelnes {x}')
T('supers', '전략 능력', 'Strategic powers', 'Poderes estratégicos', '戦略能力', '战略能力', 'Pouvoirs stratégiques', 'Strategische Fähigkeiten')
T('cooldown', '재사용(초)', 'Cooldown (s)', 'Reutilización (s)', '再使用(秒)', '冷却(秒)', 'Rechargement (s)', 'Abklingzeit (s)')
T('damage', '피해', 'Damage', 'Daño', 'ダメージ', '伤害', 'Dégâts', 'Schaden')
T('radius', '반경', 'Radius', 'Radio', '半径', '半径', 'Rayon', 'Radius')
T('fac_blds', '건물 이름', 'Building names', 'Nombres de edificios', '建物名', '建筑名称', 'Noms des bâtiments', 'Gebäudenamen')
T('fac_blds_note', '진영마다 같은 기능의 건물을 다른 이름으로 부릅니다. 괄호 안은 공통 건물 이름입니다.', 'Factions call buildings with the same function by different names; the common name is in brackets.', 'Cada facción llama de forma distinta a edificios con la misma función; el nombre común va entre paréntesis.', '陣営ごとに同じ機能の建物を別の名前で呼びます。括弧内は共通の建物名です。', '各阵营对功能相同的建筑有不同称呼，括号内为通用名称。', 'Les factions nomment différemment des bâtiments de même fonction ; le nom commun est entre parenthèses.', 'Fraktionen nennen Gebäude gleicher Funktion unterschiedlich; der allgemeine Name steht in Klammern.')
T('role', '역할', 'Role', 'Función', '役割', '定位', 'Rôle', 'Rolle')
T('abilities', '능력', 'Abilities', 'Habilidades', '能力', '技能', 'Capacités', 'Fähigkeiten')
T('tag_hero', '영웅', 'hero', 'héroe', '英雄', '英雄', 'héros', 'Held')
T('tag_air', '비행', 'flying', 'volador', '飛行', '飞行', 'volant', 'fliegend')
T('tag_aa', '대공', 'anti-air', 'antiaéreo', '対空', '防空', 'antiaérien', 'Flugabwehr')
T('tag_relics', '유물 {n}개 필요', 'needs {n} relics', 'requiere {n} reliquias', '聖遺物 {n} 個が必要', '需要 {n} 件圣物', 'exige {n} reliques', 'benötigt {n} Relikte')
T('tag_passive', '지속', 'passive', 'pasiva', '常時', '被动', 'passif', 'passiv')
T('mix', '병종 구성', 'Unit mix', 'Composición de unidades', '兵種構成', '兵种构成', 'Composition', 'Einheitenmix')
T('rc_inf', '보병', 'infantry', 'infantería', '歩兵', '步兵', 'infanterie', 'Infanterie')
T('rc_support', '지원(술사·의무·탐지)', 'support (casters, medics, detectors)', 'apoyo (hechiceros, médicos, detectores)', '支援(術者・衛生・探知)', '支援（术士、医疗、侦测）', 'soutien (lanceurs, soigneurs, détecteurs)', 'Unterstützung (Zauberer, Sanitäter, Aufklärer)')
T('rc_fast', '기동(정찰·기승·경차량)', 'mobile (scouts, mounted, light vehicles)', 'móviles (exploradores, monturas, vehículos ligeros)', '機動(偵察・騎乗・軽車両)', '机动（侦察、骑乘、轻型载具）', 'mobiles (éclaireurs, montés, véhicules légers)', 'beweglich (Späher, Berittene, leichte Fahrzeuge)')
T('rc_armor', '기갑', 'armour', 'blindados', '機甲', '装甲', 'blindés', 'Panzer')
T('rc_arty', '포격', 'artillery', 'artillería', '砲撃', '炮兵', 'artillerie', 'Artillerie')
T('rc_air', '항공', 'aircraft', 'aviación', '航空', '空军', 'aviation', 'Flieger')
T('rc_naval', '함선', 'ships', 'naves', '艦船', '舰船', 'navires', 'Schiffe')
T('rc_hero', '영웅', 'heroes', 'héroes', '英雄', '英雄', 'héros', 'Helden')
T('rc_eco', '경제', 'economy', 'economía', '経済', '经济', 'économie', 'Wirtschaft')
T('fh_strong', '같은 계열 진영들과 견줘 병종 수가 많은 분야: {x}.', 'More unit types than most factions of its family in: {x}.', 'Más tipos de unidad que la mayoría de facciones de su familia en: {x}.', '同じ系統の陣営と比べて兵種が多い分野: {x}。', '兵种数量多于同系别多数阵营的领域：{x}。', 'Plus de types d’unités que la plupart des factions de sa famille en : {x}.', 'Mehr Einheitentypen als die meisten Fraktionen der Familie bei: {x}.')
T('fh_weak', '병종 수가 적거나 없는 분야: {x}.', 'Few or no unit types in: {x}.', 'Pocos o ningún tipo de unidad en: {x}.', '兵種が少ない、または無い分野: {x}。', '兵种较少或缺失的领域：{x}。', 'Peu ou pas de types d’unités en : {x}.', 'Wenige oder keine Einheitentypen bei: {x}.')
T('fh_aa', '공중 표적을 공격할 수 있는 유닛: {n}종.', 'Units able to attack air targets: {n}.', 'Unidades capaces de atacar objetivos aéreos: {n}.', '空中目標を攻撃できるユニット: {n} 種。', '可攻击空中目标的单位：{n} 种。', 'Unités capables d’attaquer des cibles aériennes : {n}.', 'Einheiten, die Luftziele angreifen können: {n}.')
T('fh_noaa', '공중 표적을 공격할 수 있는 유닛이 없습니다. 대공은 방어 건물에 맡겨야 합니다.', 'No unit can attack air targets; air defence has to come from defensive buildings.', 'Ninguna unidad puede atacar objetivos aéreos; la defensa antiaérea depende de los edificios defensivos.', '空中目標を攻撃できるユニットがありません。対空は防衛施設に頼ることになります。', '没有可攻击空中目标的单位，防空只能依靠防御建筑。', 'Aucune unité ne peut attaquer les cibles aériennes ; la défense antiaérienne repose sur les bâtiments défensifs.', 'Keine Einheit kann Luftziele angreifen; die Luftabwehr muss von Verteidigungsgebäuden kommen.')
T('fh_tough', '가장 튼튼한 유닛: {x} (체력 {n}).', 'Toughest unit: {x} ({n} HP).', 'Unidad más resistente: {x} ({n} PV).', '最も頑丈なユニット: {x}(体力 {n})。', '最耐打的单位：{x}（生命 {n}）。', 'Unité la plus résistante : {x} ({n} PV).', 'Robusteste Einheit: {x} ({n} LP).')
T('fh_reach', '사거리가 가장 긴 유닛: {x} (사거리 {n}).', 'Longest-ranged unit: {x} (range {n}).', 'Unidad de mayor alcance: {x} (alcance {n}).', '最も射程の長いユニット: {x}(射程 {n})。', '射程最远的单位：{x}（射程 {n}）。', 'Unité à la plus longue portée : {x} (portée {n}).', 'Einheit mit der größten Reichweite: {x} (Reichweite {n}).')
T('fh_fast', '가장 빠른 지상 유닛: {x} (속도 {n}).', 'Fastest ground unit: {x} (speed {n}).', 'Unidad terrestre más rápida: {x} (velocidad {n}).', '最も速い地上ユニット: {x}(速度 {n})。', '最快的地面单位：{x}（速度 {n}）。', 'Unité terrestre la plus rapide : {x} (vitesse {n}).', 'Schnellste Bodeneinheit: {x} (Tempo {n}).')
T('fh_heroes', '영웅 {n}종, 능력을 가진 유닛 {m}종.', '{n} heroes; {m} units with abilities.', '{n} héroes; {m} unidades con habilidades.', '英雄 {n} 種、能力を持つユニット {m} 種。', '英雄 {n} 种，拥有技能的单位 {m} 种。', '{n} héros ; {m} unités dotées de capacités.', '{n} Helden; {m} Einheiten mit Fähigkeiten.')
T('cw_units_note', '기본 수치입니다. 진영 보너스와 연구는 반영하지 않았습니다. 능력 칸은 게임의 능력 설명 첫 줄입니다.',
  'Base figures, before faction bonuses and research. The abilities column gives the first line of the game’s ability description.',
  'Cifras base, sin bonificaciones de facción ni investigaciones. La columna de habilidades recoge la primera línea de la descripción del juego.',
  '基本数値です。陣営ボーナスと研究は反映していません。能力の列はゲーム内の能力説明の1行目です。',
  '均为基础数值，未计入阵营加成与研究。“技能”一栏为游戏内技能说明的首行。',
  'Chiffres de base, avant bonus de faction et recherches. La colonne des capacités reprend la première ligne de la description du jeu.',
  'Grundwerte ohne Fraktionsboni und Forschung. Die Spalte „Fähigkeiten“ zeigt die erste Zeile der Beschreibung im Spiel.')
T('cw_ref_lead', '역할별 기본 수치, 공통 연구, 지도와 행성 환경을 모았습니다.', 'Base figures by role, the shared research, and the maps and planetary environments.', 'Cifras base por función, las investigaciones comunes y los mapas y entornos planetarios.', '役割別の基本数値、共通研究、マップと惑星環境を集めました。', '汇集各定位的基础数值、通用研究以及地图与行星环境。', 'Chiffres de base par rôle, recherches communes, cartes et environnements planétaires.', 'Grundwerte je Rolle, gemeinsame Forschung sowie Karten und Planetenumgebungen.')
T('roles', '역할별 기본 수치', 'Base figures by role', 'Cifras base por función', '役割別の基本数値', '各定位基础数值', 'Chiffres de base par rôle', 'Grundwerte je Rolle')
T('roles_note', '모든 유닛은 아래 역할 틀에서 출발하고, 유닛마다 위력 계수와 개별 수치로 조정됩니다. 유닛별 실제 수치는 진영 문서에 있습니다.',
  'Every unit starts from one of these role templates and is then adjusted by its power factor and individual values. Actual figures per unit are on the faction pages.',
  'Toda unidad parte de una de estas plantillas de función y luego se ajusta con su factor de potencia y valores propios. Las cifras reales de cada unidad están en las páginas de facción.',
  'すべてのユニットは下の役割テンプレートから出発し、ユニットごとの出力係数と個別数値で調整されます。ユニット別の実際の数値は陣営ページにあります。',
  '所有单位都以下列定位模板为基础，再按各自的强度系数和个别数值调整。各单位的实际数值见阵营页面。',
  'Chaque unité part de l’un de ces gabarits de rôle, puis est ajustée par son facteur de puissance et ses valeurs propres. Les chiffres réels par unité figurent sur les pages de faction.',
  'Jede Einheit geht von einer dieser Rollenvorlagen aus und wird dann über ihren Stärkefaktor und Einzelwerte angepasst. Die tatsächlichen Werte je Einheit stehen auf den Fraktionsseiten.')
T('shared_techs', '공통 연구', 'Shared research', 'Investigaciones comunes', '共通研究', '通用研究', 'Recherches communes', 'Gemeinsame Forschung')
T('base_blds', '공통 건물', 'Common buildings', 'Edificios comunes', '共通の建物', '通用建筑', 'Bâtiments communs', 'Allgemeine Gebäude')
T('base_blds_note', '건물 수치는 모든 진영이 같고 이름만 다릅니다.', 'Building figures are the same for every faction; only the names differ.', 'Las cifras de los edificios son iguales para todas las facciones; solo cambian los nombres.', '建物の数値は全陣営で同じで、名前だけが異なります。', '各阵营的建筑数值相同，只是名称不同。', 'Les chiffres des bâtiments sont identiques pour toutes les factions ; seuls les noms changent.', 'Die Gebäudewerte sind bei allen Fraktionen gleich; nur die Namen unterscheiden sich.')
T('planets', '행성 환경', 'Planetary environments', 'Entornos planetarios', '惑星環境', '行星环境', 'Environnements planétaires', 'Planetenumgebungen')
T('users', '보유 진영 수', 'Factions with it', 'Facciones que lo tienen', '保有陣営数', '拥有的阵营数', 'Factions qui l’ont', 'Fraktionen mit Zugang')

# conquest campaign and city management
T('cq_lead', '충돌하는 세계의 캠페인은 정해진 임무 목록이 아니라, 지도 위에서 구역을 넓혀 가는 정복 모드 두 가지입니다. 두 모드 모두 도시 경영과 구역 전투를 함께 진행하며 진행 상황은 따로 저장됩니다.',
  'The campaign of The Colliding Worlds is not a fixed list of missions but two conquest modes in which you expand region by region across a map. Both combine city management with battles over regions, and each keeps its own saves.',
  'La campaña de The Colliding Worlds no es una lista fija de misiones, sino dos modos de conquista en los que te expandes región a región por un mapa. Ambos combinan gestión de ciudades y batallas por regiones, y cada uno guarda su progreso por separado.',
  '「The Colliding Worlds」のキャンペーンは決まったミッションの一覧ではなく、地図上で区域を広げていく2つの征服モードです。どちらも都市経営と区域戦闘を並行して進め、進行状況は別々に保存されます。',
  '《The Colliding Worlds》的战役不是固定的任务列表，而是两种在地图上逐区扩张的征服模式。两者都把城市经营与区域战斗结合在一起，进度分别保存。',
  'La campagne de The Colliding Worlds n’est pas une liste fixe de missions, mais deux modes de conquête où l’on s’étend région par région sur une carte. Tous deux mêlent gestion des villes et batailles pour les régions, et chacun a ses propres sauvegardes.',
  'Die Kampagne von The Colliding Worlds ist keine feste Missionsliste, sondern besteht aus zwei Eroberungsmodi, in denen man sich Region für Region über eine Karte ausbreitet. Beide verbinden Stadtverwaltung mit Gefechten um Regionen und speichern getrennt.')
T('cq_modes', '캠페인 모드', 'Campaign modes', 'Modos de campaña', 'キャンペーンモード', '战役模式', 'Modes de campagne', 'Kampagnenmodi')
T('cq_setup', '새 캠페인 설정', 'New campaign options', 'Opciones de nueva campaña', '新規キャンペーンの設定', '新战役设置', 'Options de nouvelle campagne', 'Optionen für neue Kampagnen')
T('cq_setup1', '진영을 고르고 경쟁 진영 수(1~7)와 난이도를 정합니다. 은하 정복은 SF 계열 {sf}개, 대륙 정복은 판타지 계열 {fa}개 진영 가운데서 고릅니다.',
  'Pick your faction, the number of rivals (1–7) and the difficulty. Galaxy conquest draws on the {sf} science-fiction factions, continent conquest on the {fa} fantasy factions.',
  'Elige tu facción, el número de rivales (1–7) y la dificultad. La conquista galáctica usa las {sf} facciones de ciencia ficción; la continental, las {fa} de fantasía.',
  '陣営を選び、ライバル陣営数(1〜7)と難易度を決めます。銀河征服はSF系の {sf} 陣営、大陸征服はファンタジー系の {fa} 陣営から選びます。',
  '选择阵营、竞争阵营数量（1–7）和难度。银河征服从 {sf} 个科幻阵营中选择，大陆征服从 {fa} 个奇幻阵营中选择。',
  'Choisissez votre faction, le nombre de rivaux (1–7) et la difficulté. La conquête galactique puise dans les {sf} factions de science-fiction, la conquête continentale dans les {fa} factions de fantasy.',
  'Man wählt Fraktion, Zahl der Rivalen (1–7) und Schwierigkeitsgrad. Die Galaxis-Eroberung nutzt die {sf} Science-Fiction-Fraktionen, die Kontinent-Eroberung die {fa} Fantasy-Fraktionen.')
T('cq_setup2', '대륙 정복은 대륙 유형({kinds})과 영지 수({sizes})도 고릅니다.',
  'Continent conquest also asks for the continent type ({kinds}) and the number of domains ({sizes}).',
  'La conquista continental pide además el tipo de continente ({kinds}) y el número de dominios ({sizes}).',
  '大陸征服では大陸の種類({kinds})と領地数({sizes})も選びます。',
  '大陆征服还需选择大陆类型（{kinds}）和领地数量（{sizes}）。',
  'La conquête continentale demande aussi le type de continent ({kinds}) et le nombre de domaines ({sizes}).',
  'Die Kontinent-Eroberung fragt zusätzlich nach Kontinenttyp ({kinds}) und Zahl der Domänen ({sizes}).')
T('cq_map', '지도와 차례', 'Map and turns', 'Mapa y turnos', '地図とターン', '地图与回合', 'Carte et tours', 'Karte und Runden')
T('cq_map1', '은하 정복: 행성마다 구역이 4~7개이고 구역의 가치는 1~3입니다. 내 구역과 맞닿은 구역, 또는 내가 구역을 하나도 갖지 않은 행성 가운데 항로로 이어진 행성의 구역을 노릴 수 있습니다.',
  'Galaxy conquest: each planet has 4–7 regions, each worth 1–3. You may target a region bordering one of yours, or any region on a planet where you hold nothing yet if a lane links it to a planet where you do.',
  'Conquista galáctica: cada planeta tiene 4–7 regiones con valor 1–3. Puedes atacar una región contigua a una tuya, o cualquier región de un planeta donde aún no tienes nada si una ruta lo une a un planeta donde sí.',
  '銀河征服: 各惑星には区域が4〜7あり、区域の価値は1〜3です。自分の区域に隣接する区域、または自分の区域が1つもない惑星のうち航路でつながった惑星の区域を狙えます。',
  '银河征服：每颗行星有 4–7 个区域，区域价值为 1–3。可进攻与己方区域相邻的区域，或在尚无己方区域、但有航道与己方所在行星相连的行星上的任意区域。',
  'Conquête galactique : chaque planète compte 4 à 7 régions valant de 1 à 3. Vous pouvez viser une région voisine de l’une des vôtres, ou toute région d’une planète où vous ne possédez rien si une voie la relie à une planète où vous êtes présent.',
  'Galaxis-Eroberung: Jeder Planet hat 4–7 Regionen im Wert von 1–3. Angreifbar sind Regionen, die an eine eigene grenzen, oder beliebige Regionen eines Planeten, auf dem man noch nichts hält, sofern eine Route ihn mit einem eigenen Planeten verbindet.')
T('cq_map2', '차례를 넘기면 모든 도시의 경제가 한 번 계산되고, 교역이 이뤄지고, 컴퓨터 진영이 행동합니다. 내 구역이 공격받으면 방어전이 대기 목록에 오르며, 이를 처리하기 전에는 다음 차례로 넘어갈 수 없습니다.',
  'Ending a turn runs every city’s economy once, resolves trade and lets the computer factions act. An attack on one of your regions is queued as a defence battle, and the turn cannot advance until it is dealt with.',
  'Al terminar el turno se calcula una vez la economía de todas las ciudades, se resuelve el comercio y actúan las facciones de la IA. Un ataque a una región tuya queda en cola como batalla defensiva, y el turno no avanza hasta resolverla.',
  'ターンを終えると全都市の経済が1回計算され、交易が行われ、コンピューター陣営が行動します。自分の区域が攻撃されると防衛戦が待機リストに入り、これを処理するまで次のターンへ進めません。',
  '结束回合时，所有城市的经济结算一次，进行贸易，电脑阵营随后行动。己方区域遭到进攻时会排入防御战列表，处理之前无法进入下一回合。',
  'Terminer un tour calcule une fois l’économie de chaque ville, règle le commerce et fait agir les factions de l’IA. Une attaque contre l’une de vos régions est mise en attente comme bataille défensive, et le tour ne peut avancer tant qu’elle n’est pas réglée.',
  'Am Rundenende wird die Wirtschaft jeder Stadt einmal berechnet, der Handel abgewickelt, und die Computerfraktionen handeln. Ein Angriff auf eine eigene Region wird als Verteidigungsgefecht vorgemerkt; erst danach geht es in die nächste Runde.')
T('cq_win', '승리와 패배', 'Victory and defeat', 'Victoria y derrota', '勝利と敗北', '胜利与失败', 'Victoire et défaite', 'Sieg und Niederlage')
T('cq_win1', '모든 수도 구역을 차지하거나, 경쟁 진영이 모두 사라지거나, 전체 구역의 70% 이상을 차지하면 승리합니다. 구역을 모두 잃으면 패배합니다. 구역을 모두 잃은 진영은 지도에서 사라집니다.',
  'You win by holding every capital region, by outlasting every rival, or by holding at least 70% of all regions. You lose when you hold none. A faction with no regions left is removed from the map.',
  'Ganas si controlas todas las regiones capitales, si desaparecen todos los rivales o si controlas al menos el 70 % de todas las regiones. Pierdes si no te queda ninguna. La facción que se queda sin regiones desaparece del mapa.',
  'すべての首都区域を押さえる、ライバル陣営がすべて消える、または全区域の70%以上を押さえると勝利です。区域をすべて失うと敗北です。区域をすべて失った陣営は地図から消えます。',
  '占领全部首都区域、所有竞争阵营消失，或占有全部区域的 70% 以上即获胜。失去全部区域则失败。失去全部区域的阵营会从地图上消失。',
  'Vous gagnez en tenant toutes les régions capitales, en survivant à tous vos rivaux ou en tenant au moins 70 % de toutes les régions. Vous perdez quand il ne vous en reste aucune. Une faction sans région disparaît de la carte.',
  'Man gewinnt, wenn man alle Hauptstadtregionen hält, alle Rivalen verschwunden sind oder man mindestens 70 % aller Regionen besitzt. Wer keine Region mehr hält, verliert. Eine Fraktion ohne Regionen verschwindet von der Karte.')
T('cq_battle', '원정과 전투', 'Expeditions and battles', 'Expediciones y batallas', '遠征と戦闘', '远征与战斗', 'Expéditions et batailles', 'Feldzüge und Gefechte')
T('cq_battle1', '원정에는 예산, 병력, 함대가 듭니다: 주인 없는 구역은 예산 700·병력 6·함대 1, 다른 진영의 구역은 예산 850·병력 12·함대 3입니다. 다른 진영의 구역을 치려면 먼저 전쟁을 선포해야 합니다. 대륙 정복에서 육로로 이어진 영지는 함대가 필요 없습니다.',
  'An expedition costs money, army and fleet: 700 money, 6 army and 1 fleet against an unowned region; 850, 12 and 3 against another faction’s region, on which you must first declare war. In continent conquest a domain reachable overland needs no fleet.',
  'Una expedición cuesta dinero, ejército y flota: 700 de dinero, 6 de ejército y 1 de flota contra una región sin dueño; 850, 12 y 3 contra la de otra facción, a la que antes hay que declarar la guerra. En la conquista continental, un dominio accesible por tierra no requiere flota.',
  '遠征には予算、兵力、艦隊が必要です。主のいない区域は予算700・兵力6・艦隊1、他陣営の区域は予算850・兵力12・艦隊3です。他陣営の区域を攻めるには先に宣戦布告が必要です。大陸征服で陸路でつながった領地には艦隊が要りません。',
  '远征需要预算、兵力和舰队：无主区域为预算 700、兵力 6、舰队 1；其他阵营的区域为预算 850、兵力 12、舰队 3，且须先宣战。大陆征服中，陆路相连的领地不需要舰队。',
  'Une expédition coûte de l’argent, de l’armée et de la flotte : 700 d’argent, 6 d’armée et 1 de flotte contre une région sans maître ; 850, 12 et 3 contre celle d’une autre faction, à qui il faut d’abord déclarer la guerre. En conquête continentale, un domaine accessible par voie de terre ne demande aucune flotte.',
  'Ein Feldzug kostet Geld, Heer und Flotte: 700 Geld, 6 Heer und 1 Flotte gegen eine herrenlose Region; 850, 12 und 3 gegen die Region einer anderen Fraktion, der man zuvor den Krieg erklären muss. In der Kontinent-Eroberung braucht eine über Land erreichbare Domäne keine Flotte.')
T('cq_battle2', '전투는 직접 치르거나 자동으로 처리할 수 있습니다. 직접 치르는 전투는 그 행성 환경의 가장 작은 지도(한 변 96칸)에서 인구 한도 150의 일대일 정복전으로 열립니다. 시작 자원 단계는 내가 가진 구역 수 ÷ 4(최대 2단계)이고, 수도 구역 전투는 기술 레벨 2에서 시작합니다. 주인 없는 구역의 수비대는 난이도가 한 단계 낮습니다.',
  'A battle can be fought in person or resolved automatically. Fought in person, it is a one-on-one conquest match on the smallest map size (96 tiles a side) in that planet’s environment, with a population limit of 150. The starting-resources step is your number of regions ÷ 4 (at most step 2), and a battle for a capital starts at tech level 2. The garrison of an unowned region plays one difficulty step lower.',
  'Una batalla puede jugarse o resolverse automáticamente. Si se juega, es una partida de conquista uno contra uno en el tamaño de mapa más pequeño (96 casillas de lado) con el entorno de ese planeta y límite de población 150. El nivel de recursos iniciales es tu número de regiones ÷ 4 (máximo nivel 2), y la batalla por una capital empieza en el nivel tecnológico 2. La guarnición de una región sin dueño juega un nivel de dificultad por debajo.',
  '戦闘は自分でプレイするか自動で処理できます。自分でプレイする場合、その惑星環境の最小マップ(1辺96マス)で人口上限150の1対1の征服戦になります。初期資源の段階は自分の区域数 ÷ 4(最大2段階)で、首都区域の戦闘は技術レベル2から始まります。主のいない区域の守備隊は難易度が1段階低くなります。',
  '战斗可以亲自指挥，也可以自动结算。亲自指挥时，是在该行星环境的最小地图（边长 96 格）上进行的一对一征服战，人口上限 150。初始资源档位为己方区域数 ÷ 4（最高第 2 档），首都区域的战斗从科技等级 2 开始。无主区域守军的难度低一档。',
  'Une bataille peut être jouée ou résolue automatiquement. Jouée, c’est une partie de conquête en un contre un sur la plus petite taille de carte (96 cases de côté), dans l’environnement de la planète, avec une limite de population de 150. Le cran de ressources de départ vaut votre nombre de régions ÷ 4 (cran 2 au plus), et la bataille pour une capitale commence au niveau technologique 2. La garnison d’une région sans maître joue un cran de difficulté plus bas.',
  'Ein Gefecht lässt sich selbst spielen oder automatisch entscheiden. Selbst gespielt ist es eine Eins-gegen-eins-Eroberungspartie auf der kleinsten Kartengröße (96 Felder Kantenlänge) in der Umgebung des Planeten, Bevölkerungslimit 150. Die Stufe der Startrohstoffe ist die eigene Regionenzahl ÷ 4 (höchstens Stufe 2); ein Gefecht um eine Hauptstadt beginnt auf Technologiestufe 2. Die Besatzung einer herrenlosen Region spielt eine Schwierigkeitsstufe niedriger.')
T('cq_battle3', '자동 처리: 공격력 = (22 + 병력×0.35(병력 70까지) + 함대×2(함대 20까지)) × (1 + 산업 공학 단계×0.18). 방어력 = (10 + 병력×0.5 + 함대×1.8 + 방어 기지 수×12 + 인구×0.015 + 수도이면 8) × (1 + 산업 공학 단계×0.15). 공격력에 0.85~1.15의 무작위 배율을 곱한 값이 방어력 이상이면 공격이 성공합니다. 도시가 없는 구역의 방어력은 8 + 가치×2입니다.',
  'Automatic resolution: attack = (22 + army × 0.35 (army capped at 70) + fleet × 2 (fleet capped at 20)) × (1 + industrial engineering level × 0.18). Defence = (10 + army × 0.5 + fleet × 1.8 + defence bases × 12 + population × 0.015 + 8 for a capital) × (1 + industrial engineering level × 0.15). The attack succeeds if attack times a random factor of 0.85–1.15 is at least the defence. A region without a city defends with 8 + value × 2.',
  'Resolución automática: ataque = (22 + ejército × 0,35 (ejército hasta 70) + flota × 2 (flota hasta 20)) × (1 + nivel de ingeniería industrial × 0,18). Defensa = (10 + ejército × 0,5 + flota × 1,8 + bases de defensa × 12 + población × 0,015 + 8 si es capital) × (1 + nivel de ingeniería industrial × 0,15). El ataque tiene éxito si el ataque multiplicado por un factor aleatorio de 0,85–1,15 iguala o supera la defensa. Una región sin ciudad defiende con 8 + valor × 2.',
  '自動処理: 攻撃力 = (22 + 兵力×0.35(兵力は70まで) + 艦隊×2(艦隊は20まで)) × (1 + 産業工学の段階×0.18)。防御力 = (10 + 兵力×0.5 + 艦隊×1.8 + 防衛基地の数×12 + 人口×0.015 + 首都なら8) × (1 + 産業工学の段階×0.15)。攻撃力に0.85〜1.15の乱数倍率を掛けた値が防御力以上なら攻撃成功です。都市のない区域の防御力は 8 + 価値×2 です。',
  '自动结算：攻击力 = (22 + 兵力×0.35（兵力最多计 70）+ 舰队×2（舰队最多计 20）) × (1 + 工业工程等级×0.18)。防御力 = (10 + 兵力×0.5 + 舰队×1.8 + 防御基地数×12 + 人口×0.015 + 首都加 8) × (1 + 工业工程等级×0.15)。攻击力乘以 0.85–1.15 的随机系数后不低于防御力即进攻成功。没有城市的区域防御力为 8 + 价值×2。',
  'Résolution automatique : attaque = (22 + armée × 0,35 (armée plafonnée à 70) + flotte × 2 (flotte plafonnée à 20)) × (1 + niveau d’ingénierie industrielle × 0,18). Défense = (10 + armée × 0,5 + flotte × 1,8 + bases de défense × 12 + population × 0,015 + 8 pour une capitale) × (1 + niveau d’ingénierie industrielle × 0,15). L’attaque réussit si l’attaque multipliée par un facteur aléatoire de 0,85 à 1,15 atteint au moins la défense. Une région sans ville se défend avec 8 + valeur × 2.',
  'Automatische Entscheidung: Angriff = (22 + Heer × 0,35 (Heer höchstens 70) + Flotte × 2 (Flotte höchstens 20)) × (1 + Stufe Industrietechnik × 0,18). Verteidigung = (10 + Heer × 0,5 + Flotte × 1,8 + Verteidigungsbasen × 12 + Bevölkerung × 0,015 + 8 bei einer Hauptstadt) × (1 + Stufe Industrietechnik × 0,15). Der Angriff gelingt, wenn Angriff mal Zufallsfaktor 0,85–1,15 mindestens die Verteidigung erreicht. Eine Region ohne Stadt verteidigt mit 8 + Wert × 2.')
T('cq_battle4', '구역을 빼앗으면 그 도시는 인구가 15% 줄고 만족도가 45 이하로 떨어지며 병력과 함대가 0이 되고 건물이 손상됩니다. 주인 없는 구역을 차지하면 인구 80, 병력 3의 새 도시가 생깁니다.',
  'A captured city loses 15% of its population, its happiness is capped at 45, its army and fleet drop to 0 and its buildings are damaged. Taking an unowned region founds a new city with 80 population and 3 army.',
  'Una ciudad capturada pierde un 15 % de población, su felicidad queda limitada a 45, su ejército y su flota caen a 0 y sus edificios resultan dañados. Tomar una región sin dueño funda una ciudad nueva con 80 habitantes y 3 de ejército.',
  '区域を奪うと、その都市は人口が15%減り、満足度が45以下に下がり、兵力と艦隊が0になって建物が損傷します。主のいない区域を取ると、人口80・兵力3の新しい都市ができます。',
  '夺取区域后，该城市人口减少 15%，满意度被压到 45 以下，兵力与舰队归零，建筑受损。占领无主区域会建立一座人口 80、兵力 3 的新城市。',
  'Une ville capturée perd 15 % de sa population, son bonheur est plafonné à 45, son armée et sa flotte tombent à 0 et ses bâtiments sont endommagés. Prendre une région sans maître fonde une nouvelle ville de 80 habitants et 3 d’armée.',
  'Eine eroberte Stadt verliert 15 % ihrer Bevölkerung, ihre Zufriedenheit wird auf 45 begrenzt, Heer und Flotte fallen auf 0 und ihre Gebäude werden beschädigt. Die Einnahme einer herrenlosen Region gründet eine neue Stadt mit 80 Einwohnern und 3 Heer.')
T('cq_city', '도시 경영', 'City management', 'Gestión de ciudades', '都市経営', '城市经营', 'Gestion des villes', 'Stadtverwaltung')
T('cq_city1', '구역마다 도시가 하나 있고, 도시는 한 변 32칸의 필지로 이뤄집니다. 건물은 중앙 창고에서 도로로 이어져야 작동합니다. 차례마다 도시별로 다음 순서로 계산합니다: 건설·수리 진행 → 생산(식량, 광석) → 가공(합금, 소비재) → 소비 → 만족도 → 인구 증감 → 세금과 사업 수익 → 연구 점수 → 병력·함대 충원 → 유지비.',
  'Every region has one city, laid out on a grid of 32 × 32 lots. A building works only if roads connect it to the central warehouse. Each turn a city is worked through in this order: construction and repairs → production (food, ore) → processing (alloys, goods) → consumption → happiness → population change → taxes and business income → science → recruiting army and fleet → upkeep.',
  'Cada región tiene una ciudad, dispuesta en una cuadrícula de 32 × 32 parcelas. Un edificio solo funciona si hay carreteras que lo unan al almacén central. Cada turno la ciudad se calcula en este orden: construcción y reparaciones → producción (comida, mineral) → transformación (aleaciones, bienes) → consumo → felicidad → variación de población → impuestos e ingresos comerciales → ciencia → reclutamiento de ejército y flota → mantenimiento.',
  '区域ごとに都市が1つあり、都市は1辺32マスの区画で構成されます。建物は中央倉庫から道路でつながっていないと機能しません。ターンごとに都市単位で次の順に計算します: 建設・修理の進行 → 生産(食料、鉱石) → 加工(合金、消費財) → 消費 → 満足度 → 人口の増減 → 税と事業収益 → 研究ポイント → 兵力・艦隊の補充 → 維持費。',
  '每个区域有一座城市，城市由边长 32 格的地块组成。建筑必须通过道路与中央仓库相连才能运作。每回合按以下顺序逐城结算：建造与修理 → 生产（食物、矿石）→ 加工（合金、消费品）→ 消耗 → 满意度 → 人口增减 → 税收与商业收入 → 研究点数 → 补充兵力与舰队 → 维护费。',
  'Chaque région a une ville, disposée sur une grille de 32 × 32 parcelles. Un bâtiment ne fonctionne que si des routes le relient à l’entrepôt central. À chaque tour, une ville est traitée dans cet ordre : construction et réparations → production (nourriture, minerai) → transformation (alliages, biens) → consommation → bonheur → évolution de la population → impôts et revenus commerciaux → science → recrutement de l’armée et de la flotte → entretien.',
  'Jede Region hat eine Stadt auf einem Raster von 32 × 32 Parzellen. Ein Gebäude arbeitet nur, wenn Straßen es mit dem zentralen Lager verbinden. Jede Runde wird eine Stadt in dieser Reihenfolge berechnet: Bau und Reparatur → Produktion (Nahrung, Erz) → Verarbeitung (Legierungen, Güter) → Verbrauch → Zufriedenheit → Bevölkerungsänderung → Steuern und Geschäftseinnahmen → Forschung → Aushebung von Heer und Flotte → Unterhalt.')
T('cq_city2', '생산 효율은 물과 전력 가운데 부족한 쪽, 일손, 교통 혼잡에 따라 줄어듭니다(혼잡 55를 넘으면 물류 효율이 떨어지며 최저 40%). 식량·물·전력 가운데 하나라도 필요량의 75%에 못 미치거나 만족도가 35 미만이면 인구가 줄고, 인구가 수용 한도를 넘어도 줄어듭니다. 예산이 0이면 만족도가 12 깎입니다.',
  'Output is scaled by whichever of water and power is shorter, by labour and by traffic (above 55 congestion logistics efficiency falls, down to 40% at worst). Population shrinks if food, water or power falls below 75% of need or happiness drops under 35, and also when it exceeds housing capacity. An empty treasury costs 12 happiness.',
  'La producción depende del agua o la energía (lo que más falte), de la mano de obra y del tráfico (por encima de 55 de congestión la eficiencia logística cae, hasta un mínimo del 40 %). La población disminuye si la comida, el agua o la energía bajan del 75 % de lo necesario o la felicidad cae por debajo de 35, y también si supera la capacidad de vivienda. Un tesoro vacío resta 12 de felicidad.',
  '生産効率は水と電力のうち不足している方、労働力、交通渋滞によって下がります(渋滞が55を超えると物流効率が落ち、最低40%)。食料・水・電力のいずれかが必要量の75%を下回るか、満足度が35未満になると人口が減り、人口が収容上限を超えても減ります。予算が0だと満足度が12下がります。',
  '产出受水与电力中较短缺的一项、劳动力以及交通拥堵的影响（拥堵超过 55 后物流效率下降，最低 40%）。食物、水、电力任何一项低于需求的 75%，或满意度低于 35，人口就会减少；人口超过容纳上限时同样减少。国库为 0 时满意度 −12。',
  'La production dépend de l’eau ou de l’énergie (la plus rare des deux), de la main-d’œuvre et du trafic (au-delà de 55 de congestion, l’efficacité logistique chute, jusqu’à 40 % au pire). La population diminue si la nourriture, l’eau ou l’énergie passent sous 75 % des besoins ou si le bonheur tombe sous 35, et aussi quand elle dépasse la capacité de logement. Un trésor vide coûte 12 de bonheur.',
  'Die Produktion hängt vom knapperen Gut aus Wasser und Strom, von Arbeitskräften und vom Verkehr ab (über 55 Stau sinkt die Logistikeffizienz, schlimmstenfalls auf 40 %). Die Bevölkerung schrumpft, wenn Nahrung, Wasser oder Strom unter 75 % des Bedarfs fallen oder die Zufriedenheit unter 35 sinkt, ebenso wenn sie die Wohnkapazität übersteigt. Eine leere Kasse kostet 12 Zufriedenheit.')
T('cq_city3', '재고 한도는 자원마다 500이고 물류 창고 하나에 +500, 궤도 엘리베이터 하나에 +1000입니다. 도시의 병력은 80, 함대는 24까지 쌓입니다. 병력 1에는 합금 2와 예산 18, 함대 1에는 합금 6과 예산 28이 듭니다.',
  'Each stock is capped at 500, +500 per logistics warehouse and +1000 per orbital lift. A city holds up to 80 army and 24 fleet. One army costs 2 alloys and 18 money; one fleet costs 6 alloys and 28 money.',
  'Cada reserva tiene un tope de 500, +500 por almacén logístico y +1000 por ascensor orbital. Una ciudad acumula hasta 80 de ejército y 24 de flota. Un punto de ejército cuesta 2 aleaciones y 18 de dinero; uno de flota, 6 aleaciones y 28 de dinero.',
  '在庫の上限は資源ごとに500で、物流倉庫1つにつき +500、軌道エレベーター1つにつき +1000 です。都市の兵力は80、艦隊は24まで蓄えられます。兵力1には合金2と予算18、艦隊1には合金6と予算28が必要です。',
  '每种库存上限为 500，每座物流仓库 +500，每座轨道电梯 +1000。一座城市最多可积累 80 兵力和 24 舰队。1 点兵力需 2 合金和 18 预算，1 点舰队需 6 合金和 28 预算。',
  'Chaque stock est plafonné à 500, +500 par entrepôt logistique et +1000 par ascenseur orbital. Une ville accumule jusqu’à 80 d’armée et 24 de flotte. Un point d’armée coûte 2 alliages et 18 d’argent ; un point de flotte, 6 alliages et 28 d’argent.',
  'Jeder Bestand ist auf 500 begrenzt, +500 je Logistiklager und +1000 je Orbitallift. Eine Stadt sammelt bis zu 80 Heer und 24 Flotte. Ein Punkt Heer kostet 2 Legierungen und 18 Geld, ein Punkt Flotte 6 Legierungen und 28 Geld.')
T('cq_policy', '정책', 'Policies', 'Políticas', '政策', '政策', 'Politiques', 'Leitlinien')
T('cq_policy0', '추가 효과 없음', 'no modifier', 'sin modificador', '追加効果なし', '无额外效果', 'aucun modificateur', 'kein Modifikator')
T('cq_policy1', '산업 생산 ×1.2, 오염 ×1.3', 'industry ×1.2, pollution ×1.3', 'industria ×1,2, contaminación ×1,3', '工業生産 ×1.2、汚染 ×1.3', '工业产出 ×1.2，污染 ×1.3', 'industrie ×1,2, pollution ×1,3', 'Industrie ×1,2, Verschmutzung ×1,3')
T('cq_policy2', '산업 생산 ×0.9, 오염 ×0.55, 인구 1당 지출 +0.025', 'industry ×0.9, pollution ×0.55, +0.025 expense per inhabitant', 'industria ×0,9, contaminación ×0,55, +0,025 de gasto por habitante', '工業生産 ×0.9、汚染 ×0.55、人口1あたり支出 +0.025', '工业产出 ×0.9，污染 ×0.55，每人口支出 +0.025', 'industrie ×0,9, pollution ×0,55, +0,025 de dépense par habitant', 'Industrie ×0,9, Verschmutzung ×0,55, +0,025 Ausgaben je Einwohner')
T('cq_policy3', '사업 수익 ×1.25, 세금 수입 ×0.92', 'business income ×1.25, tax income ×0.92', 'ingresos comerciales ×1,25, impuestos ×0,92', '事業収益 ×1.25、税収 ×0.92', '商业收入 ×1.25，税收 ×0.92', 'revenus commerciaux ×1,25, impôts ×0,92', 'Geschäftseinnahmen ×1,25, Steuern ×0,92')
T('cq_research', '연구', 'Research', 'Investigación', '研究', '研究', 'Recherche', 'Forschung')
T('cq_research1', '연구 분야는 세 가지이고 분야마다 3단계까지 있습니다. n단계 연구에는 예산 450×n²과 연구 점수 70×n²이 듭니다(1단계 450·70, 2단계 1800·280, 3단계 4050·630). 연구 단계는 아래 건물의 해금 조건으로 쓰입니다.',
  'There are three research branches of three levels each. Level n costs 450 × n² money and 70 × n² science (level 1: 450 and 70; level 2: 1800 and 280; level 3: 4050 and 630). Research levels gate the buildings listed below.',
  'Hay tres ramas de investigación con tres niveles cada una. El nivel n cuesta 450 × n² de dinero y 70 × n² de ciencia (nivel 1: 450 y 70; nivel 2: 1800 y 280; nivel 3: 4050 y 630). Los niveles de investigación desbloquean los edificios de la lista siguiente.',
  '研究分野は3つで、各分野に3段階あります。n段階目の研究には予算 450×n² と研究ポイント 70×n² が必要です(1段階 450・70、2段階 1800・280、3段階 4050・630)。研究段階は下記の建物の解禁条件になります。',
  '研究分为三个分支，每个分支三级。第 n 级需预算 450×n² 和研究点数 70×n²（1 级 450 与 70，2 级 1800 与 280，3 级 4050 与 630）。研究等级是下列建筑的解锁条件。',
  'Il y a trois branches de recherche de trois niveaux chacune. Le niveau n coûte 450 × n² d’argent et 70 × n² de science (niveau 1 : 450 et 70 ; niveau 2 : 1800 et 280 ; niveau 3 : 4050 et 630). Les niveaux de recherche conditionnent les bâtiments listés ci-dessous.',
  'Es gibt drei Forschungszweige mit je drei Stufen. Stufe n kostet 450 × n² Geld und 70 × n² Forschungspunkte (Stufe 1: 450 und 70; Stufe 2: 1800 und 280; Stufe 3: 4050 und 630). Forschungsstufen schalten die unten aufgeführten Gebäude frei.')
T('cq_diplo', '외교', 'Diplomacy', 'Diplomacia', '外交', '外交', 'Diplomatie', 'Diplomatie')
T('cq_diplo1', '다른 진영과의 관계는 전쟁, 평화, 교역 협정, 동맹 네 가지이며 바꾸는 데 각각 예산 0, 250, 350, 600이 듭니다. 전쟁 중에는 평화를 먼저 맺어야 협정으로 갈 수 있고, 동맹에는 물류 연구 1단계가 필요합니다. 방어전이 걸려 있는 상대와는 외교를 바꿀 수 없습니다.',
  'Relations with another faction are war, peace, trade agreement or alliance; changing to them costs 0, 250, 350 and 600 money. From war you must make peace before any agreement, an alliance needs logistics research level 1, and relations cannot be changed with a faction whose attack on you is still pending.',
  'Las relaciones con otra facción son guerra, paz, acuerdo comercial o alianza; cambiarlas cuesta 0, 250, 350 y 600 de dinero. Desde la guerra hay que firmar la paz antes de cualquier acuerdo, la alianza exige el nivel 1 de investigación logística y no se pueden cambiar las relaciones con una facción cuyo ataque contra ti siga pendiente.',
  '他陣営との関係は戦争、平和、交易協定、同盟の4種類で、変更にはそれぞれ予算0、250、350、600が必要です。戦争中はまず平和を結ばないと協定に進めず、同盟には物流研究の1段階が必要です。防衛戦が保留中の相手とは外交を変更できません。',
  '与其他阵营的关系分为战争、和平、贸易协定、同盟四种，变更分别需要预算 0、250、350、600。处于战争状态时须先议和才能签订协定，结盟需要物流研究 1 级。与尚有防御战待处理的对手之间不能变更外交。',
  'Les relations avec une autre faction sont la guerre, la paix, l’accord commercial ou l’alliance ; y passer coûte 0, 250, 350 et 600 d’argent. En guerre, il faut d’abord faire la paix avant tout accord, l’alliance exige le niveau 1 de recherche logistique, et l’on ne peut changer de relation avec une faction dont l’attaque contre vous est encore en attente.',
  'Die Beziehungen zu einer anderen Fraktion sind Krieg, Frieden, Handelsabkommen oder Bündnis; der Wechsel kostet 0, 250, 350 bzw. 600 Geld. Aus dem Krieg heraus muss erst Frieden geschlossen werden, ein Bündnis verlangt Logistikforschung Stufe 1, und gegenüber einer Fraktion, deren Angriff noch aussteht, lassen sich die Beziehungen nicht ändern.')
T('cq_blds', '도시 건물', 'City buildings', 'Edificios de la ciudad', '都市の建物', '城市建筑', 'Bâtiments de ville', 'Stadtgebäude')
T('cq_blds_sf', '은하 정복(행성 도시)', 'Galaxy conquest (planetary cities)', 'Conquista galáctica (ciudades planetarias)', '銀河征服(惑星都市)', '银河征服（行星城市）', 'Conquête galactique (villes planétaires)', 'Galaxis-Eroberung (Planetenstädte)')
T('cq_blds_fa', '대륙 정복(영지 도시)', 'Continent conquest (domain cities)', 'Conquista continental (ciudades de dominio)', '大陸征服(領地都市)', '大陆征服（领地城市）', 'Conquête continentale (villes de domaine)', 'Kontinent-Eroberung (Domänenstädte)')
T('cq_blds_fa_note', '대륙 정복에서는 같은 건물을 진영 문화에 맞는 이름으로 부릅니다. 아래 표는 판타지 진영 하나를 기준으로 한 이름입니다.',
  'In continent conquest the same buildings carry names fitting the faction’s culture; the table below uses one fantasy faction as the example.',
  'En la conquista continental los mismos edificios reciben nombres acordes con la cultura de la facción; la tabla usa una facción de fantasía como ejemplo.',
  '大陸征服では同じ建物を陣営の文化に合った名前で呼びます。下の表はファンタジー陣営の1つを基準にした名前です。',
  '在大陆征服中，相同的建筑会按阵营文化改用不同名称。下表以某一奇幻阵营为例。',
  'En conquête continentale, les mêmes bâtiments portent des noms adaptés à la culture de la faction ; le tableau ci-dessous prend une faction de fantasy pour exemple.',
  'In der Kontinent-Eroberung tragen dieselben Gebäude Namen, die zur Kultur der Fraktion passen; die Tabelle nimmt eine Fantasy-Fraktion als Beispiel.')
T('upkeep', '유지비', 'Upkeep', 'Mantenimiento', '維持費', '维护费', 'Entretien', 'Unterhalt')
T('unlock', '해금 단계', 'Unlock tier', 'Nivel de desbloqueo', '解禁段階', '解锁等级', 'Palier de déblocage', 'Freischaltstufe')
T('cq_orbit', '궤도 건조물', 'Orbital structures', 'Estructuras orbitales', '軌道構造物', '轨道建筑', 'Structures orbitales', 'Orbitalbauten')
T('cq_planets_note', '행성 환경에 따라 식량과 광석 생산이 달라집니다. 농업·온대 계열 환경은 식량 ×1.35, 사막·빙하·폐선·제련 계열은 식량 ×0.8, 광산·제련 계열은 광석 ×1.4입니다.',
  'The planet’s environment changes food and ore output: farming and temperate environments give food ×1.35; desert, ice, hulk and forge environments food ×0.8; mining and forge environments ore ×1.4.',
  'El entorno del planeta modifica la producción de comida y mineral: los entornos agrícolas y templados dan comida ×1,35; los de desierto, hielo, pecio y forja, comida ×0,8; los mineros y de forja, mineral ×1,4.',
  '惑星環境によって食料と鉱石の生産が変わります。農業・温帯系の環境は食料 ×1.35、砂漠・氷河・廃船・製錬系は食料 ×0.8、鉱山・製錬系は鉱石 ×1.4 です。',
  '行星环境会改变食物与矿石产量：农业与温带环境食物 ×1.35；沙漠、冰原、废舰、冶炼环境食物 ×0.8；矿业与冶炼环境矿石 ×1.4。',
  'L’environnement de la planète modifie la production de nourriture et de minerai : environnements agricoles et tempérés, nourriture ×1,35 ; désert, glace, épave et forge, nourriture ×0,8 ; mines et forge, minerai ×1,4.',
  'Die Umgebung des Planeten verändert Nahrungs- und Erzproduktion: Agrar- und gemäßigte Umgebungen Nahrung ×1,35; Wüste, Eis, Wrack und Schmiede Nahrung ×0,8; Bergbau und Schmiede Erz ×1,4.')
T('no_missions', '이 게임에는 임무 목록형 캠페인이 없습니다(캠페인 표가 비어 있음).', 'This game has no mission-list campaigns (its campaign table is empty).', 'Este juego no tiene campañas de lista de misiones (su tabla de campañas está vacía).', 'このゲームにはミッション一覧型のキャンペーンはありません(キャンペーン表は空です)。', '本游戏没有任务列表式战役（其战役表为空）。', 'Ce jeu n’a pas de campagnes à liste de missions (sa table de campagnes est vide).', 'Dieses Spiel hat keine Kampagnen mit Missionsliste (die Kampagnentabelle ist leer).')
