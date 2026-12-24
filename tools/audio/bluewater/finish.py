"""finish.py pack: every line into the packs the game reads. finish.py <lang>: drafts. tightens the pauses, levels and places every chosen take -> bluewater/pack ; demo: a battle scene at the game's own balance."""
import sys,json,re,subprocess
from pathlib import Path
import numpy as np, soundfile as sf
S=Path(__file__).resolve().parent.parent; B=S/"bluewater"; sys.path[:0]=[str(B)]; A=sys.argv[:]; sys.argv=["x",str(S)]
src=(S/"work/finish.py").read_text(); exec(src[:src.index("rep={}")]); sys.argv=A
from cast import lines
VOICE=-17.6  # LUFS of every line
def lufs(x):
    if x.ndim==1: x=np.stack([x,x],1)
    x=np.concatenate([x,np.zeros((R//2,2))]); e=subprocess.run(["ffmpeg","-hide_banner","-nostats","-f","f32le","-ar",str(R),"-ac","2","-i","-","-af","ebur128=framelog=quiet","-f","null","-"],input=x.astype("<f4").tobytes(),capture_output=True).stderr.decode(); return float(re.findall(r"I:\s+(-?[\d.]+) LUFS",e)[-1])
def tight(x,keep=.13):
    """no breath between two shouts lasts longer than `keep` seconds"""
    h=R//100; n=len(x)//h; e=np.sqrt((x[:n*h].reshape(-1,h)**2).mean(1)); q=e<e.max()*.035; out=[]; i=0; k=int(keep*100)
    while i<n:
        j=i
        while j<n and q[j]==q[i]: j+=1
        seg=x[i*h:j*h]
        if q[i] and j-i>k and i>0 and j<n: a=seg[:k*h//2].copy(); b=seg[-k*h//2:].copy(); m=h; a[-m:]*=np.linspace(1,0,m); b[:m]*=np.linspace(0,1,m); seg=np.concatenate([a,b])
        out.append(seg); i=j
    return np.concatenate(out)
def lower(x,k):
    """same length, lower pitch: a tenth comes from a larger throat, the rest from the pitch alone"""
    a=max(.9,k); y=tempo(shift(x,a),1/a); b=k/a
    if b<.98: y=np.frombuffer(subprocess.run(["ffmpeg","-v","error","-f","f32le","-ar",str(R),"-ac","1","-i","-","-af",f"rubberband=pitch={b:.4f}:formant=preserved:transients=smooth","-f","f32le","-"],input=y.astype("<f4").tobytes(),capture_output=True,check=True).stdout,"<f4").astype(float)
    return y
def clip(key,l,rate=None,f0=0):
    f=B/f"raw/{key}.{l}.wav"; x=tight(trim(load(f)),.07 if key.split("-")[0] in("radar","weapons","staff") else .13)
    top=295 if key.split("-")[0] in("radar","weapons","staff") else 260
    if f0>top: x=lower(x,top/f0)  # the few lines that stayed too high are brought down to a grown voice
    if rate:
        goal=8.2 if l in("ko","ja","zh") else 17; W=key.split("-")[0] in("radar","weapons","staff"); k=min(1.2 if W else 1.14,max(1.06 if W else 1,goal*(1.08 if W else 1)/rate)); x=tempo(x,k) if k>1.02 else x
    x=level(x); who=key.split("-")[0]
    if who in("radar","damage","lookout","air"): x=level(radio(x,.5))
    y=room(x,.32,.1); y*=10**((VOICE-lufs(y))/20); p=np.abs(y).max(); return np.where(np.abs(y)>.6,np.sign(y)*(.6+.32*np.tanh((np.abs(y)-.6)/.32)),y) if p>.6 else y
def rates():
    b={}
    for e in map(json.loads,(B/"log.jsonl").read_text().splitlines()):
        k=(e["id"],e["l"]); 
        if e["v"]>b.get(k,(-9,))[0]: b[k]=(e["v"],e["rate"],e["ok"],e["h"],e["f0"])
    return b
def save(f,x,k="160k"): subprocess.run(["ffmpeg","-y","-v","error","-f","f32le","-ar",str(R),"-ac","2","-i","-","-c:a","libmp3lame","-b:a",k,"-map_metadata","-1",str(f)],input=x.astype("<f4").tobytes(),check=True)
def gun(big):
    n=int(.6*R); t=np.arange(n)/R; z=np.random.default_rng(int(big*9)).uniform(-1,1,n)*(1-t/.6)**3; f=np.maximum(110,(900*big+250)*(110/(900*big+250))**(t/.45)); y=np.zeros(n); s=0; a=1-np.exp(-2*np.pi*f/R)
    for i in range(n): s+=a[i]*(z[i]-s); y[i]=s
    y*=.34*big*(.003**(t/.55)); fr=96*(30/96)**np.minimum(1,t/.2); y+=np.sin(2*np.pi*np.cumsum(fr)/R)*.3*big*(.003**(t/.26))*(t<.28); return np.stack([y,y],1)
def demo(l,keys,song="blue-contact",start=58,name="demo",gap=2.4):
    b=rates(); m=subprocess.run(["ffmpeg","-v","error","-ss",str(start),"-i",str(B/f"music/{song}.mp3"),"-f","f32le","-ar",str(R),"-ac","2","-"],capture_output=True,check=True).stdout; m=np.frombuffer(m,"<f4").reshape(-1,2).astype(float)
    # in the game: music file x .27, ducked x .8 under a line; a line x .194; guns x .49 x .7
    MG,VG,GG=.27,.194,.343; t=3.; V=np.zeros((R*150,2)); D=np.ones(R*150)
    for k in keys:
        c=clip(k,l,b[k,l][1],b[k,l][4]); a=int(t*R)
        if k.startswith("gunner-guns"):
            for j,(o,g) in enumerate(((.1,1),(.32,1),(.55,1))): q=gun(g); s=a+len(c)+int(o*R); V[s:s+len(q)]+=q*GG/MG
        V[a:a+len(c)]+=c*VG/MG; D[a:a+len(c)]=.8; t+=len(c)/R+gap*(.75 if k.startswith("damage") else 1)
    n=min(int((t+3)*R),len(m)); k=int(.08*R); D=np.convolve(D[:n],np.ones(k)/k,"same"); x=m[:n]*D[:,None]+V[:n]; e=2*R; x[:e]*=np.linspace(0,1,e)[:,None]; x[-e:]*=np.linspace(1,0,e)[:,None]
    save(B/f"draft/{name}.mp3",np.clip(x,-.98,.98)); print(name,round(n/R,1),"s peak",round(np.abs(x).max(),2),"music",lufs(m[:n]*.8),"voice",lufs(clip(keys[0],l,b[keys[0],l][1],b[keys[0],l][4])*VG/MG))
def reel(l,keys,name):
    b=rates(); out=[]
    for k in keys: out+=[clip(k,l,b[k,l][1],b[k,l][4]),np.zeros((int(.7*R),2))]
    save(B/f"draft/{name}.mp3",np.concatenate(out)); print(name,len(keys))
def one(a):
    k,l,text,rate,f0=a; x=clip(k,l,rate,f0); p=subprocess.run(["ffmpeg","-v","error","-f","f32le","-ar",str(R),"-ac","2","-i","-","-c:a","libmp3lame","-b:a","80k","-map_metadata","-1","-write_xing","0","-f","mp3","-"],input=x.astype("<f4").tobytes(),capture_output=True,check=True).stdout
    return k,l,text,p,lufs(x),len(x)/R
def packs():
    from concurrent.futures import ProcessPoolExecutor
    b=rates(); J=[(k,l,t,b[k,l][1],b[k,l][4]) for k,_,l,t in lines()]
    with ProcessPoolExecutor(4) as p: got=list(p.map(one,J,chunksize=8))
    (B/"pack").mkdir(exist_ok=True); L=sorted(g[4] for g in got); print("clips",len(got),"LUFS",round(L[0],1),round(L[len(L)//2],1),round(L[-1],1),"seconds",round(min(g[5] for g in got),2),round(max(g[5] for g in got),2))
    for l in sorted({g[1] for g in got}):
        at=0; idx={}; out=[]
        for k,x,t,m,*_ in got:
            if x==l: idx["bw-"+k]=[at,len(m),t]; at+=len(m); out.append(m)
        (B/f"pack/{l}.pack").write_bytes(b"".join(out)); (B/f"pack/{l}.json").write_text(json.dumps(idx,ensure_ascii=False,separators=(",",":"))); print(l,len(idx),round(at/1e6,2),"MB")
if __name__=="__main__" and A[1]=="pack": packs()
elif __name__=="__main__":
    K="staff-boss captain-stations1 radar-contact1 gunner-target1 gunner-guns1 weapons-torpedo2 lookout-sunk1 damage-hit damage-fire1 damage-flood officer-critical1 officer-smoke air-launch1 captain-win1".split(); l=A[1]
    reel(l,K,f"대양함대-대사시안-{l}"); demo(l,"radar-contact1 captain-stations1 gunner-target1 gunner-guns1 damage-hit damage-fire1 weapons-torpedo2 lookout-sunk1 captain-win1".split(),name=f"대양함대-전투장면시안-{l}")
    reel(l,"radar-contact1 radar-contact2 radar-reinforce weapons-torpedo1 weapons-torpedo2 weapons-missile1 staff-boss staff-landed staff-turn1".split(),f"여성대사-{l}")
    for k in K: print(k,rates()[k,l])
