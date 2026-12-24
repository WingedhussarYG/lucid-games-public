"""Who speaks, how the voice was directed, and every line in every language."""
from pathlib import Path
H=Path(__file__).resolve().parent; LANGS=["ko","en","de","fr","es","ja","zh"]
FULL=dict(ko="Korean",en="English",de="German",fr="French",es="Spanish",ja="Japanese",zh="Chinese")
REFTEXT="모두 내 말을 들어라. 우리는 끝까지 함께 싸운다!"; CALM="오래전부터 이 순간을 기다려 왔습니다. 이제 이야기를 시작합시다."
M,F=(95,245),(170,360)
# voice: (sex range, reference already approved in the samples (file, text) or a direction)
A="in an age of sail adventure drama. Speaks firmly in a strong, raised, commanding"
CAST={
 "az-0":(M,("out/voice/az-duarte-battle.wav","전원 전투 위치로! 내가 맨 앞에 서겠다!")),
 "az-1":(F,("out/voice/az-bianca-battle.wav","포문을 열어라! 한 척도 놓치지 마라!")),
 "az-2":(M,f"A noble Korean naval commander, a man in his late thirties {A}, clear, upright, deep masculine chest voice, calm resolve, not shouting."),
 "az-3":(F,f"A clever Ottoman navigator admiral, a woman in her late twenties {A}, warm, slightly husky woman's voice, quick and curious, not shouting."),
 "az-4":(F,f"A proud Spanish admiral, a woman in her thirties {A}, rich, fiery, low woman's voice, passionate, not shouting."),
 "az-5":(M,f"An aristocratic English privateer admiral, a man in his forties {A}, crisp, elegant baritone, dry confidence, not shouting."),
 "az-6":(M,("out/voice/az-garrick-storm.wav","밧줄을 붙잡아라! 이보다 큰 파도도 넘었다!")),
 "az-7":(F,"A daring pirate captain, a woman in her thirties with a low, husky, smoky alto voice in an age of sail drama. Speaks slowly and confidently in a relaxed low woman's chest voice with a hint of a grin."),
 "az-8":(F,f"A young Japanese admiral, a woman in her early twenties {A}, bright, clear, disciplined young woman's voice, not shouting."),
 "az-9":(M,f"A scholarly Chinese admiral, a man in his fifties {A}, composed, mellow, dignified deep voice, measured, not shouting."),
 "az-10":(M,"A huge northern admiral, a man in his fifties in a historical drama. Speaks slowly in an extremely deep, heavy, dark bass voice, calm and stern, low pitch."),
 "az-11":(M,f"A refined French survey admiral, a man in his thirties {A}, warm, smooth, spirited tenor voice, not shouting."),
 "az-12":(M,"A hearty merchant captain, a man in his forties in a historical drama. Speaks in a round, warm, low baritone voice, relaxed and friendly, low pitch."),
 "cr-1":(M,("out/voice/refs/ref-az-crew1.wav",REFTEXT)),"cr-2":(M,("out/voice/refs/ref-az-crew2.wav",REFTEXT)),"cr-3":(F,("out/voice/refs/ref-az-crew3.wav",REFTEXT)),
 "cr-4":(M,"A broad-shouldered sailor, a man in his thirties in an age of sail drama. Speaks firmly in a strong, slightly raised, deep masculine chest voice, hearty, not shouting."),
 "bw-captain":(M,("out/voice/bw-captain-home.wav","전 함대, 수고했다. 귀항한다.")),"bw-radar":(F,("out/voice/refs/ref-bw-radar.wav",REFTEXT)),
 "bw-gunner":(M,("out/voice/refs/ref-bw-gunner.wav",REFTEXT)),"bw-damage":(M,("out/voice/refs/ref-bw-damage.wav",REFTEXT)),"bw-lookout":(M,("out/voice/refs/ref-bw-lookout.wav",REFTEXT)),
 "bw-weapons":(F,"A female weapons officer in her thirties in a modern naval war film. Speaks firmly in a hard, controlled, low woman's voice, tense, not shouting."),
 "bw-air":(M,"An air operations commander, a man in his forties in a naval war film. Speaks in a low, calm, clear baritone voice over the intercom, relaxed, low pitch."),
 "bw-officer":(M,"A male executive officer in his forties in a modern naval war film. Speaks firmly in a grave, urgent, deep masculine voice, not shouting."),
 "bw-staff":(F,"A female staff officer in her thirties in a modern naval war film. Speaks clearly in a composed, professional, medium-low woman's voice, briefing her admiral."),
 "hc-f":(F,("out/voice/hc-advisor-f-start.wav","은하가 깨어납니다. 명을 내려 주십시오.")),"hc-m":((70,200),("out/voice/hc-advisor-m-rite.wav","의식이 완성되었습니다.")),
 "r0":(M,"A calm human star captain, a man in his forties in an epic space drama. Warm, honest, steady baritone voice, diplomatic."),
 "r1":(F,("out/voice/hc-hetebozan-greet.wav","빛을 걷는 이여, 이름을 밝히시오.")),"r2":(M,("out/voice/hc-barbarian-greet.wav","강한 자만 내 앞에서 말할 수 있다!")),
 "r3":((80,210),"An ancient, elegant ruler of a fallen star empire, a man in his seventies in an epic space fantasy. Slow, refined, weary, thin old man's voice, full of dignity."),
 "r4":((110,330),("out/voice/hc-kabila-greet.wav","우리는 하나다. 너도 하나가 된다.")),
 "r5":(F,"An envoy of a machine civilization, a woman in an epic space drama. Perfectly even, precise, cool human voice, without emotion, clear diction."),
 "r6":((80,220),"A kind tribal chief of the forest, a man in his sixties in an epic fantasy. Low, warm, slow, earthy voice, like speaking by a fire."),
 "r7":(F,"A telepathic keeper of memories, a woman in an epic space fantasy. Soft, distant, gentle voice, dreamy and slow, almost singing."),
 "r8":((70,200),"A dark priest of an ancient god, a man in his fifties in an epic dark fantasy. Low, quiet, smooth, menacing voice, slow and devout."),
 "r9":((80,220),"A stout dwarf master smith, a man in his fifties in an epic fantasy. Gruff, thick, hearty, deep voice, blunt."),
 "r10":((75,230),"A reptilian warrior king in an epic fantasy, a man with a very deep, hoarse, slow, proud voice, dangerous."),
 "r11":((70,220),"A ghostly lich of a dead star in an epic dark fantasy, a very old man. Dry, hollow, slow, whispering low voice."),
 "r12":((65,190),"A giant king in an epic fantasy, a man with an enormous, extremely deep, slow, booming but calm bass voice."),
 "r13":(F,"A dragon empress in an epic fantasy, a woman in her forties. Majestic, low, velvety, slow and powerful woman's voice."),
 "r14":(M,"A sly space pirate, a man in his thirties in a space adventure. Playful, raspy, relaxed, streetwise voice with a grin."),
}
WOMEN={1,3,4,7,8}
def rows(g):
    for l in (H/f"{g}.txt").read_text().splitlines():
        if l and l[0]!="#": k,*t=[x.strip() for x in l.split(" | ")]; yield k,dict(zip(LANGS,t))
SAY={"ko":lambda s:s.replace("닻을","다츨").replace("돛을","도츨")}
def lines():
    """(clip id, voice, language, text)"""
    out=[]
    for k,t in rows("azure"):
        if k[0] in "mf" and k[1]=="-": who=[i for i in range(13) if (i in WOMEN)==(k[0]=="f")]; c=k[2:]; out+=[(f"az-{i}-{c}",f"az-{i}",l,t[l]) for i in who for l in LANGS]
        elif k[:2]=="s-": out+=[(f"az-{k[2:]}-sign",f"az-{k[2:]}",l,t[l]) for l in LANGS]
        else: out+=[(f"cr-{n}-{k[5:]}",f"cr-{n}",l,t[l]) for n in (1,2,3,4) for l in LANGS]
    for k,t in rows("bluewater"): out+=[(f"bw-{k}","bw-"+k.split("-")[0],l,t[l]) for l in LANGS]
    for k,t in rows("chronica"):
        if k[:4]=="adv-": out+=[(f"hc-{x}-{k[4:]}",f"hc-{x}",l,t[l]) for x in "fm" for l in LANGS]
        else: out+=[(f"hc-{k}",k.split("-")[0],l,t[l]) for l in LANGS]
    return out
if __name__=="__main__":
    a=lines(); print(len(a),"clips",len(CAST),"voices"); assert {x[1] for x in a}==set(CAST),set(CAST)^{x[1] for x in a}
