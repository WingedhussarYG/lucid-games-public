"""What is said, by whom, in which accent. Reads the lines of galaxy/lines.py and the faction plan (factions.json)."""
import json,sys,importlib.util
from pathlib import Path
A=Path(__file__).resolve().parents[1]
def mod(n,p): s=importlib.util.spec_from_file_location(n,p); m=importlib.util.module_from_spec(s); s.loader.exec_module(m); return m
gal=mod("gal",A/"galaxy/lines.py"); LANGS=gal.LANGS; F=json.loads(Path(__file__).with_name("factions.json").read_text())
FIX={("en","powers-work"):"Getting to work.",("en","machine-a1"):"Target locked! Eliminate!",("en","machine-a2"):"Ninety-nine percent chance of success! Advance!",("en","tribe-s2"):"My blood is up!",("en","crown-s1"):"You sent for me?",
("fr","powers-a2"):"Enfoncez leurs lignes !",("es","machine-m1"):"Ruta óptima en curso.",("de","machine-a1"):"Ziel fixiert! Eliminieren!",("de","crown-m1"):"Wir marschieren hinter dem Banner.",
("ja","powers-alarm"):"基地が攻撃を受けている！",("ja","crown-win"):"勝利だ！すべての城で鐘を鳴らせ！",("zh","crown-s1"):"您召见我？"}
# Castilian (vosotros) and Latin American (ustedes) orders
ES={"powers-a1":("¡Objetivo a la vista! ¡Abrid fuego!","¡Objetivo a la vista! ¡Abran fuego!"),"powers-a2":("¡Empujad la línea del frente!","¡Empujen la línea del frente!"),"dead-a1":("¡Ponedlos de rodillas!","¡Pónganlos de rodillas!"),"dead-a2":("¡Traedme a los vivos!","¡Tráiganme a los vivos!"),
"tribe-m2":("¡Seguid los tambores!","¡Sigan los tambores!"),"tribe-a1":("¡Tocad los cuernos! ¡A la carga!","¡Toquen los cuernos! ¡A la carga!"),"tribe-a2":("¡Romped sus estandartes!","¡Rompan sus estandartes!"),"crown-s1":("¿Me habéis llamado?","¿Me mandó llamar?"),"crown-m2":("Como ordenéis.","Como ordene.")}
FREE=dict(ko="자유를 위하여, 돌격!",en="For freedom! Charge!",de="Für die Freiheit! Angriff!",fr="Pour la liberté ! Chargez !",es="¡Por la libertad! ¡A la carga!",ja="自由のために、突撃！",zh="为了自由，冲锋！")
REPUBLIC="columbia iloin fhb_romulia".split()
SCOTS=json.loads(Path(__file__).with_name("scots.json").read_text())   # what the Scottish peoples say in English
SPOKEN=("s1","s2","m1","m2","a1","a2")
def text(l,g,k,acc,base):
    if l=="en" and acc=="SCOT": return SCOTS[f"{g}-{k}"]
    if l=="es" and f"{g}-{k}" in ES: return ES[f"{g}-{k}"][acc=="US"]
    return FIX.get((l,f"{g}-{k}"),base)
def accent(l,a):
    """the recording an accent needs in this language: only English, French and Spanish have two regions"""
    if a=="RU": return "RU"
    if l=="ko" or a=="KR": return "KR"
    if l in("de","ja","zh"): return "N"
    if a=="SCOT": return "SCOT" if l=="en" else "GB"
    return a
def raw():
    """every new recording once: (id, language, accent, group, voice 0-2, text)"""
    T={(g,k):c for g,k,c in gal.table()}; seen={}
    def add(i,l,a,g,v,t): seen.setdefault((l,i),(i,l,a,g,v,t))
    for f,x in F.items():
        g,a=x["group"],x["accent"]
        if a=="BEAST": continue
        if x["voice"]=="SCOT": a="SCOT"
        for l in LANGS:
            c=accent(l,a)
            if c!="KR" or (l=="ko" and g=="dead"):     # the present recordings are Korean voices: kept, except the Korean dead, which were mixed too wet
                for k in("work","age","alarm","win"): add(f"{g}-{c}-{k}",l,c,g,0 if k=="work" else 2,text(l,g,k,a,T[g,k][l]))
                for k in SPOKEN:
                    for v in range(3): add(f"{g}-{c}-{v}-{k}",l,c,g,v,text(l,g,k,a,T[g,k][l]))
                add(f"cry-{f}",l,c,g,2,("Aye, {}! Charge, lads!" if c=="SCOT" else gal.CRY[l]).format(x["names"][l]))
            if f in REPUBLIC:
                for v in range(3): add(f"{g}-{c}-{v}-f1",l,c,g,v,FREE[l])
    return list(seen.values())
if __name__=="__main__":
    import collections; R=raw(); print(len(R),collections.Counter((l,c) for _,l,c,*_ in R)); print(sum(len(r[5]) for r in R))
