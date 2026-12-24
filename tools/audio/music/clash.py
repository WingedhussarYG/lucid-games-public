import sys,collections,importlib; sys.path[:0]=[sys.path[0]+"/../work"]; songs=importlib.import_module(sys.argv[1])
N='C C# D Eb E F F# G G# A Bb B'.split(); DR={"timp","taiko","gran","kit","agogo"}
def chk(s,name,total,*a,**k):
    print("==",name); q=.25*(2 if s.bar==6 else 1); bad=collections.defaultdict(float); who=collections.defaultdict(set)
    ns=[n for n in s.n if n[0] not in DR]
    x=0
    while x<total:
        on=[(i,p) for i,t,d,p,v in ns if t-.02<=x+q/2<t+min(d,3)]
        for i,p in on:
            for j,r in on:
                if (r-p)%12==1 and abs(r-p)<30: b=int(x//s.bar); bad[b,N[p%12],N[r%12]]+=q/ max(1,1); who[b,N[p%12],N[r%12]]|={i,j}
        x+=q
    # weight counts pairs; show the heaviest
    for k,v in sorted(bad.items(),key=lambda z:-z[1])[:7]: print(f"bar {k[0]} {k[1]}-{k[2]} {v:.1f}",sorted(who[k]))
songs.render=chk
import az; az.render=chk
[setattr(m,"render",chk) for m in (songs,az,sys.modules.get("rl",az))]
for f in sys.argv[2:]: getattr(songs,f)()
