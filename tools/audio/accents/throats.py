"""Turns a shouted clip into a barbarian (huge, husky) or a frog (thin, throat-scraping) voice. Works on any language."""
import numpy as np,soundfile as sf,pyworld as pw
from scipy.signal import butter,sosfilt,sosfiltfilt,fftconvolve
def bp(x,lo,hi,r,o=2): return sosfiltfilt(butter(o,[lo,min(hi,r*.49)],"band",fs=r,output="sos"),x)
def slow(g,n,hz,r):
    k=max(2,int(n*hz/r)+2); return np.interp(np.linspace(0,k-1,n),np.arange(k),g.normal(size=k))
def warp(x,r,f0,form,wide=1.,air=0.,jit=0.,seed=1):
    x=x.astype(np.float64); a,t=pw.harvest(x,r,f0_floor=60,f0_ceil=700); sp=pw.cheaptrick(x,a,t,r); ap=pw.d4c(x,a,t,r); v=a>0; g=a.copy(); md=np.median(a[v]); rg=np.random.default_rng(seed)
    g[v]=f0*(a[v]/md)**wide*(1+jit*rg.normal(size=v.sum())); n=sp.shape[1]; k=np.minimum(np.arange(n)/form,n-1); fr=np.arange(n)*r/2/(n-1)
    q=np.exp(np.stack([np.interp(k,np.arange(n),np.log(z+1e-16)) for z in sp])); ap=np.stack([np.interp(k,np.arange(n),z) for z in ap]); ap=np.clip(ap+air*np.clip(fr/2500,.15,1),0,1)
    y=pw.synthesize(np.ascontiguousarray(g),np.ascontiguousarray(q),np.ascontiguousarray(ap),r); c=np.interp(np.arange(len(y))/r,t,np.where(v,g,f0)); m=np.interp(np.arange(len(y))/r,t,v.astype(float)); return y,c,m
def fin(y,r,hp):
    y=sosfilt(butter(2,hp,"high",fs=r,output="sos"),y); return (.9*y/np.abs(y).max()).astype(np.float32)
def barb(x,r,f0=128,form=.80,rasp=.62,seed=1):
    y,c,m=warp(x,r,f0,form,.75,.30,.018,seed); g=np.random.default_rng(seed); n=len(y); ph=np.cumsum(c)/r+.05*np.cumsum(slow(g,n,60,r))/r*30
    grit=1-rasp*m*(.5-.5*np.cos(np.pi*ph))**1.5*(.75+.25*np.tanh(slow(g,n,14,r)))      # false folds close on every other pulse: growl one octave down
    e=np.sqrt(np.clip(sosfiltfilt(butter(2,30,fs=r,output="sos"),y*y),0,None)); h=bp(g.normal(size=n),700,5200,r)*e*.30*grit                                     # husk
    z=y*grit+h; z=z+.35*bp(z,90,320,r); z/=np.abs(z).max(); z=np.tanh(2.6*z); return fin(z,r,60)
def frog(x,r,f0=250,form=1.20,seed=1):
    y,c,m=warp(x,r,f0,form,1.15,.22,.02,seed); g=np.random.default_rng(seed); n=len(y); ph=np.cumsum(62*(1+.28*slow(g,n,20,r)))/r
    fry=np.clip(np.exp(-3.2*(ph%1)),.12,1)*1.35; d=.62*(.7+.3*np.tanh(1.5*slow(g,n,5,r))); z=y*(1-d*m+d*m*fry); e=np.sqrt(np.clip(sosfiltfilt(butter(2,30,fs=r,output="sos"),y*y),0,None))
    z=z+bp(g.normal(size=n),1800,6500,r)*e*.30*fry; z=z+.6*bp(z,1100,2600,r); z/=np.abs(z).max(); z=np.tanh(1.9*z); return fin(z,r,230)
def mech(x,r,f0=118,form=.94,mix=.6,ring=.5,seed=1):
    """a man inside a machine: his shout, a flat-pitched copy, ring modulation, a metal pipe and coarse steps"""
    x=x.astype(np.float64); a,t=pw.harvest(x,r,f0_floor=60,f0_ceil=700); sp=pw.cheaptrick(x,a,t,r); ap=pw.d4c(x,a,t,r); v=a>0; md=np.median(a[v]); n=sp.shape[1]; k=np.minimum(np.arange(n)/form,n-1); q=np.exp(np.stack([np.interp(k,np.arange(n),np.log(z+1e-16)) for z in sp])); q=np.ascontiguousarray(q)
    st=np.where(v,f0*2**(np.round(12*np.log2(np.maximum(a,1)/md)/4)*4/12*.5),0.); flat=pw.synthesize(np.ascontiguousarray(st),q,np.ascontiguousarray(ap*.35),r); g=np.where(v,190*(a/md)**.6,0.); man=pw.synthesize(np.ascontiguousarray(g),q,np.ascontiguousarray(ap),r); m=min(len(flat),len(man)); flat,man=flat[:m],man[:m]
    N=lambda z:z/(np.sqrt((z*z).mean())+1e-9); u=np.arange(m)/r; y=(1-mix)*N(man)+mix*N(flat); y=(1-ring)*y+ring*N(y*np.sin(2*np.pi*70*u))
    for d,c in((.0031,.55),(.0047,-.4)): D=int(d*r); z=np.concatenate([np.zeros(D),y[:-D]]); y=y+c*z
    y=y/np.abs(y).max(); h=np.repeat(y[::2],2)[:m]; y=.72*y+.28*np.round(h*24)/24; y=np.tanh(2.2*y); z=y+.35*bp(y,1500,3800,r); return fin(z,r,90)
def lay(x,r,f0,form,wide=1.,air=0.,whisper=False,slow_=1.):
    x=x.astype(np.float64); a,t=pw.harvest(x,r,f0_floor=60,f0_ceil=700); sp=pw.cheaptrick(x,a,t,r); ap=pw.d4c(x,a,t,r); v=a>0; g=a.copy(); g[v]=f0*(a[v]/np.median(a[v]))**wide
    n=sp.shape[1]; k=np.minimum(np.arange(n)/form,n-1); fr=np.arange(n)*r/2/(n-1); q=np.exp(np.stack([np.interp(k,np.arange(n),np.log(z+1e-16)) for z in sp])); ap=np.clip(ap+air*np.clip(fr/2500,.15,1),0,1)
    if whisper: g[:]=0; q*=np.clip(fr/900,.12,1)**2; ap[:]=1
    return pw.synthesize(np.ascontiguousarray(g),np.ascontiguousarray(q),np.ascontiguousarray(ap),r,5.*slow_)
def evil(x,r,f0=108,form=.90,seed=1,slow_=1.07,hiss=.55,twin=.55,room=.16):
    """cold and cruel: a low voice, its whisper right at the ear, a sour second voice just behind, and a dark hall"""
    A=lay(x,r,f0,form,.7,.10,slow_=slow_); H=lay(x,r,f0,form*1.06,1.,whisper=True,slow_=slow_); B=lay(x,r,f0*.944,form*.86,.6,.2,slow_=slow_); L=lay(x,r,f0*.5,form*.78,.4,.0,slow_=slow_)
    n=min(map(len,(A,H,B,L))); rms=lambda z:np.sqrt((z*z).mean())+1e-9; A,H,B,L=[z[:n]/rms(z[:n]) for z in(A,H,B,L)]; d=int(.021*r); B=np.concatenate([np.zeros(d),B[:-d]])
    y=A+hiss*bp(H,900,8000,r)*1.3+twin*B+.42*sosfilt(butter(2,260,fs=r,output="sos"),L); y/=np.abs(y).max(); y=np.tanh(2.0*y)
    g=np.random.default_rng(9); m=int(.7*r); ir=g.normal(size=m)*np.exp(-np.arange(m)/(.17*r)); ir[:int(.012*r)]=0; ir=bp(ir,110,2400,r); ir/=np.sqrt((ir**2).sum()); z=np.concatenate([y,np.zeros(int(.45*r))]); w=fftconvolve(z,ir)[:len(z)]
    return fin(z+room*w*rms(z)/rms(w)*1.6,r,55)
if __name__=="__main__":
    import sys
    k,a,b=sys.argv[1:4]; x,r=sf.read(a); x=x.mean(1) if x.ndim>1 else x; sf.write(b,{"barb":barb,"frog":frog,"evil":evil,"mech":mech}[k](x,r),r)
