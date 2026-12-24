import difflib,json,sys,unicodedata,time
from pathlib import Path
import numpy as np, soundfile as sf, torch
from faster_whisper import WhisperModel
from qwen_tts import Qwen3TTSModel
from lines import *
S=Path(sys.argv[1]); OUT=S/"out/voice"; torch.set_num_threads(4)
ear=WhisperModel(str(S/"model/ear"),device="cpu",compute_type="int8",cpu_threads=4)
plain=lambda s:"".join(c for c in unicodedata.normalize("NFKC",s).lower() if c.isalnum())
log=json.loads((OUT/"heard.json").read_text()) if (OUT/"heard.json").exists() else {}
def judge(text,w,r,lang):
    pad=np.concatenate([np.zeros(r//2,np.float32),w,np.zeros(r//2,np.float32)])
    x=np.interp(np.arange(0,len(pad),r/16000),np.arange(len(pad)),pad).astype(np.float32)
    h="".join(s.text for s in ear.transcribe(x,language=lang,beam_size=3,temperature=0,without_timestamps=True)[0]).strip()
    s=difflib.SequenceMatcher(None,plain(text),plain(h)).ratio()
    room=1.6+len(plain(text))*(.26 if lang in("ko","ja","zh") else .1)
    if len(w)/r>room+.6: s*=.6
    return round(s,2),h
def keep(name,text,takes,r,lang):
    """takes: list of waves; every take is stored, the best reading becomes the clip."""
    got=[]
    for i,w in enumerate(takes):
        w=np.asarray(w,np.float32); s,h=judge(text,w,r,lang); got.append((s,h,round(len(w)/r,2))); sf.write(OUT/f"takes/{name}.{i}.wav",w,r)
    k=max(range(len(got)),key=lambda i:got[i][0]); sf.write(OUT/f"{name}.wav",np.asarray(takes[k],np.float32),r)
    log[name]=dict(text=text,takes=got,best=k); (OUT/"heard.json").write_text(json.dumps(log,ensure_ascii=False,indent=1)); print(round(time.time()-T),name,got,flush=True)
T=time.time(); (OUT/"takes").mkdir(parents=True,exist_ok=True)
if sys.argv[2]=="design":
    m=Qwen3TTSModel.from_pretrained(str(S/"model/vd"),device_map="cpu",dtype=torch.bfloat16); print("loaded",time.time()-T,flush=True)
    for who,(lang,how,lines) in QWEN.items():
        n=f"{who}-{lines[0][0]}"
        if n in log: continue
        torch.manual_seed(len(who)*7+1); k=3
        ws,r=m.generate_voice_design(text=[lines[0][1]]*k,language=[LANG[lang]]*k,instruct=[how]*k,max_new_tokens=80)
        keep(n,lines[0][1],ws,r,{"wr-la":"la","wr-mn":"mn"}.get(who,lang))
else:
    m=Qwen3TTSModel.from_pretrained(str(S/"model/base"),device_map="cpu",dtype=torch.bfloat16); print("loaded",time.time()-T,flush=True)
    for who,(lang,how,lines) in QWEN.items():
        rest=[(lang,c,t) for c,t in lines[1:]]+MORE.get(who,[]); rest=[x for x in rest if f"{who}-{x[1]}" not in log]
        if not rest: continue
        k=2; torch.manual_seed(5)
        p=m.create_voice_clone_prompt(ref_audio=str(OUT/f"{who}-{lines[0][0]}.wav"),ref_text=lines[0][1])
        ws,r=m.generate_voice_clone(text=[t for _,_,t in rest for _ in range(k)],language=[LANG[l] for l,_,_ in rest for _ in range(k)],voice_clone_prompt=p*(k*len(rest)),max_new_tokens=80)
        for i,(l,c,t) in enumerate(rest): keep(f"{who}-{c}",t,ws[i*k:i*k+k],r,{"wr-la":"la","wr-mn":"mn"}.get(who,l))
print("done",flush=True)
