"""What the seven peoples say, in the seven languages of the game. Seven columns: ko en de fr es ja zh."""
LANGS="ko en de fr es ja zh".split()
# three voices for each people: soldier, pilot, commander
WHO=dict(powers=("bw-gunner","bw-lookout","bw-officer"),holy=("az-2","az-8","r1"),swarm=("r4","r4","r10"),dead=("r11","r3","r8"),machine=("bw-air","r5","hc-m"),tribe=("r9","cr-4","r2"),crown=("cr-1","r0","az-5"))
T="""
powers
s1|명령을 기다립니다.|Awaiting orders.|Erwarte Befehle.|En attente des ordres.|A la espera de órdenes.|ご命令を。|等候命令。
s2|전투 준비 완료!|Ready for combat!|Kampfbereit!|Prêts au combat !|¡Listos para el combate!|戦闘準備完了！|战斗准备完毕！
m1|항로 확인, 이동합니다.|Course confirmed, moving out.|Kurs bestätigt, wir rücken aus.|Cap confirmé, on avance.|Rumbo confirmado, en marcha.|航路確認、移動する。|航线确认，开始移动。
m2|바로 가겠습니다.|On our way.|Sind unterwegs.|On y va tout de suite.|Vamos de inmediato.|直ちに向かう。|马上出发。
a1|목표 포착, 사격 개시!|Target in sight! Open fire!|Ziel erfasst! Feuer frei!|Cible en vue ! Ouvrez le feu !|¡Objetivo a la vista! ¡Abran fuego!|目標捕捉、撃ち方始め！|发现目标，开火！
a2|전선을 밀어 올려라!|Push the line forward!|Drückt die Front nach vorn!|Repoussez la ligne de front !|¡Empujen la línea del frente!|前線を押し上げろ！|把战线推上去！
work|작업에 들어갑니다.|Starting work now.|Wir beginnen mit der Arbeit.|On se met au travail.|Empezamos a trabajar.|作業に入ります。|开始作业。
age|새 기술이 전군에 보급됐다!|New technology for the whole army!|Neue Technik für die ganze Armee!|Une nouvelle technologie pour toute l'armée !|¡Nueva tecnología para todo el ejército!|新技術が全軍に行き渡った！|新技术已装备全军！
alarm|본진이 공격받고 있다!|Our base is under attack!|Unsere Basis wird angegriffen!|Notre base est attaquée !|¡Atacan nuestra base!|本陣が攻撃を受けている！|基地遭到攻击！
win|이 성역은 우리 것이다!|This sector is ours!|Dieser Sektor gehört uns!|Ce secteur est à nous !|¡Este sector es nuestro!|この星域は我々のものだ！|这片星域是我们的了！
holy
s1|별빛이 듣고 있습니다.|The starlight is listening.|Das Sternenlicht hört zu.|La lumière des étoiles écoute.|La luz de las estrellas escucha.|星の光が聞いています。|星光正在倾听。
s2|마음은 이미 하나입니다.|Our minds are already one.|Unsere Herzen sind schon eins.|Nos cœurs ne font qu'un.|Nuestros corazones ya son uno.|心はすでに一つです。|我们的心早已合一。
m1|빛이 이끄는 곳으로.|Where the light leads.|Wohin das Licht uns führt.|Là où la lumière nous mène.|Adonde nos guíe la luz.|光の導く場所へ。|去往光所指引之处。
m2|고요히 나아갑니다.|We go in silence.|Wir ziehen in Stille.|Nous avançons en silence.|Avanzamos en silencio.|静かに進みます。|我们静静前行。
a1|심판의 빛을 내려라!|Bring down the light of judgment!|Lasst das Licht des Gerichts herab!|Que tombe la lumière du jugement !|¡Que caiga la luz del juicio!|裁きの光を下せ！|降下审判之光！
a2|별들의 이름으로!|In the name of the stars!|Im Namen der Sterne!|Au nom des étoiles !|¡En nombre de las estrellas!|星々の名において！|以群星之名！
work|정성껏 빚겠습니다.|We will shape it with care.|Wir formen es mit Sorgfalt.|Nous le façonnerons avec soin.|Le daremos forma con esmero.|心を込めて築きます。|我们会用心筑造。
age|새로운 별이 떠오릅니다!|A new star is rising!|Ein neuer Stern geht auf!|Une nouvelle étoile se lève !|¡Una nueva estrella se alza!|新しい星が昇ります！|一颗新星正在升起！
alarm|성역이 더럽혀지고 있습니다!|The sanctuary is being defiled!|Das Heiligtum wird entweiht!|Le sanctuaire est profané !|¡Profanan el santuario!|聖域が汚されています！|圣域正遭到玷污！
win|은하에 평화가 돌아왔습니다.|Peace has returned to the galaxy.|Der Friede ist in die Galaxie zurückgekehrt.|La paix est revenue dans la galaxie.|La paz ha vuelto a la galaxia.|銀河に平和が戻りました。|银河重归和平。
swarm
s1|우리가 깨어난다.|We awaken.|Wir erwachen.|Nous nous éveillons.|Despertamos.|我らは目覚める。|我们苏醒了。
s2|둥지가 부른다.|The nest is calling.|Das Nest ruft.|Le nid appelle.|El nido llama.|巣が呼んでいる。|巢穴在呼唤。
m1|흘러간다, 땅 밑으로.|We flow beneath the ground.|Wir fließen unter der Erde.|Nous coulons sous la terre.|Fluimos bajo la tierra.|地の下を流れていく。|我们在地下流动。
m2|냄새를 따라간다.|We follow the scent.|Wir folgen der Witterung.|Nous suivons l'odeur.|Seguimos el olor.|匂いを追っていく。|循着气味前进。
a1|삼켜라! 모두 삼켜라!|Devour them! Devour them all!|Verschlingt sie! Verschlingt sie alle!|Dévorez-les ! Dévorez-les tous !|¡Devoradlos! ¡Devoradlos a todos!|喰らえ！すべて喰らえ！|吞噬他们！全部吞噬！
a2|껍질째 부숴라!|Crush them, shell and all!|Zermalmt sie samt der Schale!|Broyez-les, carapace et tout !|¡Aplastadlos con caparazón y todo!|殻ごと砕け！|连壳一起碾碎！
work|몸을 떼어 둥지를 짓는다.|Our flesh becomes the nest.|Unser Fleisch wird zum Nest.|Notre chair devient le nid.|Nuestra carne se vuelve nido.|この身を裂いて巣を築く。|以血肉筑巢。
age|우리는 다시 태어났다!|We are born again!|Wir sind neu geboren!|Nous sommes nés à nouveau !|¡Hemos vuelto a nacer!|我らは生まれ変わった！|我们重获新生！
alarm|둥지에 상처가 났다!|The nest is wounded!|Das Nest ist verwundet!|Le nid est blessé !|¡El nido está herido!|巣が傷ついた！|巢穴受伤了！
win|이제 모두가 우리다.|Now all are us.|Jetzt sind alle wir.|Désormais, tous sont nous.|Ahora todos somos uno.|今やすべてが我らだ。|如今万物皆为我们。
dead
s1|누구의 영혼을 원하십니까.|Whose soul do you desire?|Wessen Seele begehrt Ihr?|Quelle âme désirez-vous ?|¿Qué alma deseáis?|誰の魂をお望みか。|您想要谁的灵魂？
s2|무덤이 열렸다.|The grave stands open.|Das Grab steht offen.|La tombe est ouverte.|La tumba está abierta.|墓は開かれた。|坟墓已经开启。
m1|어둠이 길을 연다.|Darkness opens the way.|Die Dunkelheit öffnet den Weg.|Les ténèbres ouvrent la voie.|La oscuridad abre el camino.|闇が道を開く。|黑暗开辟道路。
m2|서두를 것 없다.|There is no need to hurry.|Es gibt keinen Grund zur Eile.|Rien ne presse.|No hay prisa alguna.|急ぐことはない。|不必着急。
a1|모두 무릎 꿇려라!|Bring them to their knees!|Zwingt sie auf die Knie!|Mettez-les tous à genoux !|¡Ponedlos de rodillas!|皆ひざまずかせよ！|让他们统统跪下！
a2|산 자를 데려와라!|Bring me the living!|Bringt mir die Lebenden!|Amenez-moi les vivants !|¡Traedme a los vivos!|生ける者を連れて来い！|把活人带过来！
work|뼈로 벽을 쌓겠습니다.|We shall raise walls of bone.|Wir errichten Mauern aus Knochen.|Nous dresserons des murs d'os.|Alzaremos muros de hueso.|骨で壁を築きましょう。|我们将用白骨筑墙。
age|더 깊은 어둠이 허락되었다!|A deeper darkness is granted to us!|Tiefere Finsternis ist uns gewährt!|Des ténèbres plus profondes nous sont accordées !|¡Se nos concede una oscuridad más profunda!|さらに深き闇が許された！|更深的黑暗降临了！
alarm|감히 이 땅을 밟는가!|They dare to set foot here!|Sie wagen es, dieses Land zu betreten!|Ils osent fouler cette terre !|¡Osan pisar esta tierra!|この地を踏むとは、愚か者め！|竟敢踏足此地！
win|모든 것이 침묵했다.|All has fallen silent.|Alles ist verstummt.|Tout s'est tu.|Todo ha callado.|すべてが沈黙した。|一切归于沉寂。
machine
s1|시스템 정상.|All systems normal.|Alle Systeme normal.|Tous les systèmes sont normaux.|Todos los sistemas normales.|全システム正常。|系统一切正常。
s2|지시를 입력하십시오.|Enter your instructions.|Anweisung eingeben.|Entrez vos instructions.|Introduzca sus instrucciones.|指示を入力してください。|请输入指令。
m1|최적 경로로 이동.|Taking the optimal route.|Optimale Route wird genommen.|Itinéraire optimal engagé.|Tomando la ruta óptima.|最適経路で移動。|按最优路线移动。
m2|도착 시각 계산 완료.|Arrival time calculated.|Ankunftszeit berechnet.|Heure d'arrivée calculée.|Hora de llegada calculada.|到着時刻、計算完了。|抵达时间计算完毕。
a1|표적 고정, 제거 개시!|Target locked! Begin removal!|Ziel fixiert! Beseitigung beginnt!|Cible verrouillée ! Élimination en cours !|¡Blanco fijado! ¡Iniciar eliminación!|標的固定、排除開始！|目标锁定，开始清除！
a2|승률 구십구 퍼센트, 전진!|Ninety-nine percent odds! Advance!|Neunundneunzig Prozent! Vorrücken!|Quatre-vingt-dix-neuf pour cent ! En avant !|¡Noventa y nueve por ciento! ¡Avancen!|勝率九十九パーセント、前進！|胜率百分之九十九，前进！
work|자재를 배정합니다.|Allocating materials.|Material wird zugeteilt.|Attribution des matériaux.|Asignando materiales.|資材を割り当てます。|正在分配材料。
age|전체 기체의 갱신이 끝났습니다.|All units have been upgraded.|Alle Einheiten sind aufgerüstet.|Toutes les unités sont améliorées.|Todas las unidades están mejoradas.|全機体の更新が完了しました。|所有机体升级完毕。
alarm|경고. 기지 외벽 손상.|Warning. Base perimeter damaged.|Warnung. Außenwand der Basis beschädigt.|Alerte. Enceinte de la base endommagée.|Alerta. Perímetro de la base dañado.|警告。基地外壁、損傷。|警告，基地外墙受损。
win|목표 달성. 손실은 허용 범위입니다.|Objective achieved. Losses acceptable.|Ziel erreicht. Verluste im Rahmen.|Objectif atteint. Pertes acceptables.|Objetivo cumplido. Pérdidas aceptables.|目標達成。損失は許容範囲です。|目标达成，损失在可接受范围内。
tribe
s1|말해라, 대장!|Speak, chief!|Sprich, Häuptling!|Parle, chef !|¡Habla, jefe!|言ってくれ、大将！|说吧，头领！
s2|피가 끓는다!|My blood is boiling!|Mein Blut kocht!|Mon sang bouillonne !|¡Me hierve la sangre!|血がたぎるぞ！|我热血沸腾！
m1|바람보다 먼저 간다!|We run ahead of the wind!|Wir laufen dem Wind voraus!|Nous devançons le vent !|¡Corremos delante del viento!|風より先に行くぞ！|我们比风还快！
m2|북소리를 따라가자!|Follow the drums!|Folgt den Trommeln!|Suivez les tambours !|¡Seguid los tambores!|太鼓の音について行け！|跟着鼓声走！
a1|뿔나팔을 불어라! 돌격!|Sound the horns! Charge!|Blast die Hörner! Angriff!|Sonnez les cors ! Chargez !|¡Tocad los cuernos! ¡A la carga!|角笛を吹け！突撃！|吹响号角！冲锋！
a2|놈들의 깃발을 꺾어라!|Break their banners!|Brecht ihre Banner!|Brisez leurs bannières !|¡Romped sus estandartes!|奴らの旗をへし折れ！|折断他们的旗帜！
work|힘쓰는 일이라면 맡겨라!|Leave the heavy work to me!|Überlass mir die schwere Arbeit!|Laisse-moi le gros travail !|¡Déjame a mí el trabajo duro!|力仕事なら任せろ！|力气活交给我！
age|거인이 깨어났다!|The giant has awakened!|Der Riese ist erwacht!|Le géant s'est réveillé !|¡El gigante ha despertado!|巨人が目を覚ました！|巨人苏醒了！
alarm|놈들이 우리 불을 노린다!|They are after our fire!|Sie wollen unser Feuer!|Ils en veulent à notre feu !|¡Vienen por nuestro fuego!|奴らが我らの火を狙っている！|他们盯上了我们的火种！
win|오늘을 노래로 남겨라!|Let this day live in song!|Macht aus diesem Tag ein Lied!|Que ce jour devienne une chanson !|¡Que este día viva en canciones!|今日を歌に残せ！|把今天写进歌里！
crown
s1|부르셨습니까.|You called for me?|Ihr habt gerufen?|Vous m'avez appelé ?|¿Me habéis llamado?|お呼びでしょうか。|您找我？
s2|검은 갈아 두었습니다.|My sword is sharp.|Mein Schwert ist scharf.|Mon épée est affûtée.|Mi espada está afilada.|剣は研いであります。|剑已经磨好了。
m1|깃발을 앞세워 갑니다.|We march behind the banner.|Wir ziehen hinter dem Banner.|Nous marchons derrière la bannière.|Marchamos tras el estandarte.|旗を先頭に進みます。|我们跟着旗帜前进。
m2|분부대로 하겠습니다.|As you command.|Wie Ihr befehlt.|À vos ordres.|Como ordenéis.|仰せのままに。|遵命。
a1|왕관을 위하여, 돌격!|For the crown! Charge!|Für die Krone! Angriff!|Pour la couronne ! Chargez !|¡Por la corona! ¡A la carga!|王冠のために、突撃！|为了王冠，冲锋！
a2|한 걸음도 물러서지 마라!|Not one step back!|Keinen Schritt zurück!|Pas un pas en arrière !|¡Ni un paso atrás!|一歩も退くな！|一步也不许后退！
work|바로 일을 시작하겠습니다.|I'll get to work at once.|Ich mache mich gleich ans Werk.|Je me mets à l'ouvrage.|Me pongo manos a la obra.|すぐに仕事にかかります。|我这就去干活。
age|왕국이 새 시대를 맞는다!|The realm enters a new age!|Das Reich tritt in ein neues Zeitalter!|Le royaume entre dans une ère nouvelle !|¡El reino entra en una nueva era!|王国は新たな時代を迎える！|王国迎来新时代！
alarm|성문으로! 적이 쳐들어온다!|To the gates! The enemy is here!|Zu den Toren! Der Feind greift an!|Aux portes ! L'ennemi attaque !|¡A las puertas! ¡El enemigo ataca!|城門へ！敵が攻めてきた！|守住城门！敌人来了！
win|승리다! 성마다 종을 울려라!|Victory! Ring every bell!|Sieg! Läutet alle Glocken!|Victoire ! Sonnez toutes les cloches !|¡Victoria! ¡Que suenen las campanas!|勝利だ！城ごとに鐘を鳴らせ！|胜利了！敲响每一座钟！
"""
# "<name>, attack!" keeps clear of articles and case endings
CRY=dict(ko="{}, 돌격하라!",en="{}, attack!",de="{}, zum Angriff!",fr="{}, à l'attaque !",es="¡{}, al ataque!",ja="{}、突撃せよ！",zh="{}，进攻！")
def table():
    g=None
    for r in T.strip().splitlines():
        if "|" not in r: g=r.strip(); continue
        k,*c=r.split("|"); assert len(c)==7,r; yield g,k,dict(zip(LANGS,c))
def lines(names={}):
    """(id, who, lang, text). `names`: faction key -> (people, {lang: short name})"""
    for g,k,c in table():
        for l in LANGS:
            if k in("work","age","alarm","win"): yield f"{g}-{k}",WHO[g][0 if k=="work" else 2],l,c[l]
            else:
                for i in range(3):
                    if g=="swarm" and i==1: continue # the same throat, lowered when the packs are made
                    yield f"{g}-{i}-{k}",WHO[g][i],l,c[l]
    for f,(g,n) in names.items():
        for l in LANGS: yield "cry-"+f,WHO[g][2],l,CRY[l].format(n[l])
