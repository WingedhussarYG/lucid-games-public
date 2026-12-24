"""대양 함대: who speaks and how, the urgent reference sentence of each language, every line."""
from pathlib import Path
H=Path(__file__).resolve().parent; LANGS=["ko","en","de","fr","es","ja","zh"]
FULL=dict(ko="Korean",en="English",de="German",fr="French",es="Spanish",ja="Japanese",zh="Chinese")
REF=dict(ko="적함 접근 중! 거리 만 이천! 서둘러! 전원 위치로!",en="Enemy closing fast! Range twelve thousand! Move, move! Man your stations!",de="Feind kommt schnell näher! Entfernung zwölftausend! Los, los! Alle auf Station!",
 fr="L'ennemi approche ! Distance douze mille ! Vite, vite ! Tous à vos postes !",es="¡El enemigo se acerca! ¡Distancia doce mil! ¡Rápido, rápido! ¡Todos a sus puestos!",ja="敵艦接近中！距離一万二千！急げ！全員、配置につけ！",zh="敌舰正在接近！距离一万二！快！快！全员就位！")
# an exclamation mark in the reference sentence doubles the pitch, so the voices are designed on full stops and only the lines shout
def calm(t): return t.replace(" !",".").replace("!",".").replace("！","。").replace("¡","")
STYLE=(" Urgent, fast, stern order in a low, firm chest voice. Strong and forceful, not screaming."," Speaks fast and tense, clipped military radio report, serious and firm. Low pitch."," Under pressure in combat: quick, hard, clipped words, disciplined veteran, forceful and low.")
# women: every other sentence shouts, which gives alarm without a child's pitch
def half(t):
    n=0; o=[]
    for c in t:
        if c in "!！": n+=1; c=c if n%2 else ("。" if c=="！" else ".")
        o.append(c)
    return "".join(o).replace(" .",".")
RUSH=(" Shouting an urgent battle report into the intercom: very fast, clipped, tense, adrenaline, strong chest voice, low register. Mature and hard, not girlish."," The ship is under attack. Rapid-fire, alarmed, forceful military orders, words bitten off short, low mature voice, no pauses.")
M,F=(95,235),(205,300)
CAST={"captain":(M,"A 55-year-old man, warship captain. Rough, deep, commanding bass voice."),
 "radar":(F,"A 38-year-old woman, veteran navy radar operator. Low, firm, mature alto voice."),
 "gunner":(M,"A 42-year-old man, gunnery officer. Deep, hard, barking voice."),
 "weapons":(F,"A 45-year-old woman, senior navy weapons officer. Deep, husky, authoritative contralto voice."),
 "air":(M,"A 44-year-old man, flight deck commander. Deep, loud, clear voice."),
 "officer":(M,"A 40-year-old man, executive officer. Low, tight, urgent voice."),
 "damage":(M,"A 40-year-old man, damage control chief, out of breath. Gravelly, raw voice."),
 "lookout":(M,"A 32-year-old man, ship's lookout. Strong, alarmed baritone voice."),
 "staff":(F,"A 45-year-old woman, navy commander. Low, crisp, stern, mature alto voice.")}
def lines():
    for l in (H/"lines.txt").read_text().splitlines():
        k,*t=[x.strip() for x in l.split(" | ")]; assert len(t)==7,k
        for a,b in zip(LANGS,t): yield k,k.split("-")[0],a,b
if __name__=="__main__": a=list(lines()); print(len(a),len({x[0] for x in a})); assert {x[1] for x in a}==set(CAST)
