"""rts/record.py <scratch> <galaxy|realm> <batch> <tries>    Resumable, like full/record.py."""
import sys,json,time,difflib,unicodedata,gc
from pathlib import Path
import numpy as np, soundfile as sf, torch, librosa
from faster_whisper import WhisperModel
from qwen_tts import Qwen3TTSModel
sys.path[:0]=[sys.argv[1]+"/rts",sys.argv[1]+"/full"]
sys.path[:0]=[sys.argv[1]+"/speed"]
from pack import pack
from ears import listen
from phon import alike
from cast import CAST,SAY
from plan import lines,SPOKEN
S=Path(sys.argv[1]); O=S/"rts/raw"; R=S/"full/ref"; O.mkdir(exist_ok=True); R.mkdir(exist_ok=True); torch.set_num_threads(4); T=time.time()
ear=WhisperModel(str(S/"model/ear"),device="cpu",compute_type="int8",cpu_threads=4)
def plain(s): return "".join(c for c in unicodedata.normalize("NFKC",s).lower() if c.isalnum())
def f0(w,r):
    x=librosa.resample(w,orig_sr=r,target_sr=8000); p,v,_=librosa.pyin(x,fmin=60,fmax=600,sr=8000,frame_length=512,hop_length=200); p=p[v]; return float(np.median(p)) if len(p)>5 else 0.
def fit(p,lo,hi): return .5 if p==0 else 1-min(1,max(0,(lo-p)/lo,(p-hi)/hi)*2.5)
def ready16(w,r): return librosa.resample(np.concatenate([np.zeros(r//3,np.float32),w,np.zeros(r//3,np.float32)]),orig_sr=r,target_sr=16000)
def judge(text,w,r,l,rng,quick=None):
    d=len(w)/r; pad=np.concatenate([np.zeros(r//3,np.float32),w,np.zeros(r//3,np.float32)]); x=librosa.resample(pad,orig_sr=r,target_sr=16000)
    # a quick hearing that matches the script settles it; anything else gets the full, slower hearing
    if quick is not None and alike(text,quick,l)>=.9: h=quick
    else: h="".join(s.text for s in ear.transcribe(x,language=l,beam_size=2,temperature=0,without_timestamps=True)[0]).strip()
    s=alike(text,h,l); n=len(plain(text)); room=2+n*(.27 if l in("ko","ja","zh") else .1); p=f0(w,r)
    if d>room or d<.35: s*=.6
    return dict(z=round(s*(.45+.55*fit(p,*rng)),3),s=round(s,2),f0=round(p),d=round(d,2),h=h)
G=S/"rts/log.jsonl"; best={}
if G.exists():
    for l in G.read_text().splitlines(): e=json.loads(l); k=(e["id"],e["l"]); best.setdefault(k,[0,-1]); best[k][0]+=1; best[k][1]=max(best[k][1],e["z"])
m=Qwen3TTSModel.from_pretrained(str(S/"model/base"),device_map="cpu",dtype=torch.bfloat16); P={}
# voices are rendered one at a time: a padded batch of them does not fit in memory
render=m.model.speech_tokenizer.decode
pack(m.model.talker)
REF=[]
def singly(codes):
    # only the last two seconds of the reference are rendered as lead-in; the silence put back in front keeps the library's own cut right
    out=[]
    for c,n in zip(codes,REF):
        k=max(0,n-25); (w,),r=render([{"audio_codes":c["audio_codes"][k:]}]); out.append(np.concatenate([np.zeros(round(k*len(w)/(len(c["audio_codes"])-k)),np.float32),w]))
    return out,r
m.model.speech_tokenizer.decode=singly
L=[x for x in lines() if x[0]==sys.argv[2]]; B=int(sys.argv[3]); tries=int(sys.argv[4])
for w in {x[2] for x in L}: P[w]=m.create_voice_clone_prompt(ref_audio=str(R/f"{w}.wav"),ref_text=(R/f"{w}.txt").read_text())
CJK=("ko","ja","zh"); GOOD={1:.72,2:.62,3:.55}
def score(x,w,r,h):
    e=judge(x[6],w,r,x[4],CAST[x[2]][0],h)
    # A reconstructed language is only borrowed by the ear: what counts is that everything was said, once, in the right voice.
    if x[5]==3: n=len(plain(x[6])); ok=.35<e["d"]<1.6+n*(.27 if x[4] in CJK else .1); e["z"]=round((1 if ok else .4)*(.45+.55*fit(e["f0"],*CAST[x[2]][0]))*(.55+.45*min(1,e["s"]*1.6)),3)
    return e
done=0; print("ready",round(time.time()-T),len(L),flush=True)
for rnd in range(tries):
    todo=[x for x in L if best.get((x[1],x[3]),[0,-1])[0]<=rnd and best.get((x[1],x[3]),[0,-1])[1]<GOOD[x[5]] and not (rnd>1 and x[5]>1)]
    todo.sort(key=lambda x:len(plain(x[6]))*(2.6 if x[4] in CJK else 1)); print("round",rnd,len(todo),flush=True)
    for i in range(0,len(todo),B):
        b=todo[i:i+B]; t=time.time(); torch.manual_seed(1000*rnd+i+5); n=max(len(plain(x[6]))*(3.4 if x[4] in CJK else 1.35) for x in b)
        REF[:]=[P[x[2]][0].ref_code.shape[0] for x in b]
        with torch.inference_mode(): ws,r=m.generate_voice_clone(text=[SAY.get(x[4],str)(x[6]) for x in b],language=[SPOKEN[x[4]] for x in b],voice_clone_prompt=[P[x[2]][0] for x in b],max_new_tokens=int(26+n))
        ws=[np.asarray(w,np.float32) for w in ws]; hs=listen(ear,[(ready16(w,r),x[4]) for x,w in zip(b,ws)])
        with G.open("a") as f:
            for x,w,h in zip(b,ws,hs):
                e=score(x,w,r,h); v=best.setdefault((x[1],x[3]),[0,-1])
                if e["z"]>v[1]: v[1]=e["z"]; (O/x[3]).mkdir(exist_ok=True); sf.write(O/x[3]/f"{x[1]}.wav",w,r)
                v[0]+=1; f.write(json.dumps(dict(id=x[1],l=x[3],g=x[5],**e),ensure_ascii=False)+"\n")
        done+=len(b)
        if i//B%4==0: print(round(time.time()-T),f"r{rnd} {i+len(b)}/{len(todo)} {time.time()-t:.0f}s",flush=True)
print("done",flush=True)
