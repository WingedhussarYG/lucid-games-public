"""build.py <old packs> <recordings> <out> [languages]: trims, deepens, textures and levels every line, one pack per language.
The Korean-voiced clips of the previous packs are kept byte for byte; equal clips are stored once and shared by several keys."""
import sys,json,re,subprocess,os,hashlib
from pathlib import Path
import numpy as np, soundfile as sf
from concurrent.futures import ProcessPoolExecutor
H=Path(__file__).resolve().parent; A=H.parent; sys.path.insert(0,str(H))
OLD,RAW,OUT=map(Path,sys.argv[1:4]); src=(A/"work/finish.py").read_text(); arg=sys.argv; sys.argv=["x",str(A)]; exec(src[:src.index("rep={}")]); sys.argv=arg
import plan,throats
SUF=dict(BARB="b",EVIL="e",FROG="f",MECH="m"); KBPS="24k"; T={(g,k):c for g,k,c in plan.gal.table()}
def enc(x):
    x=x*min(1,.94/np.abs(x).max()); return subprocess.run(["ffmpeg","-v","error","-f","f32le","-ar",str(R),"-ac","1","-i","-","-c:a","libmp3lame","-ar","24000","-b:a",KBPS,"-abr","1","-map_metadata","-1","-write_xing","0","-f","mp3","-"],input=x.astype("<f4").tobytes(),capture_output=True,check=True).stdout
def dec(b): return np.frombuffer(subprocess.run(["ffmpeg","-v","error","-f","mp3","-i","-","-f","f32le","-ar","24000","-ac","1","-"],input=b,capture_output=True,check=True).stdout,np.float32)
def tail(x,s=.22):
    """the room is heard for a moment after the last word, then the clip ends"""
    h=R//100; e=np.sqrt((x[:len(x)//h*h].reshape(-1,h)**2).mean(1)); on=np.flatnonzero(e>e.max()*.06); x=x[:min(len(x),on[-1]*h+int(s*R))].copy(); n=min(len(x),R//8); x[-n:]*=np.linspace(1,0,n)**1.5; return x
DEEP=(200,206,182)          # soldier, pilot, commander: the shout stays, the voice sits low in the chest
CACHE=Path(os.environ["BUILD_CACHE"]) if "BUILD_CACHE" in os.environ else None     # both editions share most clips
def make(a):
    if not CACHE: return cut(a)
    f=CACHE/hashlib.sha256(np.asarray(a[1],np.float32).tobytes()+repr((a[2:],KBPS)).encode()).hexdigest()
    if f.exists(): return a[0],f.read_bytes()
    k,b=cut(a); f.write_bytes(b); return k,b
def cut(a):
    key,x,r,v,g,tex,new=a; x=np.asarray(x,np.float32)
    if tex=="b": x=throats.barb(x,r,(134,126,118)[v])
    elif tex=="e": x=throats.evil(x,r,(116,112,100)[v])
    elif tex=="f": x=throats.frog(x,r,(262,250,232)[v])
    elif tex=="m": x=throats.mech(x,r,(124,118,104)[v])
    elif tex=="s": x,_,_=throats.warp(x,r,(198,220,172)[v],(.97,1.02,.90)[v]); x=np.tanh(1.7*x/np.abs(x).max())     # three throats out of one Scottish shout
    elif new:
        import pyworld as pw
        f,_=pw.harvest(x.astype(np.float64),r,f0_floor=70,f0_ceil=650); m=np.median(f[f>0]) if (f>0).any() else 0
        if m>DEEP[v]*1.06: x,_,_=throats.warp(x,r,max(DEEP[v],m*.58),.94)
        x=np.tanh(1.5*x/np.abs(x).max())
    k=np.gcd(R,r); x=level(trim(resample_poly(x,R//k,r//k).astype(np.float32)))
    if new and v==1 and g in("powers","machine") and not tex: x=level(radio(x,.3))
    sec,wet={"holy":(1.8,.2),"dead":(1.6,.2)}.get(g,(.6,.1)); return key,enc(tail(room(x,sec,wet).mean(1)))
def need(l):
    """key -> source: ("old", old key, voice, group, texture) or ("new", file, voice, group, texture)"""
    N={}; old=json.loads((OLD/f"sf-{l}.json").read_text())
    def put(key,g,c,v,k,tex):
        if c=="KR" and not k.startswith(("cry-",)) and not (l=="ko" and g=="dead" and tex) and k!="f1":
            q=f"{g}-{k}" if k in("work","age","alarm","win") else f"{g}-{v}-{k}"
        elif c=="KR" and k.startswith("cry-") and not (l=="ko" and g=="dead" and tex): q=k
        else: q=None
        if q: N[key]=("old",q,v,g,tex); assert q in old,(l,q)
        else:
            f=k.replace("cry-","cry-") if k.startswith("cry-") else (f"{g}-{c}-{k}" if k in("work","age","alarm","win") else f"{g}-{c}-{v}-{k}")
            N[key]=("new",f,v,g,tex)
    for fk,x in plan.F.items():
        f=fk; g=x["group"]; a=x["accent"]
        if a=="BEAST": continue
        tex=SUF.get(x["voice"],""); c=plan.accent(l,"SCOT" if x["voice"]=="SCOT" else a); tex="s" if c=="SCOT" else tex; code="SC" if x["voice"]=="SCOT" else ("" if a=="KR" and not tex else a+tex); pre=g+("."+code if code else "")+"-"
        for k in("work","age","alarm","win"): put(pre+k,g,c,0 if k=="work" else 2,k,tex)
        for k in plan.SPOKEN:
            for v in range(3): put(f"{pre}{v}-{k}",g,c,v,k,tex)
        if f in plan.REPUBLIC:
            for v in range(3): put(f"{pre}{v}-f1",g,c,v,"f1",tex)
        put("cry-"+f,g,c,2,"cry-"+f,tex)
    for k in old:                              # the swarm's king, and the historic peoples
        if k.startswith("swarm-2-") or k in("swarm-age","swarm-win") or (k[:4]=="cry-" and plan.F.get(k[4:],{}).get("group")=="swarm") or k.startswith("crown-"): N.setdefault(k,("old",k,2,"swarm",""))
    return N,old
CRY={"beast-0-s1":("beast-small-select",),"beast-0-m1":("beast-small-move",),"beast-0-a1":("beast-small-attack",),"beast-1-s1":("beast-mid-select",),"beast-1-m1":("beast-mid-move",),"beast-1-a1":("beast-mid-attack",),"beast-2-s1":("beast-big-select",),"beast-2-m1":("beast-big-move",),"beast-2-a1":("beast-big-attack",),"beast-alarm":("beast-nest-alarm",)}
def beasts():
    for k,(f,) in CRY.items(): x=load(H/"cries"/f"{f}.wav"); yield k,enc(level(trim(x)))
if __name__=="__main__":
    OUT.mkdir(parents=True,exist_ok=True); B=list(beasts()); miss=0
    with ProcessPoolExecutor(int(os.environ.get("JOBS","4"))) as P:
        for l in (sys.argv[4].split(",") if len(sys.argv)>4 else plan.LANGS):
            N,old=need(l); d=(OLD/f"sf-{l}.pack").read_bytes(); by={}; J=[]; blob={}
            for key,s in N.items(): by.setdefault(s if s[4] or s[0]=="new" else ("old",s[1]),[]).append(key)
            for s,keys in by.items():
                if s[0]=="old":
                    at,n=old[s[1]]
                    if len(s)==2: blob[s]=d[at:at+n]
                    else: J.append((s,dec(d[at:at+n]),24000,s[2],s[3],s[4],False))
                else:
                    f=RAW/l/f"{s[1]}.wav"
                    if not f.exists(): miss+=1; print("missing",l,s[1]) if miss<6 else None; continue
                    x,r=sf.read(f,dtype="float32"); J.append((s,x,r,s[2],s[3],s[4],True))
            blob.update(P.map(make,J,chunksize=4)); idx={}; out=[]; at=0
            for s,keys in by.items():
                if s not in blob: continue
                for k in keys: idx[k]=[at,len(blob[s])]
                out.append(blob[s]); at+=len(blob[s])
            for k,b in B: idx[k]=[at,len(b)]; out.append(b); at+=len(b)
            (OUT/f"sf-{l}.pack").write_bytes(b"".join(out)); (OUT/f"sf-{l}.json").write_text(json.dumps(idx,separators=(",",":"))); print(l,"keys",len(idx),"clips",len(out),round(at/1e6,2),"MB (was",round(len(d)/1e6,2),")",flush=True)
    print("missing",miss)
