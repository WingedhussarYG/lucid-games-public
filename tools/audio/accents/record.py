"""record.py [languages] : records every line of plan.py with a native, shouting reference for each accent.
The reference gives the accent and the heat, the cast of galaxy/lines.py (or a designed voice) gives the throat."""
import os,sys,json,time
from pathlib import Path
import numpy as np, soundfile as sf, torch, librosa
H=Path(__file__).resolve().parent; A=H.parent; sys.path[:0]=[str(A/"speed"),str(H)]
from pack import pack
from ears import listen
from phon import alike
import plan
from copy import copy
from faster_whisper import WhisperModel
from qwen_tts import Qwen3TTSModel
W=Path(os.environ["ACCENT_WORK"]); O=W/"full"; O.mkdir(exist_ok=True); REFS=json.loads((H/"refs.json").read_text())
FULL=dict(ko="Korean",en="English",de="German",fr="French",es="Spanish",ja="Japanese",zh="Chinese",ru="Russian"); torch.set_num_threads(4)
ear=WhisperModel(str(W/"ear"),device="cpu",compute_type="int8",cpu_threads=4); m=Qwen3TTSModel.from_pretrained(str(W/"base"),device_map="cpu",dtype=torch.bfloat16); pack(m.model.talker)
m.model.speech_tokenizer.model.float(); render=m.model.speech_tokenizer.decode; REF=[]
def singly(codes):
    out=[]
    for c,n in zip(codes,REF): k=max(0,n-25); (w,),r=render([{"audio_codes":c["audio_codes"][k:]}]); out.append(np.concatenate([np.zeros(round(k*len(w)/(len(c["audio_codes"])-k)),np.float32),w]))
    return out,r
m.model.speech_tokenizer.decode=singly
C={}
def clone(wav,txt):
    if wav not in C: C[wav]=m.create_voice_clone_prompt(ref_audio=str(wav),ref_text=txt)[0]
    return C[wav]
def prompt(l,a,g,v):
    """accent reference + throat"""
    if a=="KR": k=("bw-gunner","bw-air","bw-officer")[v] if (l,g)==("ko","dead") else plan.gal.WHO[g][v]; F=A/"full/ref"; return clone(F/f"{k}.wav",(F/f"{k}.txt").read_text())
    r=REFS.get(f"{l}-{a}") or REFS[a]; p=copy(clone(H/"ref"/f"{r['wav']}.wav",r["text"])); mix=r.get("mix",.6)
    e=(1-mix-r.get("throat_mix",0))*p.ref_spk_embedding.float()
    if mix: k=plan.gal.WHO[g][v]; F=A/"full/ref"; e=e+mix*clone(F/f"{k}.wav",(F/f"{k}.txt").read_text()).ref_spk_embedding.float()
    if "throat" in r: e=e+r["throat_mix"]*clone(H/"ref"/f"{r['throat']}.wav",r["throat_text"]).ref_spk_embedding.float()
    p.ref_spk_embedding=e.to(p.ref_spk_embedding.dtype)
    return p
def spoken(l,a): return REFS.get(f"{l}-{a}",{}).get("as",l)
def say(b,seed,room=1.):
    P=[prompt(x[1],x[2],x[3],x[4]) for x in b]; REF[:]=[p.ref_code.shape[0] for p in P]; torch.manual_seed(seed); n=max(len(x[5])*(2.6 if x[1] in("ko","ja","zh") else 1.) for x in b)*room
    T=[]
    for x in b:
        T.append(x[5])
    with torch.inference_mode(): ws,r=m.generate_voice_clone(text=T,language=[FULL[spoken(x[1],x[2])] for x in b],voice_clone_prompt=P,max_new_tokens=int(20+n))
    return [np.asarray(w,np.float32) for w in ws],r
def hear(b,ws,r):
    z=np.zeros(r//3,np.float32); return listen(ear,[(librosa.resample(np.concatenate([z,w,z]),orig_sr=r,target_sr=16000),x[1]) for x,w in zip(b,ws)])
def pitch(w,r):
    a,v,_=librosa.pyin(librosa.resample(w,orig_sr=r,target_sr=11025),fmin=65,fmax=600,sr=11025,frame_length=1024); return float(np.nanmedian(a)) if v.any() else 0.

def score(x,w,r,h):
    s=alike(x[5],h,x[1]); d=len(w)/r; n=len(x[5])*(2.6 if x[1] in("ko","ja","zh") else 1.); p=pitch(w,r)
    if d<.5 or d>1.1+n*.085: s-=.25                      # cut short, or said twice
    if p>310: s-=.12+min(.2,(p-310)/400)                   # shrill
    if p<95: s-=.2
    return round(s,3),round(d,2),round(p)
if __name__=="__main__":
    only=sys.argv[1].split(",") if len(sys.argv)>1 else plan.LANGS; J=[x for x in plan.raw() if x[1] in only and x[2]!="SCOT"]; log=W/"full.jsonl"; best={}; T=time.time()
    if log.exists():
        for z in log.read_text().splitlines(): e=json.loads(z); q=best.setdefault((e["l"],e["i"]),[0,-9]); q[0]+=e["s"]>-5; q[1]=-9 if e["s"]<-5 else max(q[1],e["s"])
    B=int(os.environ.get("BATCH","16")); rounds=int(os.environ.get("ROUNDS","4"))
    for rnd in range(rounds):
        todo=[x for x in J if best.get((x[1],x[0]),[0,-9])[1]<(.86 if rnd<3 else .76) and (rnd or best.get((x[1],x[0]),[0,-9])[0]==0)]
        todo.sort(key=lambda x:(plan.LANGS.index(x[1]),len(x[5]))); print("round",rnd,len(todo),flush=True)
        for i in range(0,len(todo),B):
            b=todo[i:i+B]; t=time.time(); ws,r=say(b,int(os.environ.get("SEED","0"))+100*rnd+i%97+7,1+.15*rnd); g=time.time()-t; hs=hear(b,ws,r)
            with log.open("a") as f:
                for x,w,h in zip(b,ws,hs):
                    s,d,p=score(x,w,r,h); q=best.setdefault((x[1],x[0]),[0,-9]); q[0]+=1
                    if s>q[1]: q[1]=s; (O/x[1]).mkdir(exist_ok=True); sf.write(O/x[1]/f"{x[0]}.wav",w,r)
                    f.write(json.dumps(dict(i=x[0],l=x[1],a=x[2],s=s,d=d,p=p,t=x[5],h=h[:90]),ensure_ascii=False)+"\n")
            print(round(time.time()-T),f"r{rnd} {i+len(b)}/{len(todo)} gen {g:.0f} all {time.time()-t:.0f}s",flush=True)
    print("finished",flush=True)
