"""Trim, level and place every chosen take; layer the crew into a crowd."""
import json,subprocess,sys
from pathlib import Path
import numpy as np, soundfile as sf
from scipy.signal import butter,sosfilt,resample_poly,fftconvolve
S=Path(sys.argv[1]); V=S/"out/voice"; O=S/"page/v"; R=44100
def load(p):
    x,r=sf.read(p,dtype="float32"); x=x if x.ndim==1 else x.mean(1); g=np.gcd(R,r); return resample_poly(x,R//g,r//g)
def trim(x):
    h=R//100; e=np.sqrt((x[:len(x)//h*h].reshape(-1,h)**2).mean(1)); on=np.flatnonzero(e>e.max()*.03); a=max(0,on[0]*h-R//50); b=min(len(x),on[-1]*h+R//7); y=x[a:b].copy(); n=R//25; y[-n:]*=np.linspace(1,0,n); return y
def tempo(x,k): return np.frombuffer(subprocess.run(['ffmpeg','-v','error','-f','f32le','-ar',str(R),'-ac','1','-i','-','-af',f'atempo={k:.3f}','-f','f32le','-'],input=np.asarray(x).astype('<f4').tobytes(),capture_output=True,check=True).stdout,np.float32)
def level(x,t=.17):
    x=sosfilt(butter(2,75,"high",fs=R,output="sos"),x); h=R//20; e=np.sqrt((x[:len(x)//h*h].reshape(-1,h)**2).mean(1)); x=x*t/np.sqrt((e[e>e.max()*.25]**2).mean()); return np.where(np.abs(x)>.6,np.sign(x)*(.6+.32*np.tanh((np.abs(x)-.6)/.32)),x)
def room(x,sec,wet,lo=250,hi=4200):
    rng=np.random.default_rng(3); n=int(sec*1.2*R); t=np.arange(n)/R; out=[]
    for c in range(2):
        ir=sosfilt(butter(1,[lo,hi],"band",fs=R,output="sos"),rng.standard_normal(n))*np.exp(-6.9*t/sec)*np.clip((t-.008)/.01,0,1); ir/=np.sqrt((ir**2).sum()); p=np.concatenate([x,np.zeros(n)]); out.append(p+wet*fftconvolve(p,ir)[:len(p)])
    return np.stack(out,1)
def radio(x,k=.55):
    b=sosfilt(butter(3,[380,3300],"band",fs=R,output="sos"),x); b=np.tanh(b*3)/2.2; n=sosfilt(butter(2,[600,3000],"band",fs=R,output="sos"),np.random.default_rng(1).standard_normal(len(x)))*.006; return x*(1-k)+(b+n)*k
def shift(x,k): i=np.arange(0,len(x)-1,k); return np.interp(i,np.arange(len(x)),x)
def tempo(x,k): return np.frombuffer(subprocess.run(["ffmpeg","-v","error","-f","f32le","-ar",str(R),"-ac","1","-i","-","-af",f"atempo={k:.3f}","-f","f32le","-"],input=x.astype("<f4").tobytes(),capture_output=True,check=True).stdout,np.float32)
def save(n,x):
    if x.ndim==1: x=np.stack([x,x],1)
    m=np.abs(x).max(); x=x*min(1,.94/m)
    subprocess.run(["ffmpeg","-y","-v","error","-f","f32le","-ar",str(R),"-ac","2","-i","-","-c:a","libmp3lame","-b:a","96k","-map_metadata","-1",str(O/f"{n}.mp3")],input=x.astype("<f4").tobytes(),check=True); return round(len(x)/R,2)
ROOM={"az":(.5,.12),"bw":(.45,.16),"hc":(2.6,.38),"wr":(.8,.14),"cw":(1.5,.24)}
rep={}
for f in sorted(V.glob("*.wav")):
    n=f.stem; g=n[:2]
    if "crew" in n: continue
    x=level(trim(load(f)))
    if n.startswith(("bw-radar","bw-damage","bw-lookout","cw-pilot")): x=level(radio(x,.45 if n[0]=="b" else .6))
    if n.startswith("hc-kabila"): y=shift(x,.93); k=max(len(x),len(y))+R//12; z=np.zeros(k); z[:len(x)]+=x; z[R//25:R//25+len(y)]+=.55*y; q=shift(x,1.05); z[R//14:R//14+len(q)]+=.35*q; x=level(z)
    if n.startswith("cw-tribe"): x=level(tempo(shift(x,.78),1.18))  # a giant: throat and pitch both larger
    sec,wet=ROOM[g]
    if n.startswith(("cw-kingdom","cw-saint","hc-hetebozan")): sec,wet=3,.42
    rep[n]=save(n,room(x,sec,wet))
for c in ("aye","go","cheer"): # nine to twelve men and women, never quite together
    rng=np.random.default_rng(len(c)); ts=[t for w in (1,2,3) for t in sorted((V/"takes").glob(f"az-crew{w}-{c}.*.wav"))]
    ts=[level(trim(load(t))) for t in ts]; ts=[t for t in ts if len(t)<3.8*R]
    if not ts: continue
    L=float(np.median([len(t) for t in ts])); ts=[tempo(t,min(1.45,max(.7,len(t)/L))) for t in ts] # the crowd shouts at one pace
    N=int(R*4.8); m=np.zeros((N,2))
    for i in range(14):
        x=shift(ts[i%len(ts)],float(rng.uniform(.84,1.02))); e=np.abs(x); a=int(np.flatnonzero(e>e.max()*.3)[0]); at=int(R*(.12+abs(rng.normal(0,.055))))+R//5-min(a,R//5); p=rng.uniform(.15,.85); g=rng.uniform(.5,1)
        x=x[:N-at]; m[at:at+len(x),0]+=x*g*np.cos(p*np.pi/2); m[at:at+len(x),1]+=x*g*np.sin(p*np.pi/2)
    m*=.42/np.abs(m).max()*1.9; m=np.tanh(m); y=np.stack([room(m[:,k],.9,.25)[:,k] for k in (0,1)],1); e=np.abs(y).max(1); y=y[:np.flatnonzero(e>.02)[-1]+R//10]; rep["az-crew-"+c]=save("az-crew-"+c,y)
print(json.dumps(rep))
