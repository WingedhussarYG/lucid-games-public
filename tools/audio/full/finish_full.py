"""finish_full.py <scratch> [game-prefix] : trims, levels and places every accepted take, builds the crowd, writes one pack per language."""
import sys,json; from pathlib import Path
S=Path(sys.argv[1]); sys.argv=["x",str(S)]
src=(S/"work/finish.py").read_text(); exec(src[:src.index("rep={}")])
from concurrent.futures import ProcessPoolExecutor
sys.path.insert(0,str(S/"full")); from cast import LANGS,rows,lines
RAW=S/"full/raw"; OUT=S/"full/pack"
GAME={"az":"azure-voyage","cr":"azure-voyage","bw":"bluewater-command","hc":"chronica-divina"}
def mp3(x,k="80k"):
    if x.ndim==1: x=np.stack([x,x],1)
    x=x*min(1,.94/np.abs(x).max())
    return subprocess.run(["ffmpeg","-v","error","-f","f32le","-ar",str(R),"-ac","2","-i","-","-c:a","libmp3lame","-b:a",k,"-map_metadata","-1","-write_xing","0","-f","mp3","-"],input=x.astype("<f4").tobytes(),capture_output=True,check=True).stdout
def one(a):
    n,who,l,text=a; f=RAW/f"{n}.{l}.wav"
    if not f.exists(): return n,l,text,None
    x=level(trim(load(f)))
    if n.startswith(("bw-radar","bw-damage","bw-lookout","bw-air")): x=level(radio(x,.45))
    if n.startswith("hc-r4-"): y=shift(x,.93); k=max(len(x),len(y))+R//12; z=np.zeros(k); z[:len(x)]+=x; z[R//25:R//25+len(y)]+=.55*y; q=shift(x,1.05); z[R//14:R//14+len(q)]+=.35*q; x=level(z)
    sec,wet=ROOM[n[:2]]
    if n.startswith("hc-r1-"): sec,wet=3,.42
    return n,l,text,mp3(room(x,sec,wet))
def crowd(a):
    c,l,text,files=a; rng=np.random.default_rng(len(c)*7+len(l)); ts=[level(trim(load(t))) for t in files]; ts=[t for t in ts if len(t)<3.8*R]
    if not ts: return "crew-"+c,l,text,None
    L=float(np.median([len(t) for t in ts])); ts=[tempo(t,min(1.45,max(.7,len(t)/L))) for t in ts]; N=int(R*4.8); m=np.zeros((N,2)); low=c=="mutiny"
    for i in range(14):
        x=shift(ts[i%len(ts)],float(rng.uniform(.84,1.02))); e=np.abs(x); s=int(np.flatnonzero(e>e.max()*.3)[0]); at=int(R*(.12+abs(rng.normal(0,.4 if low else .055))))+R//5-min(s,R//5); p=rng.uniform(.15,.85); g=rng.uniform(.5,1)
        x=x[:N-at]; m[at:at+len(x),0]+=x*g*np.cos(p*np.pi/2); m[at:at+len(x),1]+=x*g*np.sin(p*np.pi/2)
    m*=(.2 if low else .42)/np.abs(m).max()*1.9; m=np.tanh(m); y=np.stack([room(m[:,k],.9,.25)[:,k] for k in (0,1)],1); e=np.abs(y).max(1); y=y[:np.flatnonzero(e>.012)[-1]+R//10]; return "crew-"+c,l,text,mp3(y)
if __name__=="__main__":
    jobs=[x for x in lines() if not x[0].startswith("cr-")]; T=dict(rows("azure")); cr=[(c,l,T["crew-"+c][l],[RAW/f"cr-{w}-{c}.{l}.wav" for w in (1,2,3,4) if (RAW/f"cr-{w}-{c}.{l}.wav").exists()]) for c in ("go","charge","aye","cheer","mutiny") for l in LANGS]
    with ProcessPoolExecutor(4) as p: got=list(p.map(one,jobs,chunksize=8))+list(p.map(crowd,cr))
    miss=[(n,l) for n,l,_,b in got if b is None]; print("clips",len(got),"missing",len(miss),miss[:8])
    packs={}
    for n,l,t,b in got:
        if b: packs.setdefault((GAME[n[:2]],l),[]).append((n,t,b))
    for (g,l),v in packs.items():
        d=OUT/g; d.mkdir(parents=True,exist_ok=True); at=0; idx={}
        for n,t,b in v: idx[n]=[at,len(b),t]; at+=len(b)
        (d/f"{l}.pack").write_bytes(b"".join(b for _,_,b in v)); (d/f"{l}.json").write_text(json.dumps(idx,ensure_ascii=False,separators=(",",":")))
        print(g,l,len(v),round(at/1e6,2),"MB")
