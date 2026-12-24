"""Orchestra engine: Emberwardens' instrument library and hall, one instrument at a time so each can be balanced and placed."""
import json,random,re,subprocess,sys,tempfile
from pathlib import Path
import numpy as np, mido
from scipy.signal import butter,sosfilt
# hall() comes from the Emberwardens repository: set EMBERWARDENS to its checkout
import os; sys.path.insert(0,os.environ.get("EMBERWARDENS","../emberwardens")+"/tools")
from make_music import hall
RATE=44100; TPQ=480
S=Path(__file__).resolve().parent.parent; FONT=str(S/"sf2/MuseScore_General.sf2")
# name: bank, program, pan -1..1, level dB, hall send, (low cut, high cut)
I={
 "vn1":(20,49,-.5,-1,.5),"vn2":(25,49,-.28,-3,.5),"va":(30,49,.22,1,.5),"vc":(40,49,.42,-1,.45),"cb":(50,49,.55,-1,.35),
 "vn1f":(20,48,-.5,0,.4),"vn2f":(25,48,-.28,0,.4),"vaf":(30,48,.22,1,.4),"vcf":(40,48,.42,0,.35),"cbf":(50,48,.55,0,.3),
 "vntr":(20,44,-.45,-3,.6),"vatr":(30,44,.25,-2,.6),"pizz":(0,45,-.1,0,.45),"pizzb":(50,45,.5,-3,.35),
 "violin":(0,40,-.25,-2,.55),"cello":(0,42,.3,-1,.5),
 "flute":(0,73,-.12,-2,.6),"picc":(0,72,-.15,-9,.6),"oboe":(0,68,.12,-2,.6),"clar":(0,71,-.05,-3,.6),"bsn":(0,70,.15,-5,.55),"cor":(0,69,.15,-3,.6),
 "rec":(0,74,-.22,-1,.55),"shawm":(0,111,.2,-5,.55),
 "horn":(0,60,-.35,0,.75),"tpt":(0,56,.3,-2,.6),"tbn":(0,57,.42,-2,.6),"tuba":(0,58,.5,-3,.55),"brass":(0,61,.1,-5,.6),
 "aah":(0,52,0,-2,.9),"ooh":(0,53,0,-3,.95),"vox":(0,85,.05,-9,.95),
 "harp":(0,46,-.55,3,.55),"guitar":(0,24,-.35,-1,.4),"lute":(0,24,.35,2,.4),"mand":(16,25,.3,-4,.4),"dulc":(0,15,.4,-4,.5),
 "cel":(0,8,-.35,2,.7),"glock":(0,9,-.3,2,.7),"vibe":(0,11,.25,7,.7),"tub":(0,14,.45,2,.7),
 "cemb":(0,6,-.08,5,.35),"cembd":(8,6,-.08,6,.4),"organ":(0,19,0,-4,.7),"piano":(0,0,.1,-5,.4),
 "timp":(0,47,.3,-2,.55),"taiko":(0,116,.1,-6,.5),"gran":(8,116,.1,-1,.5),"kit":(128,48,.15,3,.45),"agogo":(0,113,.4,1,.6),
}
NOTE={"c":0,"d":2,"e":4,"f":5,"g":7,"a":9,"b":11}
QUAL={"":(0,4,7),"m":(0,3,7),"7":(0,4,7,10),"m7":(0,3,7,10),"M7":(0,4,7,11),"9":(0,4,7,14),"m9":(0,3,7,10,14),"M9":(0,4,7,11,14),"s4":(0,5,7),"s2":(0,2,7),"5":(0,7),"dim":(0,3,6),"M7#11":(0,4,7,11,18)}
def pc(s):
    v=NOTE[s[0].lower()]
    for c in s[1:]: v+={"#":1,"b":-1}[c]
    return v%12
def note(s):
    m=re.match(r"([a-g])([#b]*)(-?\d)$",s); return NOTE[m[1]]+m[2].count("#")-m[2].count("b")+12*(int(m[3])+1)
def chord(s):
    top,_,bass=s.partition("/"); m=re.match(r"([A-G][#b]*)(.*)$",top); r=pc(m[1]); q=QUAL[m[2]]
    drop={"M7":(0,),"M9":(0,),"m9":(14,),"M7#11":(0,7)}.get(m[2],())  # no semitones inside a held chord
    return dict(root=r,q=q,pad=[(r+x)%12 for x in q if x not in drop],pcs=[(r+x)%12 for x in q],bass=pc(bass) if bass else r)
def low(p,floor):
    return floor+(p-floor)%12
class Score:
    def __init__(s,bpm,seed=1): s.bpm,s.rng,s.n,s.c,s.v,s.tune=bpm,random.Random(seed),[],[],{},{}
    def add(s,i,t,d,p,v):
        if s.tune and int(p)%12 in s.tune and I[i][0]!=128 and i not in('timp','taiko','gran','tabla','agogo','wood'): i=f'{i}~{s.tune[int(p)%12]}' # off the piano's keys, in cents
        s.n.append((i,max(0,t+s.rng.gauss(0,.012*s.bpm/60)),max(.05,d),int(p),int(max(6,min(126,v+s.rng.gauss(0,2.5))))))
    def swell(s,i,a,b,lo,hi):
        for k in ([i] if isinstance(i,str) else i): s.c.append((k,a,b,lo,hi))
    def mel(s,who,t,text,vel,tr=0,leg=1.03,shape=True):
        """who may be several (name or (name, transpose, velocity change))."""
        seq=[]; at=0
        for w in text.replace("|"," ").split():
            n,d=w.split("/"); d=float(d)
            if n!="r": seq.append((at,d,note(n)))
            at+=d
        mid=sum(x[2] for x in seq)/len(seq); top=max(x[2] for x in seq)
        for k in ([who] if isinstance(who,str) else who):
            i,o,dv=(k,0,0) if isinstance(k,str) else k
            for a,d,p in seq:
                sh=(5*np.sin(np.pi*a/at)+5*(p-mid)/max(1,top-mid)+(3 if a%s.bar==0 else 0)) if shape else 0
                s.add(i,t+a,d*leg if d<4 else d*.97,p+tr+o,vel+dv+sh)
        return t+at
    def chords(s,text):
        out=[]; at=0
        for w in text.replace("|"," ").split():
            c,d=w.split(":") if ":" in w else (w,s.bar); d=float(d); out.append((at,d,chord(c))); at+=d
        return out
    def pads(s,who,t,ch,vel,tr=0,floor=52,breathe=True):
        """close harmony, each voice moving as little as it can"""
        k=len(who); v=s.v.get(k) or [floor+3+int(i*20/k)+4 for i in range(k)]
        for a,d,c in s.chords(ch):
            tones=[(x+tr)%12 for x in c["pad"]]; best=None
            for sh in range(-4,5):
                pick=[]
                for x in v:
                    o=[p for p in range(floor,floor+42) if p%12 in tones and p not in pick]; pick.append(min(o,key=lambda p:abs(p-x-sh)))
                pick.sort(); cost=sum(abs(p-q) for p,q in zip(pick,v))+4*(min(3,len(tones))-min(3,len({p%12 for p in pick})))+.4*abs(sum(pick)/k-(floor+13))
                if best is None or cost<best[0]: best=(cost,pick)
            v=best[1]
            for i,p in zip(who,v):
                s.add(i,t+a,d*1.02,p,vel)
                if breathe: s.swell(i,t+a,t+a+d,92,112) if int(a/s.bar)%2==0 else s.swell(i,t+a,t+a+d,112,92)
        s.v[k]=v
    def bass(s,who,t,ch,vel,tr=0,floor=28,pat=None):
        for a,d,c in s.chords(ch):
            p=low(c["bass"]+tr,floor)
            if pat is None: s.add(who,t+a,d*1.0,p,vel)
            else:
                x=0
                while x<d-1e-6:
                    for off,ln,iv in pat:
                        if x+off<d-1e-6: s.add(who,t+a+x+off,ln,p+iv,vel+(6 if off==0 else 0))
                    x+=s.bar if d>=s.bar else d
    def arp(s,who,t,ch,vel,pat,step,tr=0,floor=48,hold=None):
        """pat: chord-tone numbers climbing from floor, '-' is a rest"""
        pat=pat.split()
        for a,d,c in s.chords(ch):
            r=low(c["root"]+tr,floor); q=[x%12 if x<12 else x-12 for x in c["q"]]; q=sorted(set(q)); 
            for i in range(int(round(d/step))):
                g=pat[i%len(pat)]
                if g=="-": continue
                g=int(g); p=r+q[g%len(q)]+12*(g//len(q)); s.add(who,t+a+i*step,hold or step*1.6,p,vel+(7 if i==0 else 0)-(i%2)*4)
    def ost(s,who,t,ch,vel,pat,step,tr=0,floor=36,acc=(),ln=.55):
        """pat: semitones above the root; 'T' the chord's own third"""
        pat=pat.split()
        for a,d,c in s.chords(ch):
            r=low(c["root"]+tr,floor); third=c["q"][1] if len(c["q"])>2 else 7
            for i in range(int(round(d/step))):
                g=pat[i%len(pat)]
                if g=="-": continue
                s.add(who,t+a+i*step,step*ln,r+(third if g=="T" else int(g)),vel+(14 if (i%len(pat)) in acc else -4))
    def hit(s,who,t,bars,text,step,p,vel,every=1):
        """9 loudest ... 1 softest, . rest"""
        text=text.replace(" ","")
        for b in range(0,bars,every):
            for i,c in enumerate(text):
                if c!=".": s.add(who,t+b*s.bar+i*step,step*.9,p,vel*(.35+.65*int(c)/9))
    def timp(s,t,ch,vel,text,step,tr=0):
        for a,d,c in s.chords(ch):
            for i in range(int(round(d/step))):
                g=text.replace(" ","")[i%len(text.replace(" ",""))]
                if g!=".": s.add("timp",t+a+i*step,step*1.5,low(c["bass"]+tr,38),vel*(.35+.65*int(g)/9))
    def roll(s,who,t,d,p,a,b,rate=None):
        n=int(d*60/s.bpm*(rate or 13))
        for i in range(n): s.add(who,t+i*d/n,d/n,p,a+(b-a)*i/n)
    def crash(s,t,v=96): s.add("kit",t,s.bar,57,v); s.add("gran",t,s.bar,40,v)
def fluid(mid,raw):
    subprocess.run(["fluidsynth","-ni","-q","-g","1","-R","0","-C","0","-r",str(RATE),"-o","synth.polyphony=512","-T","raw","-O","float","-F",raw,FONT,mid],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
    return np.fromfile(raw,np.float32).reshape(-1,2)
def write(path,bpm,i,notes,curves):
    i,_,cents=i.partition('~'); b,p,*_=I[i]; c=9 if b==128 else 0; tick=lambda x:int(round(x*TPQ)); ev=[(0,0,mido.MetaMessage("set_tempo",tempo=int(60e6/bpm)))]
    for n,v in ((0,0 if b==128 else b),(7,100),(10,64),(91,0),(93,0),(11,108)): ev.append((0,1,mido.Message("control_change",channel=c,control=n,value=v)))
    ev.insert(2,(0,1,mido.Message("program_change",channel=c,program=p)))
    if cents: ev.append((0,1,mido.Message('pitchwheel',channel=c,pitch=int(float(cents)/200*8192))))
    for a,e,lo,hi in curves:
        for k in range(17): ev.append((tick(a+(e-a)*k/16),1,mido.Message("control_change",channel=c,control=11,value=int(min(127,lo+(hi-lo)*k/16)))))
    for t,d,q,v in notes:
        ev.append((tick(t),3,mido.Message("note_on",channel=c,note=q,velocity=v))); ev.append((max(tick(t)+1,tick(t+d)),2,mido.Message("note_off",channel=c,note=q,velocity=40)))
    tr,now=mido.MidiTrack(),0
    for t,_,m in sorted(ev,key=lambda e:e[:2]): tr.append(m.copy(time=t-now)); now=t
    f=mido.MidiFile(ticks_per_beat=TPQ); f.tracks.append(tr); f.save(path)
CAL=S/"work/cal.json"
def loud(x):
    y=sosfilt(butter(1,120,"high",fs=RATE,output="sos"),x.mean(1)); h=RATE//20; e=np.sqrt((y[:len(y)//h*h].reshape(-1,h)**2).mean(1)); return float(np.sqrt((e[e>e.max()*.3]**2).mean())) if len(e) and e.max()>0 else 0.
def calibrate():
    """How loud each instrument is by itself at one velocity in its own register."""
    R={"vn1":76,"vn2":70,"va":60,"vc":48,"cb":36,"vn1f":76,"vn2f":70,"vaf":60,"vcf":48,"cbf":36,"vntr":74,"vatr":60,"pizz":62,"pizzb":40,"violin":76,"cello":57,"flute":79,"picc":88,"oboe":74,"clar":69,"bsn":52,"cor":64,"rec":79,"shawm":72,"horn":60,"tpt":69,"tbn":52,"tuba":38,"brass":62,"aah":67,"ooh":69,"vox":72,"organ":55,"timp":43,"taiko":48,"gran":40,"kit":38,"agogo":45,"cel":79,"glock":84,"vibe":69,"tub":62}
    out={}
    with tempfile.TemporaryDirectory() as t:
        for i in I:
            p=R.get(i,60); write(t+"/a.mid",100,i,[(k*1.5,1.3,p+(0 if I[i][0]==128 or i in("gran","taiko") else o),90) for k,o in enumerate((0,2,4,5,7))],[]); out[i]=loud(fluid(t+"/a.mid",t+"/a.raw"))
    CAL.write_text(json.dumps(out)); return out
def measure(new):
    out={}
    for i in new:
        with tempfile.TemporaryDirectory() as t:
            p={"fid":71,"ocar":76,"whis":81,"uke":69,"sham":60,"wood":62,"bell":60,"steel12":57}.get(i,60)
            write(t+"/a.mid",100,i,[(k*1.5,1.3,p+o,90) for k,o in enumerate((0,2,4,5,7))],[]); out[i]=loud(fluid(t+"/a.mid",t+"/a.raw"))
    return out
def render(sc,name,total,wet=.42,tail=2.7,dry=None,rate="128k",outdir=None):
    cal=json.loads(CAL.read_text()) if CAL.exists() else calibrate(); cal={**cal,**measure([i for i in dict.fromkeys(n[0].split('~')[0] for n in sc.n) if i not in cal])}; N=int(total*60/sc.bpm*RATE+tail*1.1*RATE); d=np.zeros((N,2)); w=np.zeros((N,2)); rep={}
    with tempfile.TemporaryDirectory() as tmp:
        for i in dict.fromkeys(n[0] for n in sc.n):
            write(tmp+"/a.mid",sc.bpm,i,[n[1:] for n in sc.n if n[0]==i],[c[1:] for c in sc.c if c[0]==i.split('~')[0]]); x=fluid(tmp+"/a.mid",tmp+"/a.raw")[:N].astype(float)
            full,i=i,i.split('~')[0]; b,p,pan,lv,send=I[i]; x*=.06/max(cal[i],1e-4)*10**(lv/20)
            if i in("aah","ooh","vox"): x=sosfilt(butter(1,5200,"low",fs=RATE,output="sos"),x,axis=0)
            if i not in("cb","cbf","tuba","gran","taiko","timp","organ","pizzb"): x=sosfilt(butter(1,90,"high",fs=RATE,output="sos"),x,axis=0)
            th=(pan+1)*np.pi/4; m=x.mean(1); side=(x[:,0]-x[:,1])*.35; y=np.stack([m*np.cos(th)*1.35+side,m*np.sin(th)*1.35-side],1)
            d[:len(y)]+=y*(1-send*.45); w[:len(y)]+=y*send; rep[i]=round(20*np.log10(max(1e-6,np.sqrt((y**2).mean()))),1)
    mix=d+hall(w,wet*2.1,tail)-w*.55; mix=sosfilt(butter(2,30,"high",fs=RATE,output="sos"),mix,axis=0)
    mix-=.32*sosfilt(butter(1,3800,"high",fs=RATE,output="sos"),mix,axis=0); mid=mix.mean(1,keepdims=True); mix=mid+(mix-mid)*.82
    e=int(tail*.7*RATE); mix[-e:]*=(np.linspace(1,0,e)**1.6)[:,None]
    h=RATE//5; l=np.sqrt((mix[:len(mix)//h*h].reshape(-1,h,2)**2).mean((1,2))); mix*=.125/np.sqrt((l[l>l.max()*.12]**2).mean())
    env=np.convolve(np.abs(mix).max(1),np.ones(RATE//40)/(RATE//40),"same"); mix*=np.minimum(1,(.4/np.maximum(env,1e-6))**.5)[:,None]
    mix=np.where(np.abs(mix)>.62,np.sign(mix)*(.62+.3*np.tanh((np.abs(mix)-.62)/.3)),mix)
    o=(outdir or S/"out/music"); o.mkdir(parents=True,exist_ok=True)
    subprocess.run(["ffmpeg","-y","-v","error","-f","f32le","-ar",str(RATE),"-ac","2","-i","-","-c:a","libmp3lame","-b:a",rate,"-map_metadata","-1",str(o/f"{name}.mp3")],input=mix.astype("<f4").tobytes(),check=True)
    print(name,f"{N/RATE:.1f}s peak {np.abs(mix).max():.2f}",(o/f"{name}.mp3").stat().st_size,"bytes",len(sc.n),"notes",rep,flush=True)
if __name__=="__main__": print({k:round(20*np.log10(max(v,1e-6)),1) for k,v in calibrate().items()})
