"""Quiet modern naval score: low strings, sub drones, a soft pulse and tuned sonar. Everything is synthesised here except strings, piano and horn, which come from the orchestra library."""
import sys,subprocess,tempfile
from pathlib import Path
import numpy as np
from scipy.signal import butter,sosfilt,fftconvolve
S=Path(__file__).resolve().parent.parent; sys.path[:0]=[str(S/"work")]
import band
from band import write,fluid,I
R=44100; OUT=S/"bluewater/music"; OUT.mkdir(exist_ok=True,parents=True)
def lp(x,f,o=2): return sosfilt(butter(o,f,"low",fs=R,output="sos"),x,axis=0)
def hp(x,f,o=2): return sosfilt(butter(o,f,"high",fs=R,output="sos"),x,axis=0)
def bp(x,a,b,o=2): return sosfilt(butter(o,[a,b],"band",fs=R,output="sos"),x,axis=0)
def hz(n): return 440*2**((n-69)/12)
N={"c":0,"d":2,"e":4,"f":5,"g":7,"a":9,"b":11}
def nt(s): return N[s[0]]+s.count("#")-s[1:].count("b")+12*(int(s[-1])+1)
def pan(m,p): a=(p+1)*np.pi/4; return np.stack([m*np.cos(a),m*np.sin(a)],1)*1.41
def space(x,sec,lo=120,hi=2400,seed=5):
    """a long dark tail, like sound under a hull"""
    n=int(sec*1.25*R); t=np.arange(n)/R; rng=np.random.default_rng(seed); o=np.zeros_like(x)
    for c in range(2):
        ir=bp(rng.standard_normal(n),lo,hi)*np.exp(-6.9*t/sec)*np.clip((t-.02)/.09,0,1); ir/=np.sqrt((ir**2).sum()); o[:,c]=fftconvolve(x[:,c]*.7+x[:,1-c]*.3,ir)[:len(x)]
    return o
class Piece:
    def __init__(s,name,sec,bpm,seed=1): s.name,s.n,s.bpm=name,int(sec*R),bpm; s.sec=sec; s.dry=np.zeros((s.n,2)); s.wet=np.zeros((s.n,2)); s.rng=np.random.default_rng(seed); s.b=60/bpm
    def put(s,x,t,g=1,wet=.5):
        a=max(0,int(t*R))
        if a>=s.n: return
        x=x[:s.n-a]*g; s.dry[a:a+len(x)]+=x*(1-wet*.5); s.wet[a:a+len(x)]+=x*wet
    def curve(s,pts,n=None): t=np.arange(n or s.n)/R; return np.interp(t,[p[0] for p in pts],[p[1] for p in pts])
    def drone(s,notes,pts,g=.1,bright=5,wet=.35,seed=0):
        """slow beating partials; the top ones breathe in and out"""
        t=np.arange(s.n)/R; rng=np.random.default_rng(seed+9); o=np.zeros((s.n,2))
        for q in notes:
            for h in range(1,bright+1):
                f=hz(nt(q))*h
                if f>1100: break
                for c in (0,1):
                    a=.55+.45*np.sin(2*np.pi*t/rng.uniform(9,23)+rng.uniform(0,6.3)); o[:,c]+=np.sin(2*np.pi*f*(1+rng.normal(0,.0009))*t+rng.uniform(0,6.3))*a/h**1.25
        s.put(o*s.curve(pts)[:,None],0,g/len(notes),wet)
    def sea(s,pts,g=.05):
        """water moving along the hull"""
        x=np.stack([s.rng.standard_normal(s.n) for _ in (0,1)],1); t=np.arange(s.n)/R; low=lp(x,150,2)*3.2; mid=bp(x,260,700,1)*.35; sw=.6+.4*np.sin(2*np.pi*t/11.7)*np.sin(2*np.pi*t/7.3+1)
        s.put((low+mid*sw[:,None])*s.curve(pts)[:,None],0,g,.1)
    def ping(s,t,note="a5",g=.1,p=0,echo=((1.9,.32,-.5),(3.3,.14,.55)),decay=.55):
        """active sonar: a pure tone, then its answers from farther and farther away"""
        n=int(2.2*R); k=np.arange(n)/R; f=hz(nt(note)); x=np.sin(2*np.pi*f*k+.12*np.sin(2*np.pi*6*k))+.18*np.sin(2*np.pi*2.003*f*k)*np.exp(-k*9); x*=np.clip(k/.006,0,1)*np.exp(-k/decay*1.6)
        s.put(pan(x,p),t,g,1.1)
        for d,a,q in echo: s.put(pan(lp(x,f*1.05,2),q),t+d,g*a,1.6)
    def pulse(s,t0,t1,steps,roots,pts,g=.12,step=.5,cut=420,ln=.34,wet=.18):
        """a soft muted synth bass: steps are semitones over the root, '-' rests; roots is [(beats, note)]"""
        st=steps.split(); at=[]; b=0
        while True:
            for d,r in roots:
                at.append((b,b+d,nt(r))); b+=d
            if b*s.b>=t1-t0: break
        n=int(ln*2.2*R); k=np.arange(n)/R; i=0; t=t0
        while t<t1-1e-6:
            q=st[i%len(st)]; beat=(t-t0)/s.b; r=next(x[2] for x in at if x[0]<=beat+1e-6<x[1])
            if q!="-":
                f=hz(r+int(q)); v=float(np.interp(t,[p[0] for p in pts],[p[1] for p in pts])); x=sum(np.sin(2*np.pi*f*h*k+h)*np.exp(-k*(3.2+1.7*h)/ln*.5)*np.exp(-(f*h/cut)**2*.35)/h for h in range(1,9))
                x*=np.clip(k/.008,0,1)*np.clip((n/R-k)/.05,0,1); s.put(pan(x,.16*(-1)**i),t+s.rng.normal(0,.003),g*v*(1 if i%len(st)%4==0 else .72),wet)
            i+=1; t+=step*s.b
    def heart(s,t0,t1,beats,pts,g=.2,every=4,f=47):
        n=int(.5*R); k=np.arange(n)/R; x=np.sin(2*np.pi*(f*k+5*(1-np.exp(-k*28))/28*9))*np.exp(-k*9)*np.clip(k/.004,0,1); x=lp(x,190); t=t0
        while t<t1-1e-6:
            v=float(np.interp(t,[p[0] for p in pts],[p[1] for p in pts]))
            for b,a in beats:
                if t+b*s.b<t1: s.put(pan(x,0),t+b*s.b,g*v*a,.22)
            t+=every*s.b
    def tick(s,t0,t1,pat,pts,g=.02,step=.25):
        """the small dry clicks of a plotting table"""
        n=int(.05*R); k=np.arange(n)/R; i=0; t=t0
        while t<t1-1e-6:
            c=pat[i%len(pat)]
            if c!=".": x=bp(s.rng.standard_normal(n),1500,3600)*np.exp(-k*120); s.put(pan(x,.5*np.sin(i*.7)),t,g*int(c)/9*float(np.interp(t,[p[0] for p in pts],[p[1] for p in pts])),.3)
            i+=1; t+=step*s.b
    def groan(s,t,d=5,f=70,g=.08,p=0):
        """steel under pressure"""
        n=int(d*R); k=np.arange(n)/R; bend=f*(1+.16*np.sin(np.pi*k/d)+.03*np.sin(2*np.pi*.9*k)); ph=2*np.pi*np.cumsum(bend)/R; x=np.sin(ph+1.6*np.sin(ph*1.51))+.5*np.sin(ph*2.76+.8*np.sin(ph*.5)); x*=np.sin(np.pi*k/d)**2*(1+.5*np.sin(2*np.pi*13*k)*np.sin(np.pi*k/d)); s.put(pan(lp(x,520),p),t,g,1)
    def inst(s,i,notes,g=.1,cut=1500,wet=.55,sh=None):
        """library instrument: notes [(beat, beats, name, velocity)], darkened; sh = swell list in beats"""
        with tempfile.TemporaryDirectory() as tmp:
            write(tmp+"/a.mid",s.bpm,i,[(a,d,nt(q),v) for a,d,q,v in notes],sh or []); x=fluid(tmp+"/a.mid",tmp+"/a.raw").astype(float)
        cal=.05/max(1e-4,np.sqrt(np.mean(np.sort((x.mean(1)[::50])**2)[-len(x)//150:]))); _,_,p,*_=I[i]; m=lp(x,cut,2); mid=m.mean(1); s.put(pan(mid,p*.7)+(m-m.mean(1,keepdims=True))*.4,0,g*cal*10,wet)
    def chords(s,who,seq,vel,g,cut=1100,wet=.7,over=1.06):
        """long quiet chords: seq [(beats, 'd3 a3 f4')], one voice per name, swelling to the middle"""
        for k,i in enumerate(who):
            at=0; ns=[]; sw=[]
            for d,c in seq:
                c=c.split()
                if k<len(c) and c[k]!="-": ns.append((at,d*over,c[k],vel)); sw+=[(at,at+d*.5,58,104),(at+d*.5,at+d,104,58)]
                at+=d
            s.inst(i,ns,g,cut,wet,sw)
    def save(s,lufs=-18.5,tail=6.5,head=2.5):
        x=s.dry+space(s.wet,tail)*.85; x=hp(x,30); m=lp(x,140); x=x-m+m.mean(1,keepdims=True); x=lp(x,7500,1)
        a=int(head*R); x[:a]*=(np.linspace(0,1,a)**1.5)[:,None]; e=int(6*R); x[-e:]*=(np.linspace(1,0,e)**1.6)[:,None]
        def run(y,*o): return subprocess.run(["ffmpeg","-hide_banner","-nostats","-y","-f","f32le","-ar",str(R),"-ac","2","-i","-",*o],input=y.astype("<f4").tobytes(),capture_output=True)
        import re; L=float(re.findall(r"I:\s+(-?[\d.]+) LUFS",run(x,"-af","ebur128=framelog=quiet","-f","null","-").stderr.decode())[-1]); x*=10**((lufs-L)/20); pk=np.abs(x).max()
        if pk>.8: x=np.where(np.abs(x)>.55,np.sign(x)*(.55+.33*np.tanh((np.abs(x)-.55)/.33)),x)
        f=OUT/f"{s.name}.mp3"; r=run(x,"-c:a","libmp3lame","-b:a","128k","-map_metadata","-1",str(f)); assert r.returncode==0,r.stderr[-300:]
        y=x.mean(1); X=np.abs(np.fft.rfft(y))**2; q=np.fft.rfftfreq(len(y),1/R); c=np.cumsum(X)/X.sum(); print(s.name,f"{s.sec}s peak {pk:.2f}->{np.abs(x).max():.2f} half of the energy under {q[np.searchsorted(c,.5)]:.0f} Hz, 95% under {q[np.searchsorted(c,.95)]:.0f} Hz",f.stat().st_size,flush=True)
