"""record.py <scratch> design | clone    Resumable: every accepted take is on disk with its score."""
import sys,json,time,difflib,unicodedata,gc
from pathlib import Path
import numpy as np, soundfile as sf, torch, librosa
from faster_whisper import WhisperModel
from qwen_tts import Qwen3TTSModel
sys.path[:0]=[sys.argv[1]+"/speed"]
from pack import pack
from ears import listen
from phon import alike
from cast import *
S=Path(sys.argv[1]); O=S/"full/raw"; R=S/"full/ref"; O.mkdir(exist_ok=True); R.mkdir(exist_ok=True); torch.set_num_threads(4); T=time.time()
ear=WhisperModel(str(S/"model/ear"),device="cpu",compute_type="int8",cpu_threads=4)
# four sailors shout together, so one voice of the crew only has to say the right words
def good(k): return .42 if k.startswith('cr-') else .72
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
if sys.argv[2]=="design":
    m=None
    for who,(rng,src) in CAST.items():
        if (R/f"{who}.wav").exists(): continue
        if isinstance(src,tuple): w,r=sf.read(S/src[0],dtype="float32"); sf.write(R/f"{who}.wav",w,r); (R/f"{who}.txt").write_text(src[1]); continue
        m=m or Qwen3TTSModel.from_pretrained(str(S/"model/vd"),device_map="cpu",dtype=torch.bfloat16); text=CALM if who[0]=="r" or who in("bw-staff","az-7","az-10","az-12","bw-air") else REFTEXT; torch.manual_seed(len(src)+7); k=4
        ws,r=m.generate_voice_design(text=[text]*k,language=["Korean"]*k,instruct=[src]*k,max_new_tokens=85)
        q=[judge(text,np.asarray(w,np.float32),r,"ko",(rng[0],rng[1]*.92)) for w in ws]; b=max(range(k),key=lambda i:q[i]["z"]); sf.write(R/f"{who}.wav",np.asarray(ws[b],np.float32),r); (R/f"{who}.txt").write_text(text)
        print(round(time.time()-T),who,[(x["z"],x["f0"],x["d"]) for x in q],"->",b,flush=True)
else:
    G=S/"full/log.jsonl"; best={}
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
    for w in CAST: P[w]=m.create_voice_clone_prompt(ref_audio=str(R/f"{w}.wav"),ref_text=(R/f"{w}.txt").read_text())
    print("ready",round(time.time()-T),flush=True); B=int(sys.argv[3]) if len(sys.argv)>3 else 16; tries=int(sys.argv[4]) if len(sys.argv)>4 else 3; only=sys.argv[5] if len(sys.argv)>5 else ""
    L=[x for x in lines() if x[0].startswith(tuple(only.split(",")))]; done=0
    for rnd in range(tries):
        todo=[x for x in L if best.get((x[0],x[2]),[0,-1])[0]<=rnd and best.get((x[0],x[2]),[0,-1])[1]<good(x[0])]
        todo.sort(key=lambda x:len(plain(x[3]))*(2.6 if x[2] in("ko","ja","zh") else 1)); print("round",rnd,len(todo),flush=True)
        for i in range(0,len(todo),B):
            b=todo[i:i+B]; t=time.time(); torch.manual_seed(1000*rnd+i); n=max(len(plain(x[3]))*(3.4 if x[2] in("ko","ja","zh") else 1.35) for x in b)
            REF[:]=[P[x[1]][0].ref_code.shape[0] for x in b]
            with torch.inference_mode(): ws,r=m.generate_voice_clone(text=[SAY.get(x[2],str)(x[3]) for x in b],language=[FULL[x[2]] for x in b],voice_clone_prompt=[P[x[1]][0] for x in b],max_new_tokens=int(26+n))
            g=time.time()-t; ws=[np.asarray(w,np.float32) for w in ws]; hs=listen(ear,[(ready16(w,r),x[2]) for x,w in zip(b,ws)])
            with G.open("a") as f:
                for x,w,h in zip(b,ws,hs):
                    e=judge(x[3],w,r,x[2],CAST[x[1]][0],h); k=(x[0],x[2]); v=best.setdefault(k,[0,-1])
                    if e["z"]>v[1]: v[1]=e["z"]; sf.write(O/f"{x[0]}.{x[2]}.wav",w,r)
                    v[0]+=1; f.write(json.dumps(dict(id=x[0],l=x[2],**e),ensure_ascii=False)+"\n")
            done+=len(b); print(round(time.time()-T),f"r{rnd} {i+len(b)}/{len(todo)} gen {g:.0f}s all {time.time()-t:.0f}s good {sum(v[1]>=good(k[0]) for k,v in best.items())}/{len(best)}",flush=True)
print("done",flush=True)
