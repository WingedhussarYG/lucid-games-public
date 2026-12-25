"""pick_scots.py : the best of the Scottish takes: right words first, then the accent, then the pace."""
import sys,os,json,shutil,collections; from pathlib import Path
s=Path(__file__).with_name("accent_check.py").read_text(); exec(s[:s.index("WANT=")]); D=W/"scot"; R=collections.defaultdict(list)
for l in (D/"log.jsonl").read_text().splitlines(): e=json.loads(l); a=accent(D/f"{e['i']}.{e['n']}.wav"); e["a"]=a["scotland"]+a["ireland"]; R[e["i"]].append(e)
(W/"full/en").mkdir(parents=True,exist_ok=True); lo=[]
for i,t in R.items():
    x=max(t,key=lambda e:min(e["s"],.9)+.5*e["a"]); shutil.copy2(D/f"{i}.{x['n']}.wav",W/f"full/en/{i}.wav"); lo.append((round(x["s"],2),round(x["a"],2),i,x["h"][:50]))
for z in sorted(lo): print(*z)
