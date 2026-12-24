"""voice.py design <langs> | clone <langs> [takes] [key,key...]   resumable; keeps the most urgent take among those that say the right words."""
import sys,json,time,re
from pathlib import Path
import numpy as np, soundfile as sf, torch, librosa
S=Path(__file__).resolve().parent.parent; sys.path[:0]=[str(S/"bluewater"),str(S/"speed")]
from faster_whisper import WhisperModel
from qwen_tts import Qwen3TTSModel
from pack import pack; from ears import listen; from phon import alike,plain
from cast import *
B=S/"bluewater"; T=time.time(); torch.set_num_threads(4); L=sys.argv[2].split(",")
ear=WhisperModel(str(S/"model/ear"),device="cpu",compute_type="int8",cpu_threads=4)
def r16(w,r): return librosa.resample(np.concatenate([np.zeros(r//3,np.float32),w,np.zeros(r//3,np.float32)]),orig_sr=r,target_sr=16000)
def urgent(w,r,text,l):
    """speed, pitch and vocal effort: a shout has far more energy above 1 kHz than a quiet voice"""
    e=librosa.feature.rms(y=w,frame_length=1024,hop_length=256)[0]; on=e>e.max()*.08; d=on.sum()*256/r
    y=librosa.resample(w,orig_sr=r,target_sr=8000); p,v,_=librosa.pyin(y,fmin=70,fmax=600,sr=8000,frame_length=512,hop_length=160); p=p[v]
    X=np.abs(np.fft.rfft(w))**2; f=np.fft.rfftfreq(len(w),1/r); tilt=10*np.log10(X[(f>1000)&(f<5000)].sum()/X[(f>80)&(f<1000)].sum())
    n=len(plain(text)); gap=int(on[np.flatnonzero(on)[0]:np.flatnonzero(on)[-1]].size-on.sum())*256/r
    return dict(rate=round(n/max(d,.1),1),f0=round(float(np.median(p))) if len(p)>4 else 0,span=round(float(12*np.log2(np.percentile(p,95)/np.percentile(p,10))),1) if len(p)>4 else 0,tilt=round(float(tilt),1),gap=round(gap,2),d=round(len(w)/r,2))
def score(m,l,rng):
    base=7 if l in("ko","ja","zh") else 15; s=min(1.5,m["rate"]/base)+max(-.6,min(.3,(m["tilt"]+6)/20))+min(.2,m["span"]/50)-min(.5,m["gap"]*.4)
    if rng[0]>150: s+=max(-.5,min(.35,(m["tilt"]+6)/12))+min(.3,(m["rate"]/base-1)*.8)  # women: effort and speed count more
    if m["f0"]>rng[1]: s-=.6+3*np.log2(m["f0"]/rng[1])  # a high voice sounds like a child
    if 0<m["f0"]<rng[0]: s-=.8
    return round(float(s),3)
# a take that begins with leftovers of the reference sentence is worthless, however well the rest is spoken
TAILS={l:["".join(re.findall(r"[^.!?。！]+[.!?。！]+",REF[l])[-n:]) for n in(1,2)]+[REF[l][-6:]] for l in LANGS}
def judge(ws,r,items):
    hs=listen(ear,[(r16(w,r),l) for w,(l,t,g) in zip(ws,items)]); out=[]
    for w,h,(l,t,g) in zip(ws,hs,items):
        m=urgent(w,r,t,l); s=alike(t,h,l); s-=.4*any(alike(x+" "+t,h,l)>s+.02 for x in TAILS[l]); out.append(dict(ok=round(s,2),u=score(m,l,g),h=h,**m))
    return out
if sys.argv[1]=="design":
    m=Qwen3TTSModel.from_pretrained(str(S/"model/vd"),device_map="cpu",dtype=torch.bfloat16); pack(m.model.talker); print("ready",round(time.time()-T),flush=True); K=8
    for l in L:
        for who,(g,d) in CAST.items():
            if len(sys.argv)>3 and who not in sys.argv[3].split(","): continue
            f=B/f"ref/{who}.{l}.wav"
            if f.exists(): continue
            K=8 if g[0]>150 else 6
            torch.manual_seed(len(d)*7+len(l)); 
            loud=[g[0]<150 and i%2==1 for i in range(K)]; W=g[0]>150; tx=[(half(REF[l]) if W and i%4!=3 else REF[l] if x else calm(REF[l])) for i,x in enumerate(loud)]  # deeper men survive the shouted version
            with torch.inference_mode(): ws,r=m.generate_voice_design(text=tx,language=[FULL[l]]*K,instruct=[d+(RUSH[i%2] if W else STYLE[i%3 if not loud[i] else 1]) for i in range(K)],max_new_tokens=85)
            ws=[np.asarray(w,np.float32) for w in ws]; q=judge(ws,r,[(l,REF[l],g)]*K); b=max(range(K),key=lambda i:(q[i]["ok"]>=.7)*2+q[i]["u"]); sf.write(f,ws[b],r); f.with_suffix(".txt").write_text(tx[b])
            for i in range(K): sf.write(B/f"ref/{who}.{l}.cand{i}.wav",ws[i],r)
            print(round(time.time()-T),who,l,[(x["ok"],x["u"],x["rate"],x["f0"],x["tilt"]) for x in q],"->",b,flush=True)
else:
    N=int(sys.argv[3]) if len(sys.argv)>3 else 3; only=set(sys.argv[4].split(",")) if len(sys.argv)>4 else None; G=B/"log.jsonl"; best={}
    for e in map(json.loads,G.read_text().splitlines()) if G.exists() else []: v=best.setdefault((e["id"],e["l"]),[0,-9]); v[0]+=1; v[1]=max(v[1],e["v"])
    m=Qwen3TTSModel.from_pretrained(str(S/"model/base"),device_map="cpu",dtype=torch.bfloat16); render=m.model.speech_tokenizer.decode; pack(m.model.talker); RL=[]
    def singly(codes):
        out=[]
        for c,n in zip(codes,RL):
            k=max(0,n-25); (w,),r=render([{"audio_codes":c["audio_codes"][k:]}]); out.append(np.concatenate([np.zeros(round(k*len(w)/(len(c["audio_codes"])-k)),np.float32),w]))
        return out,r
    m.model.speech_tokenizer.decode=singly; A=[x for x in lines() if x[2] in L and (not only or x[0] in only)]
    P={(w,l):m.create_voice_clone_prompt(ref_audio=str(B/f"ref/{w}.{l}.wav"),ref_text=(B/f"ref/{w}.{l}.txt").read_text())[0] for w,l in {(x[1],x[2]) for x in A}}; print("ready",round(time.time()-T),len(A),flush=True); W=16
    for rnd in range(N):
        todo=sorted([x for x in A if best.get((x[0],x[2]),[0,-9])[0]<=rnd and (rnd<2 or best.get((x[0],x[2]),[0,-9])[1]<4.45)],key=lambda x:len(plain(x[3]))*(2.6 if x[2] in("ko","ja","zh") else 1))
        for i in range(0,len(todo),W):
            b=todo[i:i+W]; torch.manual_seed(100*rnd+i+3); RL[:]=[P[x[1],x[2]].ref_code.shape[0] for x in b]; n=max(len(plain(x[3]))*(3.2 if x[2] in("ko","ja","zh") else 1.3) for x in b)
            with torch.inference_mode(): ws,r=m.generate_voice_clone(text=[(half,calm)[rnd%2](x[3]) if rnd>=2 else x[3] for x in b],language=[FULL[x[2]] for x in b],voice_clone_prompt=[P[x[1],x[2]] for x in b],max_new_tokens=int(24+n))
            ws=[np.asarray(w,np.float32) for w in ws]; q=judge(ws,r,[(x[2],x[3],CAST[x[1]][0]) for x in b])
            with G.open("a") as f:
                for x,w,e in zip(b,ws,q):
                    v=round((e["ok"]>=.75)*3+e["ok"]+e["u"],3); z=best.setdefault((x[0],x[2]),[0,-9]); z[0]+=1
                    if v>z[1]: z[1]=v; sf.write(B/f"raw/{x[0]}.{x[2]}.wav",w,r)
                    f.write(json.dumps(dict(id=x[0],l=x[2],v=v,**e),ensure_ascii=False)+"\n")
            print(round(time.time()-T),f"r{rnd} {i+len(b)}/{len(todo)} right words {sum(v[1]>=3 for v in best.values())}/{len(best)}",flush=True)
print("done",flush=True)
