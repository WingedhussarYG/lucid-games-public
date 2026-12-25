"""record_scots.py FIRST LAST : several takes of the Scottish lines. No cast voice is mixed in, it would wash the accent out; the references are shouts that already passed both checks; build.py sets the three throats apart."""
import sys; from pathlib import Path; __file__=str(Path(__file__).with_name("record.py")); exec(compile(open(__file__).read().split("if __name__")[0],"record.py","exec"))
D=W/"scot"; D.mkdir(exist_ok=True)
CROWN="Fur the crown! Charge! Not one step back!"; HORNS="Soond the horns! Charge! Break their banners doon!"
J=[x for x in plan.raw() if x[2]=="SCOT"]; P=[m.create_voice_clone_prompt(ref_audio=str(H/"ref"/f"en-SCOT-{v}.wav"),ref_text=t)[0] for v,t in enumerate((HORNS+" "+CROWN,CROWN+" "+HORNS,CROWN+" "+HORNS))]
prompt=lambda *a:None
def say(b,seed):
    Q=[P[x[4]] for x in b]; REF[:]=[p.ref_code.shape[0] for p in Q]; torch.manual_seed(seed)
    with torch.inference_mode(): ws,r=m.generate_voice_clone(text=[x[5] for x in b],language=["English"]*len(b),voice_clone_prompt=Q,max_new_tokens=62)
    return [np.asarray(w,np.float32) for w in ws],r
L=[]; print("ready",flush=True)
for take in range(int(sys.argv[1]),int(sys.argv[2])):
    for i in range(0,len(J),36):
        b=J[i:i+36]; ws,q=say(b,900+take*7+i); hs=hear(b,ws,q)
        with (D/"log.jsonl").open("a") as f:
            for x,w,h in zip(b,ws,hs): sf.write(D/f"{x[0]}.{take}.wav",w,q); s,d,p=score(x,w,q,h); f.write(json.dumps(dict(i=x[0],n=take,s=s,d=d,p=p,t=x[5],h=h[:80]))+"\n")
        print("take",take,i+len(b),flush=True)
print("done",flush=True)
