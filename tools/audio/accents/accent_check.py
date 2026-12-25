"""accent_check.py : names the accent of every English take (CommonAccent ECAPA, 16 classes). A take in the wrong accent is set aside and
handed back to record.py; `settle` then puts the best take of each line, words and accent together, back in place."""
import sys,re,os,json,shutil,torch,librosa,warnings; warnings.filterwarnings("ignore")
from pathlib import Path
from speechbrain.lobes.features import Fbank
from speechbrain.processing.features import InputNormalization
from speechbrain.lobes.models.ECAPA_TDNN import ECAPA_TDNN,Classifier
W=Path(os.environ["ACCENT_WORK"]); P=str(W/"acc16")+"/"; L={int(b):a for a,b in re.findall(r"'(\w+)' => (\d+)",open(P+"accent_encoder.txt").read().split("=====")[0])}; torch.set_num_threads(int(os.environ.get("THREADS","4")))
E=ECAPA_TDNN(80,activation=torch.nn.LeakyReLU,channels=[1024]*4+[3072],kernel_sizes=[5,3,3,3,1],dilations=[1,2,3,4,1],attention_channels=128,lin_neurons=192); C=Classifier(192,out_neurons=16)
E.load_state_dict(torch.load(P+"embedding_model.ckpt",map_location="cpu",weights_only=True)); C.load_state_dict(torch.load(P+"classifier.ckpt",map_location="cpu",weights_only=True)); E.eval(); C.eval(); fb=Fbank(n_mels=80); nm=InputNormalization(norm_type="sentence",std_norm=False)
def accent(f):
    x=torch.tensor(librosa.load(f,sr=16000)[0])[None]
    with torch.inference_mode(): z=torch.softmax(C(E(nm(fb(x),torch.ones(1)),torch.ones(1))).squeeze()*30,-1)
    return {L[i]:float(v) for i,v in enumerate(z)}
WANT=dict(GB=("england","wales","australia","newzealand","southatlandtic","ireland","scotland"),US=("us","canada"),SCOT=("scotland","ireland")); FLOOR=dict(GB=.5,US=.5,SCOT=.4)
pool=W/"takes"; pool.mkdir(exist_ok=True); led=W/"takes.json"; T=json.loads(led.read_text()) if led.exists() else {}; best={}
for r in (W/"full.jsonl").read_text().splitlines():
    e=json.loads(r)
    if e["l"]!="en" or e["a"] not in WANT: continue
    if e["s"]<-5: best.pop(e["i"],None)
    elif e["s"]>best.get(e["i"],{"s":-9})["s"]: best[e["i"]]=e
bad={}; n=0
for i,e in best.items():
    f=W/f"full/en/{i}.wav"; t=T.setdefault(i,[])
    if any(abs(x["m"]-f.stat().st_mtime)<.01 for x in t): x=[x for x in t if abs(x["m"]-f.stat().st_mtime)<.01][0]
    else: p=accent(f); x=dict(m=f.stat().st_mtime,s=e["s"],a=e["a"],p=round(sum(p[k] for k in WANT[e["a"]]),3),top=max(p,key=p.get),n=len(t)); t.append(x); shutil.copy2(f,pool/f"{i}.{x['n']}.wav"); n+=1
    if x["p"]<FLOOR[e["a"]]: bad[i]=e
led.write_text(json.dumps(T)); import collections
print("checked",n,"of",len(best),{a:f"{sum(1 for i,e in best.items() if e['a']==a and i not in bad)}/{sum(1 for e in best.values() if e['a']==a)}" for a in WANT},flush=True)
if sys.argv[1:]==["settle"]:
    out=collections.Counter()
    for i,t in T.items():
        x=max(t,key=lambda x:min(x["s"],.95)+.5*min(x["p"]/FLOOR[x["a"]],1)); shutil.copy2(pool/f"{i}.{x['n']}.wav",W/f"full/en/{i}.wav"); out[x["a"],x["p"]>=FLOOR[x["a"]],x["s"]>=.8]+=1
    print("settled",dict(out))
elif sys.argv[1:]==["again"]:
    with (W/"full.jsonl").open("a") as f:
        for i,e in bad.items(): f.write(json.dumps(dict(i=i,l="en",a=e["a"],s=-9,d=0,p=0,t=e["t"],h="accent"),ensure_ascii=False)+"\n")
