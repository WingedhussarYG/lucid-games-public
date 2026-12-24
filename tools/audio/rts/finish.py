"""rts/finish.py <scratch>    Trims, levels and places every accepted take of the two real-time games; one pack per language."""
import sys,json; from pathlib import Path
S=Path(sys.argv[1]); sys.argv=["x",str(S)]
src=(S/"work/finish.py").read_text(); exec(src[:src.index("rep={}")])
from concurrent.futures import ProcessPoolExecutor
sys.path[:0]=[str(S/"rts")]; from plan import lines,realm,KEYS,SPK
RAW=S/"rts/raw"; OUT=S/"rts/pack"
def mp3(x):
    x=x.mean(1) if x.ndim>1 else x; x=x*min(1,.94/np.abs(x).max())
    # one channel: the engine places every voice where its unit stands
    return subprocess.run(["ffmpeg","-v","error","-f","f32le","-ar",str(R),"-ac","1","-i","-","-c:a","libmp3lame","-ar","32000","-b:a","48k","-map_metadata","-1","-write_xing","0","-f","mp3","-"],input=x.astype("<f4").tobytes(),capture_output=True,check=True).stdout
def throat(x,k):
    y=shift(x,k); return tempo(y,1/k) if abs(k-1)>.02 else y      # another throat at the same pace
def one(a):
    game,l,n,src,k,fx=a; f=RAW/l/f"{src}.wav"
    if not f.exists(): return game,l,n,None,0
    x=level(trim(load(f)))
    if k!=1: x=level(throat(x,k))
    if fx=="radio": x=level(radio(x,.4))
    if fx=="many":
        y=shift(x,.92); q=shift(x,1.06); N=max(len(x),len(y),len(q))+R//12; z=np.zeros(N); z[:len(x)]+=x; z[R//25:R//25+len(y)]+=.55*y; z[R//14:R//14+len(q)]+=.35*q; x=level(z)
    if fx=="deep": y=shift(x,.86); N=max(len(x),len(y))+R//20; z=np.zeros(N); z[:len(x)]+=.8*x; z[R//40:R//40+len(y)]+=.7*y; x=level(z)
    sec,wet={"deep":(2.2,.3),"holy":(2.6,.3)}.get(fx,(.6,.1)); b=mp3(room(x,sec,wet)); return game,l,n,b,round(len(x)/R,2)
def jobs():
    for game,n,w,l,sp,g,t in lines():
        if game=="galaxy":
            p=n.split("-")[0]; fx={"swarm":"many","dead":"deep","holy":"holy"}.get(p,""); fx="radio" if n.split("-")[1:2]==["1"] and p in("powers","machine") else fx; yield game,l,n,n,1,fx
            if p=="swarm" and n.split("-")[1]=="0": yield game,l,n.replace("swarm-0","swarm-1"),n,.88,fx
        else: yield game,l,n,n,1,""
    for l,e,car,g,t in realm():
        if e=="q":
            if g>1:
                for i,src,k0 in (("1","0",.94),("2","4",1.12),("5","3",.9)):
                    for k in KEYS[:6]: yield "realm",l,f"{i}-{k}",f"{src}-{k}",k0,""
            continue
        have={"0":KEYS[:6],"1":("a1","s1","m1"),"3":("s1","m1"),"4":("s1","a1")}
        for i,k0 in (("0",1),("1",1),("2",.93),("3",1),("4",1),("5",.95)):
            for k in KEYS[:6]:
                if k in have.get(i,()): yield "realm",l,f"{i}-{k}",f"{i}-{k}",1,""
                else:
                    # the same words, already spoken by a neighbour, in this speaker's register
                    src="3" if i=="5" and k in have["3"] else "0"; yield "realm",l,f"{i}-{k}",f"{src}-{k}",{"1":.95,"2":.93,"3":1.05,"4":.87,"5":.94}[i],""
        for k in("age","win","alarm","wood","farm","build"): yield "realm",l,k,k,1,""
if __name__=="__main__":
    J=list(jobs())
    with ProcessPoolExecutor(3) as p: got=list(p.map(one,J,chunksize=16))
    miss=[(l,n) for g,l,n,b,_ in got if b is None]; print("clips",len(got),"missing",len(miss),miss[:6]); packs={}
    for g,l,n,b,d in got:
        if b: packs.setdefault((g,l),[]).append((n,b))
    T={"galaxy":0,"realm":0}
    for (g,l),v in packs.items():
        d=OUT/g; d.mkdir(parents=True,exist_ok=True); at=0; idx={}
        for n,b in v: idx[n]=[at,len(b)]; at+=len(b)
        (d/f"{l}.pack").write_bytes(b"".join(b for _,b in v)); (d/f"{l}.json").write_text(json.dumps(idx,separators=(",",":"))); T[g]+=at
    print({g:round(v/1e6,1) for g,v in T.items()},"MB",len(packs),"packs")
