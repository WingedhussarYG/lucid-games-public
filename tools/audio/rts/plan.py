"""Every line of the two real-time games: (game, id, voice, pack language, spoken language, grade, text)."""
import os,sys,json
from pathlib import Path
S=Path(__file__).resolve().parents[1]; sys.path.insert(0,str(S/"galaxy")); sys.path.insert(0,str(S/"full"))
import importlib.util
def mod(n,p): s=importlib.util.spec_from_file_location(n,p); m=importlib.util.module_from_spec(s); s.loader.exec_module(m); return m
gal=mod("gal",S/"galaxy/lines.py")
SPOKEN=dict(ko="Korean",en="English",de="German",fr="French",es="Spanish",ja="Japanese",zh="Chinese",ru="Russian",pt="Portuguese",it="Italian")
# the six speakers of the medieval game: three soldiers, a villager, a commander, a monk
SPK={"0":"cr-1","1":"bw-gunner","2":"cr-2","3":"az-12","4":"az-10","5":"r6"}
SHORT={
 "iloin":"일로인 공화국군|Iloin|Iloin|Iloin|Iloin|イロイン共和国軍|伊洛因共和国军","ibrebel":"북부 일로인|Northern Iloin|Nord-Iloin|Iloin du Nord|Iloin del Norte|北部イロイン|北伊洛因",
 "sn_council":"우마르|Umar|Umar|Umar|Umar|ウマル|乌马尔","exilefleet":"헤테보잔 추방 함대|Exile Fleet|Exilflotte|Flotte d’exil|Flota Exiliada|追放艦隊|流亡舰队","columbia":"콜럼비아|Columbia|Columbia|Columbia|Columbia|コロンビア|哥伦比亚",
 "fwc_transylvania":"트란실바니아|Transylvania|Transsilvanien|Transylvanie|Transilvania|トランシルヴァニア|特兰西瓦尼亚","cw_vampires":"뱀파이어 사군단|Vampire Corps|Vampirkorps|Corps vampirique|Cuerpo Vampírico|吸血鬼軍団|吸血鬼军团",
 "marchleague":"접경 동맹|Frontier League|Grenzliga|Ligue frontalière|Liga Fronteriza|辺境同盟|边境联盟","reconcorps":"재건단|Reconstruction Corps|Wiederaufbaukorps|Corps de reconstruction|Cuerpo de Reconstrucción|再建団|重建团",
 "gavin":"가빈|Gabin|Gabin|Gabin|Gabin|ガビン|加宾","remnant":"망크피|Mankpi|Mankpi|Mankpi|Mankpi|マンクピ|曼克皮","krasia":"크라시아|Krasia|Krasia|Krasia|Krasia|クラシア|克拉西亚","ironcohort":"헥터|Hector|Hector|Hector|Hector|ヘクター|赫克托",
 "guard":"집행 전단|Legion of Enforcement|Vollstreckungslegion|Légion de l’Ordre|Legión del Orden|執行戦団|执行战团","fallenhet":"타락한 헤테보잔|Fallen Hetebozan|Gefallene Hetebozan|Hetebozan déchus|Hetebozan Caídos|堕ちたヘテボザン|堕落的赫特博赞",
 "fhb_romulia":"로물리아|Romulia|Romulia|Romulia|Romulia|ロムリア|罗穆利亚","fhb_giants":"하르그림|Hargrim|Hargrim|Hargrim|Hargrim|ハルグリム|哈尔格林","fhb_silien":"실리엔|Silien|Silien|Silien|Silien|シリエン|希里恩","fva_nightwood":"밤숲 수비대|Nightwood Guard|Nachtwaldwache|Garde du bois nocturne|Guardia del Bosque|夜森守備隊|夜林卫队",
 "eltha":"엘다 연합|Eltha Alliance|Eltha-Allianz|Alliance Eltha|Alianza Eltha|エルサ連合|埃尔萨联盟"}
def names():
    A=Path(os.environ["COLLIDING_WORLDS"]); L=gal.LANGS
    D={l:json.loads((A/f"assets/lang/{l}.json").read_text()) for l in L[1:]}; ppl={}; import re
    for g,ks in re.findall(r'^\s*ppl(\w+):\s*"([^"]*)"',(A/"orchestra_peoples.go").read_text(),re.M): ppl.update({k:g.lower() for k in ks.split()})
    out={}
    for r in (S/"work/factions-public.txt").read_text().splitlines():
        f=r.split("|")
        if len(f)<8: continue
        n=dict(zip(L,SHORT[f[1]].split("|"))) if f[1] in SHORT else {"ko":f[2],**{l:D[l][f[2]] for l in L[1:]}}; out[f[1]]=(ppl[f[1]],n)
    return out
KEYS="s1 s2 m1 m2 a1 a2 age alarm win wood farm build".split()
def realm():
    for r in (S/"realm/lines.txt").read_text().splitlines():
        if not r or r[0]=="#": continue
        l,e,g,*t=r.split("|"); yield l,*e.split(":"),int(g),dict(zip(KEYS,t))
def lines():
    for n,w,l,t in gal.lines(names()): yield "galaxy",n,w,"sf-"+l,l,1,t
    for l,eng,car,g,t in realm():
        if eng!="q": continue
        for k in KEYS:
            if k[0] in "sma" and k[1:].isdigit():
                for i,w in SPK.items():
                    if g>1 and i in "125": continue # these three are derived from their neighbours when the packs are made
                    yield "realm",f"{i}-{k}",w,l,car,g,t[k]
            else: yield "realm",k,SPK["4"] if k in("age","win") else SPK["1"] if k=="alarm" else SPK["3"],l,car,g,t[k]
if __name__=="__main__":
    import collections; L=list(lines()); print(len(L),collections.Counter(x[0] for x in L)); print([x[-1] for x in L if x[1].startswith("cry-") and x[4]=="ko"][:6])
