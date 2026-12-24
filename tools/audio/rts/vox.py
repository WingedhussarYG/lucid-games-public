"""rts/vox.py <scratch>    The nineteen languages Qwen does not speak: one real take of every line, by the voice it belongs to."""
import difflib,json,sys,time,unicodedata
from pathlib import Path
import numpy as np, soundfile as sf, torch
from faster_whisper import WhisperModel
from voxcpm import VoxCPM
sys.path.insert(0,sys.argv[1]+"/rts"); from plan import realm,KEYS
S=Path(sys.argv[1]); OUT=S/"rts/raw"; REF=S/"full/ref"; torch.set_num_threads(4); T=time.time()
ear=WhisperModel(str(S/"model/ear"),device="cpu",compute_type="int8",cpu_threads=4)
plain=lambda s:"".join(c for c in unicodedata.normalize("NFD",s).lower() if c.isalnum())
f=S/"rts/vox.json"; log=json.loads(f.read_text()) if f.exists() else {}
m=VoxCPM.from_pretrained(str(S/"model/vox"),load_denoiser=False,optimize=False); R=m.tts_model.sample_rate; print("loaded",round(time.time()-T),flush=True)
# soldier A says everything a soldier says, soldier B the first of each pair and the alarm, the villager the work, the commander the great moments
JOBS=[("0-"+k,"cr-1",k) for k in KEYS[:6]]+[("alarm","bw-gunner","alarm"),("1-a1","bw-gunner","a1"),("1-s1","bw-gunner","s1"),("1-m1","bw-gunner","m1")]+[(k,"az-12",k) for k in("wood","farm","build")]+[("3-s1","az-12","s1"),("3-m1","az-12","m1")]+[(k,"az-10",k) for k in("age","win")]+[("4-s1","az-10","s1"),("4-a1","az-10","a1")]
L=[(l,car,g,n,w,t[k],k) for l,e,car,g,t in realm() if e=="v" for n,w,k in JOBS]; print(len(L),flush=True)
for l,car,g,n,w,t,k in L:
    key=f"{l}/{n}"
    if key in log: continue
    best=None; got=[]
    for i in range(3):
        torch.manual_seed(50+i); how="(shouting a battle charge)" if k[0]=="a" and k!="age" else "(proclaiming proudly)" if k in("age","win") else "(answering firmly)"
        x=np.asarray(m.generate(text=how+t,reference_wav_path=str(REF/f"{w}.wav"),cfg_value=2.0,inference_timesteps=8,max_len=int(30+len(t)*4)),np.float32).reshape(-1)
        pad=np.concatenate([np.zeros(R//2,np.float32),x,np.zeros(R//2,np.float32)]); y=np.interp(np.arange(0,len(pad),R/16000),np.arange(len(pad)),pad).astype(np.float32)
        h="".join(s.text for s in ear.transcribe(y,language=car,beam_size=2,temperature=0,without_timestamps=True)[0]).strip()
        s=difflib.SequenceMatcher(None,plain(t),plain(h),autojunk=False).ratio(); d=len(x)/R; s=round(s*(.55 if d>1.8+.12*len(t) or d<.35 else 1),2); got.append((s,h,round(d,2)))
        if best is None or s>best[0]: best=(s,x)
        if s>=(.78 if g==1 else .5): break
        if i==1 and g>1: break
    (OUT/l).mkdir(parents=True,exist_ok=True); sf.write(OUT/l/f"{n}.wav",best[1],R); log[key]=got; f.write_text(json.dumps(log,ensure_ascii=False)); print(round(time.time()-T),key,got[-1],best[0],flush=True)
print("done",flush=True)
