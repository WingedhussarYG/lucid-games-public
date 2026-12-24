import sys; sys.path.insert(0,sys.path[0]+"/../work")
from band import *
from pathlib import Path
OUT=S/"out/music2"
I.update({"shaku":(0,77,-.15,0,.65),"koto":(0,107,-.35,3,.45),"pan":(0,75,-.12,-1,.6),"sitar":(0,104,-.3,1,.45),"mar":(0,12,.3,3,.45),"kal":(0,108,.35,3,.5),"tabla":(0,117,.1,-2,.35),"accord":(0,21,.3,-9,.4),"bcl":(0,71,-.05,0,.5),"steel":(0,25,-.35,-2,.4)})
def go(s,name,total,wet=.42,tail=2.7): render(s,name,total,wet,tail,outdir=OUT)
W=[(0,.9,0),(1,.8,7),(2,.8,7)] # waltz bass

def fairwind():
    """순풍: G major, 6/8, the liveliest one."""
    s=Score(372,21); s.bar=6
    A="d5/1 g5/1 a5/1 b5/2 a5/1 | g5/2 e5/1 d5/3 | e5/1 g5/1 a5/1 b5/2 d6/1 | a5/6 | d5/1 g5/1 a5/1 b5/2 a5/1 | g5/2 e5/1 c6/2 b5/1 | a5/2 g5/1 f#5/2 a5/1 | g5/5 r/1"
    CA="G C:3 G:3 Em:3 G:3 D G C D G"
    B="b5/2 c6/1 d6/2 b5/1 | c6/2 b5/1 a5/3 | b5/2 a5/1 g5/2 e5/1 | f#5/2 g5/1 a5/3 | b5/2 c6/1 d6/2 e6/1 | d6/2 b5/1 g5/3 | a5/1 b5/1 c6/1 b5/2 a5/1 | g5/5 r/1"
    CB="G Am Em D G G C:3 D:3 G"
    C="e5/3 g5/3 | f#5/3 b5/3 | e5/3 g5/2 a5/1 | b5/6 | c6/3 b5/2 a5/1 | b5/3 g5/3 | a5/3 e5/2 g5/1 | f#5/6"; CC="Em Bm C G Am Em A7 D"
    jig=[(0,1.6,0),(3,1.6,7)]; tam="7.45.4"
    s.arp("steel",0,"G G C:3 D:3 G",68,"0 2 3 1 2 3",1,floor=50); s.hit("kit",0,4,tam,1,54,56); s.bass("pizzb",12,"C:3 D:3 G",74,pat=jig); s.mel("glock",18,"g5/1 b5/1 d6/1 g6/3",48)
    def bed(t,c,v,full):
        s.bass("pizzb",t,c,78,pat=jig); s.arp("steel",t,c,60,"0 2 3 1 2 3",1,floor=50); s.hit("kit",t,8,tam,1,54,62); s.hit("taiko",t,8,"5..3..",1,52,48+full*12)
        if full: s.arp("vaf",t,c,58,"0 1 2 1 2 1",1,floor=52,hold=.7); s.bass("cb",t,c,76,pat=jig); s.bass("vc",t,c,66,floor=40)
    t=24; bed(t,CA,1,0); s.mel("violin",t,A,88); t=72; bed(t,CA,1,0); s.mel(["flute",("violin",0,-8)],t,A,84); s.mel("clar",t,"b4/6 c5/3 b4/3 g4/3 b4/3 a4/6 b4/6 c5/6 a4/6 b4/6",62)
    t=120; bed(t,CB,1,1); s.mel(["vn1",("violin",0,-2)],t,B,92); s.mel("oboe",t,B,66,-12); s.crash(t,72)
    t=168; s.arp("harp",t,CC,64,"0 1 2 3 4 3",1,floor=52); s.bass("vc",t,CC,66,floor=40); s.mel("cor",t,C,84,-12); s.pads(["vntr","vatr"],t,CC,44,floor=60); s.mel("flute",t+24,"e6/3 d6/2 c6/1 | d6/3 b5/3 | c#6/3 a5/2 b5/1 | a5/6",66); s.hit("kit",t+24,4,"5..4..",1,54,48); s.roll("timp",t+36,12,38,24,88)
    t=216; bed(t,CA,1,1); s.crash(t,96); s.mel(["vn1",("vn1f",0,-4),("flute",12,-12),("vn2",-12,-2)],t,A,100); s.mel("horn",t,"g4/3 b4/3 c5/3 b4/3 b4/3 d5/3 a4/6 g4/3 b4/3 c5/6 a4/3 f#4/3 g4/6",80); s.timp(t,CA,68,"8..4..",1)
    t=264; bed(t,CB,1,1); s.crash(t,92); s.mel(["vn1",("flute",0,-4),("picc",12,-16),("tpt",-12,-8)],t,B,102); s.pads(["horn","horn","tbn"],t,CB,62,floor=50); s.timp(t,CB,74,"8..5..",1)
    t=312; s.crash(t,98); s.mel(["violin","flute"],t,"d5/1 g5/1 a5/1 b5/2 a5/1 | g5/1 a5/1 b5/1 d6/3 | g6/6",94); s.pads(["vn2","va","horn"],t,"G D G",80,floor=55); s.bass("cb",t,"G D G",84); s.add("timp",t+12,3,43,92)
    go(s,"azure-fairwind",330,.36,2.4)

def night():
    """먼바다의 별: D major, slow 3/4."""
    s=Score(84,22); s.bar=3
    A="f#5/2 e5/1 | a5/3 | d5/2 b4/1 | e5/3 | f#5/2 g5/1 | a5/2 b5/1 | g5/1 f#5/1 e5/1 | d5/3"; CA="D F#m Bm A D D Em:2 A7:1 D"
    B="b4/2 d5/1 | f#5/2 e5/1 | g5/2 b5/1 | a5/3 | b5/2 a5/1 | g5/2 e5/1 | f#5/1 e5/1 c#5/1 | d5/3"; CB="Bm Bm G A G Em A7 D"
    up="0 1 2 3 4 3"
    s.arp("harp",0,"D G/D D A",56,up,.5,floor=50,hold=2.5); s.bass("cb",0,"D D D A",44); s.pads(["vntr","vntr","vatr"],3,"G D A",34,floor=60); s.mel("cel",6,"a6/1 f#6/1 d6/1 | e6/3",40)
    t=12
    def bed(t,c,v): s.arp("harp",t,c,v,up,.5,floor=50,hold=1.5); s.bass("cb",t,c,v-6); s.pads(["vn2","va","vatr"],t,c,v-14,floor=57)
    bed(t,CA,56); s.mel("clar",t,A,82); t=36; bed(t,CA,56); s.mel("cello",t,A,88,-12); s.mel("flute",t,"r/3 | e6/2 c#6/1 | r/3 | c#6/3 | r/3 | f#6/3 | r/3 | a5/3",58)
    t=60; bed(t,CB,58); s.mel(["violin"],t,B,82); s.mel("cello",t,"b3/3 | d4/3 | g3/3 | c#4/3 | d4/3 | b3/3 | a3/3 | d4/3",66)
    t=84; bed(t,CB,64); s.mel(["vn1",("clar",0,-12)],t,B,88); s.mel("horn",t,"f#4/3 | f#4/3 | b4/3 | c#5/3 | b4/3 | b4/3 | a4/3 | f#4/3",64); s.arp("cel",t,CB,38,"- 5 - 7 - 6",.5,floor=62,hold=2)
    t=108; bed(t,CA,66); s.mel(["vn1",("cello",-12,2),("flute",0,-10)],t,A,92); s.pads(["ooh","ooh","ooh"],t,CA,50,floor=60); s.arp("cel",t,CA,40,"- 5 - 7 - 6",.5,floor=62,hold=2)
    t=132; s.arp("harp",t,"G D/F# Em A7 D D",54,up,.5,floor=50,hold=3); s.bass("cb",t,"G D/F# Em A7 D D",46); s.pads(["vntr","vntr","vatr"],t,"G D/F# Em A7 D D",36,floor=60); s.mel("clar",t,"b4/2 g4/1 | a4/3 | g4/2 b4/1 | a4/3 | f#4/6",68); s.mel("glock",t+12,"a6/2 f#6/1 | d6/3",34)
    go(s,"azure-night",151,.6,4)

def storm():
    """거친 물결: D minor, 6/8, running."""
    s=Score(420,23); s.bar=6
    A="d5/3 f5/3 | e5/2 f5/1 a5/3 | g5/3 bb5/3 | a5/6 | d5/3 f5/3 | g5/2 a5/1 bb5/3 | a5/2 g5/1 e5/3 | c#5/3 e5/3"; CA="Dm A7 Gm Dm Bb Gm A7 A"
    B="f5/3 a5/3 | c6/3 a5/3 | bb5/3 g5/3 | a5/3 e5/3 | f5/3 d5/3 | eb5/3 g5/3 | f5/3 d5/3 | e5/6"; CB="F F Gm A Dm Eb Bb A7"
    run="0 1 2 3 2 1"
    def sea(t,c,v,hi):
        s.arp("vcf",t,c,v,"0 2 1 2 1 2",1,floor=38,hold=.8); s.arp("vaf",t,c,v-4,run,1,floor=50,hold=.8); s.bass("cbf",t,c,v+4,pat=[(0,2.6,0),(3,2.6,0)])
        if hi: s.arp("vn2f",t,c,v-8,"3 4 5 6 5 4",.5,floor=55,hold=.45)
        s.timp(t,c,v-2,"8..5..",1)
    s.bass("cb",0,"Dm Dm Dm Dm",70); s.roll("timp",0,24,38,20,92); s.arp("vcf",6,"Dm Dm Dm",66,"0 2 1 2 1 2",1,floor=38,hold=.8); s.swell(["vcf","cb"],0,24,50,127); s.mel("horn",12,"a3/3 d4/3 | f4/3 e4/3",84)
    t=24; s.crash(t,98); sea(t,CA,82,0); s.mel(["horn",("clar",0,-8)],t,A,92,-12); t=72; s.crash(t,98); sea(t,CA,86,1); s.mel(["vn1",("oboe",0,-8)],t,A,98); s.pads(["tbn","tbn"],t,CA,60,floor=48)
    t=120; s.crash(t,100); sea(t,CB,88,1); s.mel(["vn1",("horn",-12,0),("vn1f",0,-4)],t,B,102); s.pads(["aah","aah","aah"],t,CB,66,floor=55); s.hit("taiko",t,8,"9..6.4",1,45,84)
    t=168; ch="Gm Gm Dm Dm Eb Eb A7 A7"; s.crash(t,80); s.arp("va",t,ch,56,run,1,floor=50,hold=1.5); s.bass("vc",t,ch,64,floor=38); s.mel("cello",t,"d4/3 g4/3 | bb4/3 a4/3 | f4/6 | a3/3 d4/3 | g4/3 eb4/3 | bb3/3 eb4/3 | e4/3 g4/3 | a4/6",88); s.roll("timp",t+24,24,45,20,104); s.swell(["va","vc"],t+24,t+48,80,127)
    t=216; s.crash(t,108); sea(t,CA,94,1); s.mel(["vn1",("vn1f",0,-3),("tpt",0,-4),("horn",-12,4)],t,A,108); s.pads(["tbn","tbn","aah","aah"],t,CA,76,floor=50); s.bass("tuba",t,CA,78,floor=33); s.hit("taiko",t,8,"9..6.5",1,45,96)
    t=264; s.crash(t,108); sea(t,CB,94,1); s.mel(["vn1",("vn1f",0,-3),("horn",-12,4),("tpt",0,-4)],t,B,108); s.pads(["tbn","tbn","aah","aah"],t,CB,78,floor=50); s.bass("tuba",t,CB,80,floor=33); s.hit("taiko",t,8,"9..6.5",1,45,98)
    t=312; s.crash(t,108); s.arp("vcf",t,"Dm Dm",90,"0 2 1 2 1 2",1,floor=38,hold=.8); s.pads(["vn1","vn2","va","tbn"],t,"Dm Dm",92,floor=52); s.bass("cb",t,"Dm Dm",94); s.roll("timp",t,10,38,100,40); s.mel("horn",t,"a4/3 f4/3 | d4/6",96)
    go(s,"azure-storm",327,.34,2.4)

TH1="a4/2 d5/1 d5/2 e5/1 | f#5/2 e5/1 f#5/2 a5/1 | b5/3 a5/2 g5/1 | a5/3 e5/3 | f#5/2 g5/1 a5/2 f#5/1 | d5/3 b4/2 d5/1 | e5/2 f#5/1 g5/2 e5/1 | d5/5 r/1"
def europe():
    """항구, 유럽: the main tune as a courtly dance in G, 3/4, guitar and oboe."""
    s=Score(126,24); s.bar=3
    A="d5/1 g5/1 a5/1 | b5/1.5 a5/.5 b5/1 | e6/1 d6/1 c6/1 | d6/2 a5/1 | b5/1 c6/1 d6/1 | g5/1.5 e5/.5 g5/1 | a5/1 b5/.5 a5/.5 f#5/1 | g5/3"; CA="G G C D G Em D7 G"
    B="g5/1 f#5/1 e5/1 | b5/2 g5/1 | a5/1 g5/1 f#5/1 | e5/2 b4/1 | c5/1 e5/1 g5/1 | b5/1.5 a5/.5 g5/1 | f#5/1 a5/1 c6/1 | b5/2 a5/1"; CB="Em Em D Em C G D7 G:2 D:1"
    gt="0 2 3 4 3 2"
    s.arp("guitar",0,"G D/F# Em D",72,gt,.5,floor=43); s.add("cembd",0,2,55,60)
    def bed(t,c,v): s.arp("guitar",t,c,v,gt,.5,floor=43); s.bass("pizzb",t,c,v+4,pat=W)
    t=12; bed(t,CA,66); s.mel("oboe",t,A,80); s.hit("kit",t,8,"5.3.4.",.5,54,40)
    t=36; bed(t,CA,66); s.mel(["violin",("oboe",-12,-10)],t,A,84); s.pads(["va","vc"],t,CA,46,floor=50); s.hit("kit",t,8,"5.3.4.",.5,54,46)
    t=60; bed(t,CB,64); s.mel("clar",t,B,80); s.arp("harp",t,CB,50,"4 5 6 5 4 5",.5,floor=43); s.pads(["vntr","vatr"],t,CB,38,floor=60)
    t=84; bed(t,CB,68); s.mel(["vn1",("flute",0,-6)],t,B,88); s.pads(["vn2","va","horn"],t,CB,54,floor=52); s.bass("vc",t,CB,60,floor=36); s.hit("kit",t,8,"6.4.5.",.5,54,50)
    t=108; s.crash(t,64); bed(t,CA,72); s.mel(["vn1",("flute",0,-4),("oboe",-12,-6)],t,A,94); s.mel("horn",t,"b4/3 | d5/3 | e5/3 | f#4/3 | g4/3 | e4/3 | f#4/3 | g4/3",66); s.pads(["vn2","va"],t,CA,60,floor=55); s.bass("cb",t,CA,68); s.hit("kit",t,8,"7.4.5.",.5,54,54); s.hit("taiko",t,8,"6.....",.5,50,48)
    t=132; bed(t,"C D7 G G",58); s.mel("oboe",t,"e5/1 g5/1 e5/1 | d5/1 c5/1 a4/1 | b4/3 | r/3",70); s.mel("guitar",t+9,"g4/.5 b4/.5 d5/.5 g5/1.5",70)
    go(s,"azure-port-europe",145,.38,2.4)

def orient():
    """항구, 지중해 동쪽과 아라비아: D with a raised third and a flat second."""
    s=Score(104,25); s.bar=4
    A="d5/1 eb5/.5 f#5/.5 g5/1 f#5/1 | eb5/.5 d5/.5 eb5/1 d5/2 | f#5/1 g5/.5 a5/.5 bb5/1 a5/1 | g5/.5 f#5/.5 g5/1 f#5/2 | a5/1 bb5/.5 a5/.5 g5/1 f#5/1 | g5/.5 f#5/.5 eb5/1 f#5/2 | eb5/.5 f#5/.5 eb5/.5 d5/.5 c5/1 eb5/1 | d5/4"
    CA="D Eb:2 D:2 D Gm:2 D:2 D Eb:2 D:2 Cm:2 Eb:2 D"
    B="a5/1.5 bb5/.5 c6/1 bb5/1 | a5/1 g5/1 a5/2 | g5/1.5 a5/.5 bb5/1 a5/1 | g5/1 f5/1 g5/2 | f5/1.5 g5/.5 a5/1 g5/1 | f#5/1 eb5/1 d5/2 | eb5/1 g5/1 f#5/1 eb5/1 | d5/4"; CB="F F Gm Gm Bb D Cm:2 D:2 D"
    mak="8.35 6.4. 83.5 6.45"
    def drum(t,n,v): s.hit("taiko",t,n,"8..5 ..6. 8.5. 6...",.25,52,v); s.hit("kit",t,n,mak,.25,54,v-8)
    def ud(t,c,v): s.arp("lute",t,c,v,"0 2 3 2 4 3 2 1",.5,floor=45,hold=.9)
    s.bass("vc",0,"D5 D5 D5 D5",50,floor=36); s.mel("lute",0,"d4/.5 eb4/.5 f#4/1 g4/.5 f#4/.5 eb4/1 | d4/2 a3/2 | f#4/.5 g4/.5 a4/1 bb4/.5 a4/.5 g4/1 | f#4/2 d4/2",80); drum(8,2,48)
    t=16; drum(t,8,56); ud(t,CA,64); s.bass("vc",t,CA,54,floor=36); s.mel("cor",t,A,84)
    t=48; drum(t,8,60); ud(t,CA,66); s.arp("dulc",t,CA,52,"3 4 5 4 6 5 4 3",.25,floor=50,hold=.4); s.bass("cb",t,CA,66); s.mel(["violin",("oboe",0,-8)],t,A,88); s.pads(["va","vc"],t,CA,46,floor=50)
    t=80; drum(t,8,54); ud(t,CB,62); s.bass("cb",t,CB,64); s.mel("flute",t,B,84); s.pads(["vntr","vatr"],t,CB,42,floor=58)
    t=112; s.crash(t,76); drum(t,8,68); ud(t,CB,68); s.arp("dulc",t,CB,56,"3 4 5 4 6 5 4 3",.25,floor=50,hold=.4); s.bass("cb",t,CB,76); s.mel([("vn1",0,0),("vn2",-12,0),("flute",0,-8)],t,B,94); s.pads(["horn","va","vc"],t,CB,58,floor=48)
    t=144; s.crash(t,80); drum(t,8,72); ud(t,CA,70); s.arp("dulc",t,CA,58,"3 4 5 4 6 5 4 3",.25,floor=50,hold=.4); s.bass("cb",t,CA,80); s.mel(["vn1",("vn2",-12,0),("cor",0,-4)],t,A,96); s.pads(["horn","va","vc"],t,CA,58,floor=48)
    t=176; s.bass("vc",t,"D5 D5 D5",50,floor=36); s.mel("cor",t,"g5/1 f#5/1 eb5/1 f#5/1 | d5/4 | r/4",72); s.mel("lute",t+4,"r/1 f#4/.5 eb4/.5 d4/1 c4/.5 eb4/.5 | d4/4",72); drum(t,1,44)
    go(s,"azure-port-orient",189,.4,2.6)

def eastasia():
    """항구, 동아시아: five notes on D, 4/4, flute, koto, cello."""
    s=Score(88,26); s.bar=4
    A="a4/1 b4/1 d5/2 | e5/1 d5/.5 b4/.5 a4/2 | b4/1 d5/1 e5/1 f#5/1 | e5/4 | f#5/1.5 e5/.5 d5/1 e5/1 | b4/1 d5/.5 b4/.5 a4/2 | b4/1 a4/.5 b4/.5 e5/1 d5/1 | d5/4"; CA="D Bm:2 D:2 G A Bm G:2 D:2 Em:2 A:2 D5"
    B="f#5/2 a5/1 b5/1 | a5/1.5 f#5/.5 e5/2 | d5/1 e5/1 f#5/1 a5/1 | e5/4 | b5/2 a5/1 f#5/1 | e5/1.5 d5/.5 b4/2 | a4/1 b4/1 d5/1 e5/1 | d5/4"; CB="D A Bm A G Em G:2 A:2 D5"
    k1="0 2 3 4 5 4 3 2"
    def koto(t,c,v): s.arp("koto",t,c,v,k1,.5,floor=50,hold=1.5)
    s.mel("koto",0,"d6/.25 b5/.25 a5/.25 f#5/.25 e5/.25 d5/.25 b4/.25 a4/2.25 | d4/1 a4/1 d5/2 | r/2 e5/.5 f#5/.5 a5/1 | b5/2 a5/2",78); s.bass("vc",4,"D5 D5 A5",40,floor=36); s.mel("glock",12,"a6/4",30)
    t=16; koto(t,CA,60); s.mel("shaku",t,A,86); s.bass("vc",t,CA,48,floor=36)
    t=48; koto(t,CA,62); s.mel("cello",t,A,88,-12); s.mel("flute",t,"r/4 | r/2 e6/1 d6/1 | r/4 | b5/2 a5/2 | r/4 | r/2 d6/1 e6/1 | r/4 | a5/4",60); s.pads(["vntr","vatr"],t,CA,38,floor=60); s.bass("cb",t,CA,50); s.hit("taiko",t,8,"5.....3. ....4...",.25,48,44)
    t=80; koto(t,CB,62); s.mel(["violin"],t,B,84); s.pads(["va","vc"],t,CB,46,floor=50); s.bass("cb",t,CB,54); s.hit("taiko",t,8,"6.....3. ....4...",.25,48,48)
    t=112; s.crash(t,60); koto(t,CB,70); s.mel(["vn1",("shaku",0,-4),("vn2",-12,-4)],t,B,92); s.pads(["horn","va","vc"],t,CB,56,floor=50); s.bass("cb",t,CB,64); s.hit("taiko",t,8,"7.....4. ..5.4...",.25,46,60); s.arp("harp",t,CB,50,"4 5 6 7 8 7 6 5",.25,floor=50)
    t=144; koto(t,"D Bm G:2 A:2 D5",56); s.mel("shaku",t,"a4/1 b4/1 d5/2 | e5/1 d5/.5 b4/.5 a4/2 | b4/1 d5/1 e5/2 | d5/4",78); s.bass("vc",t,"D Bm G:2 A:2 D5",42,floor=36); s.mel("glock",t+12,"a6/2 d6/2",30)
    go(s,"azure-port-eastasia",161,.52,3.2)

def spice():
    """항구, 인도와 동남아시아: A drone, bright raised fourth, bells and sitar."""
    s=Score(108,27); s.bar=4
    A="a4/1 c#5/.5 d#5/.5 e5/1 f#5/1 | e5/1.5 d#5/.5 c#5/2 | e5/1 f#5/.5 g#5/.5 a5/1 g#5/1 | f#5/1 e5/3 | a5/1 g#5/.5 f#5/.5 e5/1 f#5/1 | e5/.5 d#5/.5 c#5/1 b4/2 | c#5/.5 d#5/.5 e5/1 c#5/.5 b4/.5 c#5/1 | a4/4"
    CA="A5 A A5 A5 A A:2 E:2 A A5"
    B="e5/1 a5/1 b5/1 c#6/1 | b5/1.5 a5/.5 g#5/2 | f#5/1 g#5/1 a5/1 c#6/1 | b5/4 | c#6/1 b5/.5 a5/.5 g#5/1 a5/1 | f#5/1.5 e5/.5 c#5/2 | b4/.5 c#5/.5 e5/1 f#5/1 g#5/1 | a5/4"; CB="A E F#m E A F#m E A5"
    tab="8..5 6.45 7.55 6.4."
    def drone(t,n,v): s.bass("vc",t," ".join(["A5"]*n),v,floor=33); s.arp("sitar",t," ".join(["A5"]*n),v+2,"0 1 2 1 0 1 2 1",.5,floor=45,hold=2)
    def dr(t,n,v): s.hit("tabla",t,n,tab,.25,57,v); s.hit("taiko",t,n,"6....... 4.......",.25,50,v-6); s.hit("kit",t,n,"4...4...4...4...",.25,54,v-18)
    def bells(t,c,v): s.arp("vibe",t,c,v,"0 2 3 2 4 3 5 3",.25,floor=57,hold=1)
    drone(0,4,48); s.mel("sitar",2,"a4/.5 c#5/.5 e5/1 | d#5/.5 e5/.5 f#5/1 e5/2 | c#5/.5 b4/.5 a4/3",80); dr(8,2,50)
    t=16; drone(t,8,48); dr(t,8,58); s.mel("sitar",t,A,88); s.arp("kal",t,CA,48,"3 5 4 6",.5,floor=57)
    t=48; drone(t,8,48); dr(t,8,60); s.mel(["flute"],t,A,86); s.mel("sitar",t,"r/4 | r/2 e5/.5 d#5/.5 c#5/1 | r/4 | r/2 e5/.5 f#5/.5 e5/1 | r/4 | r/4 | r/4 | r/1 a4/.5 c#5/.5 e5/2",74); s.pads(["vntr","vatr"],t,CA,40,floor=60)
    t=80; dr(t,8,56); bells(t,CB,50); s.bass("vc",t,CB,56,floor=36); s.bass("pizzb",t,CB,64,pat=[(0,.9,0),(1.5,.5,7),(2,.9,0)]); s.mel("oboe",t,B,82); s.pads(["vn2","va"],t,CB,46,floor=55)
    t=112; s.crash(t,72); dr(t,8,70); bells(t,CB,54); s.bass("vc",t,CB,62,floor=36); s.bass("cb",t,CB,66); s.mel(["vn1",("flute",0,-4),("vn2",-12,0)],t,B,94); s.pads(["horn","va"],t,CB,56,floor=50); s.arp("sitar",t,CB,58,"0 1 2 3",.5,floor=45)
    t=144; s.crash(t,72); drone(t,8,52); dr(t,8,72); bells(t,CA,50); s.mel(["vn1",("flute",0,-2),("sitar",0,-6)],t,A,92); s.bass("cb",t,CA,62)
    t=176; drone(t,3,46); s.mel("sitar",t,"e5/.5 d#5/.5 c#5/1 b4/.5 c#5/.5 a4/1 | r/4 | a4/4",74); s.mel("vibe",t+4,"e6/1 c#6/1 a5/2",54)
    go(s,"azure-port-spice",189,.42,2.8)

def newworld():
    """항구, 신대륙과 아프리카, 대양: marimba, pan flute, guitar; 6 against 4."""
    s=Score(336,28); s.bar=6
    A="g5/2 a5/1 c6/3 | a5/2 g5/1 e5/3 | f5/2 g5/1 a5/2 g5/1 | e5/3 d5/3 | g5/2 a5/1 c6/2 d6/1 | e6/3 c6/3 | a5/2 c6/1 b5/2 g5/1 | c6/5 r/1"; CA="C C F:3 G:3 C:3 G:3 C Am F:3 G:3 C"
    B="e5/2 g5/1 a5/3 | g5/2 e5/1 c5/3 | d5/2 e5/1 f5/2 a5/1 | g5/6 | a5/2 b5/1 c6/3 | b5/2 a5/1 g5/2 e5/1 | f5/2 a5/1 g5/2 f5/1 | e5/3 g5/3"; CB="Am C Dm G F Em Dm:3 G:3 C"
    mb="0 2 3 1 3 4"
    def bed(t,c,v,full=0):
        s.arp("mar",t,c,v,mb,1,floor=48,hold=1); s.bass("pizzb",t,c,v+8,pat=[(0,1.8,0),(2,1.8,7),(4,1.8,0)]); s.hit("taiko",t,8,"8.46.4",1,55,v-6); s.hit("agogo",t,8,"5.5.5.",1,62,v-26); s.hit("kit",t,8,"3533.5",1,70,v-22)
        if full: s.arp("steel",t,c,v-6,"0 2 3 2 1 2",1,floor=50); s.bass("cb",t,c,v+6)
    s.arp("mar",0,"C C F:3 G:3 C",66,mb,1,floor=48,hold=1); s.hit("taiko",12,2,"8.46.4",1,55,56); s.mel("kal",18,"g5/1 c6/1 e6/1 g6/3",60)
    t=24; bed(t,CA,62); s.mel("pan",t,A,84); t=72; bed(t,CA,64,1); s.mel(["pan",("clar",-12,-8)],t,A,86); s.pads(["vatr","vntr"],t,CA,40,floor=58)
    t=120; bed(t,CB,62,1); s.mel(["violin",("oboe",0,-8)],t,B,86); s.pads(["va","vc"],t,CB,50,floor=50)
    t=168; bed(t,CB,68,1); s.mel(["vn1",("flute",12,-10),("vn2",-12,0)],t,B,94); s.pads(["horn","horn","va"],t,CB,60,floor=52); s.crash(t,72)
    t=216; bed(t,CA,72,1); s.crash(t,80); s.mel(["vn1",("pan",0,0),("tpt",-12,-10)],t,A,96); s.pads(["horn","aah","aah"],t,CA,60,floor=54); s.timp(t,CA,60,"7..4..",1)
    t=264; s.arp("mar",t,"F:3 G:3 C C",62,mb,1,floor=48,hold=1); s.mel("pan",t,"a5/2 c6/1 b5/2 g5/1 | c6/6 | r/6",78); s.hit("taiko",t,2,"6.35.3",1,55,46); s.mel("kal",t+12,"e6/1 g6/1 c7/4",50)
    go(s,"azure-port-newworld",285,.36,2.4)

def battle():
    """포연: D minor to F, brave rather than grim. 4/4 at 144."""
    s=Score(144,29); s.bar=4
    A="d4/1.5 a4/.5 a4/2 | bb4/1 a4/1 g4/1 a4/1 | f4/1.5 c5/.5 c5/2 | d5/1 c5/1 bb4/1 a4/1 | bb4/1.5 d5/.5 f5/2 | e5/1 d5/1 c5/1 e5/1 | d5/1.5 c5/.5 bb4/1 g4/1 | a4/4"; CA="Dm Gm:2 Dm:2 F Bb:2 F:2 Bb C Gm A"
    B="f5/2 c5/1 f5/1 | a5/3 g5/1 | f5/1 g5/1 a5/1 bb5/1 | c6/4 | bb5/2 a5/1 g5/1 | a5/2 f5/2 | g5/1 a5/1 bb5/1 g5/1 | a5/4"; CB="F F Bb F Gm Dm Gm:2 C:2 A"
    ost="0 0 7 0 0 7 0 0 7 0 5 0 7 5 3 2"; ac=(0,3,6,10,12); sn="8.55 6.6. 8.55 6666"
    def drive(t,c,v,hi=0,tr=0):
        s.ost("vcf",t,c,v,"0 0 7 0 0 7 0 0 7 0 0 7 12 7 0 7",.25,tr,36,ac); s.ost("vaf",t,c,v-6,"0 0 7 0 0 7 0 0 7 0 0 7 12 7 0 7",.25,tr,48,ac); s.bass("cbf",t,c,v+6,tr,pat=[(0,.9,0),(1.5,.4,0),(2,.9,0),(3,.4,7)])
        if hi: s.arp("vn2f",t,c,v-10,"3 4 5 4",.25,tr,floor=52,hold=.24)
        s.hit("kit",t,8,sn,.25,38,v-28); s.hit("taiko",t,8,"9..5..7.8...6.6.",.25,45,v)
    s.roll("timp",0,8,38,40,104); s.hit("kit",0,2,sn,.25,38,60); s.mel(["horn",("tpt",0,-8)],2,"a4/.75 a4/.25 d5/1 | r/2 d5/.75 d5/.25 f5/1 | e5/4",96); s.bass("cb",0,"Dm Dm A A",80); s.crash(8,96); s.ost("vcf",8,"A A",80,"0 0 7 0 0 7 0 0 7 0 0 7 12 7 0 7",.25,0,36,ac); s.mel("tpt",12,"r/1 e5/.5 e5/.5 a5/2",94)
    t=16; s.crash(t,104); drive(t,CA,84); s.mel(["horn",("horn",0,-6),("tbn",-12,-6)],t,A,104); s.timp(t,CA,78,"9..6",1)
    t=48; s.crash(t,104); drive(t,CA,88,1); s.mel([("vn1",12,0),("tpt",0,-2),("horn",0,0)],t,A,104); s.pads(["tbn","tbn","va"],t,CA,66,floor=48); s.timp(t,CA,82,"9..6",1); s.bass("tuba",t,CA,70,floor=33)
    t=80; s.crash(t,108); drive(t,CB,84,1); s.mel(["vn1",("vn1f",0,-4),("horn",-12,2)],t,B,104); s.pads(["aah","aah","tbn","tbn"],t,CB,70,floor=50); s.bass("tuba",t,CB,74,floor=33); s.timp(t,CB,82,"9.56",1)
    t=112; ch="Dm Dm Bb Bb Gm Gm A A"; s.crash(t,84); s.ost("pizz",t,ch,64,"0 0 7 0 0 7 0 0 7 0 0 7 12 7 0 7",.25,0,48,ac,.8); s.bass("cb",t,ch,64); s.hit("kit",t,8,"5..3 3.3. 5..3 3434",.25,38,44); s.mel("clar",t,"a4/1 d5/1 f5/2 | e5/1 d5/1 a4/2 | bb4/1 d5/1 f5/2 | g5/1 f5/1 d5/2",80); s.mel("horn",t+16,"g4/1 bb4/1 d5/2 | f5/1 eb5/1 d5/2 | c#5/2 e5/2 | a5/4",92); s.roll("timp",t+24,8,45,30,112); s.pads(["vatr","vntr"],t+16,"Gm Gm A A",60,floor=58); s.swell(["vatr","vntr"],t+16,t+32,60,127)
    t=144; s.crash(t,114); drive(t,CA,94,1,2); s.mel([("vn1",12,2),("tpt",0,2),("horn",0,4),("tbn",-12,0)],t,A,108,2); s.pads(["aah","aah","tbn","tbn"],t,CA,82,2,floor=50); s.bass("tuba",t,CA,80,2,floor=33); s.timp(t,CA,94,"9.67",1,2)
    t=176; s.crash(t,114); drive(t,CB,94,1,2); s.mel(["vn1",("vn1f",0,-2),("tpt",0,0),("horn",-12,6)],t,B,110,2); s.pads(["aah","aah","tbn","tbn"],t,CB,86,2,floor=50); s.bass("tuba",t,CB,84,2,floor=33); s.timp(t,CB,96,"9.67",1,2)
    t=208; s.crash(t,112); s.pads(["vn1","vn2","va","tbn","tbn"],t,"Em Em",100,floor=50); s.bass("cb",t,"Em Em",100); s.bass("tuba",t,"Em Em",90,floor=33); s.mel(["tpt",("horn",-12,4)],t,"b4/1 e5/1 g5/2 | b5/4",106); s.roll("timp",t,7,40,110,50)
    go(s,"azure-battle",218,.34,2.4)

def siege():
    """성벽 앞에서: C minor, a heavy march. 4/4 at 92."""
    s=Score(92,30); s.bar=4
    A="c4/1 g4/1 g4/1.5 f4/.5 | eb4/1 d4/.5 eb4/.5 c4/2 | ab4/1 c5/1 bb4/1 ab4/1 | g4/4 | c5/1 bb4/1 ab4/1.5 g4/.5 | f4/1 ab4/1 g4/1 f4/1 | eb4/1 f4/1 d4/1.5 c4/.5 | c4/4"; CA="Cm Cm Ab G Ab Fm Eb:2 G:2 Cm"
    B="eb5/2 d5/1 c5/1 | bb4/2 g4/2 | ab4/2 c5/1 eb5/1 | d5/4 | f5/2 eb5/1 d5/1 | eb5/2 c5/2 | ab4/1 c5/1 b4/1 d5/1 | g5/4"; CB="Cm Eb Ab Bb Fm Cm Ab:2 G:2 G"
    mar=[(0,.8,0),(1,.4,7),(1.5,.4,7),(2,.8,0),(3,.8,7)]; sn="8...6.6.8...6666"
    def march(t,c,v,n=8): s.bass("cbf",t,c,v,pat=mar); s.bass("vcf",t,c,v-4,floor=36,pat=mar); s.timp(t,c,v,"9.7.",1); s.hit("taiko",t,n,"9.......8.....5.",.25,43,v+6); s.hit("kit",t,n,sn,.25,38,v-34)
    s.hit("taiko",0,4,"9.......8.....5.",.25,43,76); s.hit("kit",8,2,sn,.25,38,46); s.bass("cb",0,"Cm Ab:2 G:2 Cm G",60); s.mel("tuba",4,"c3/3 g2/1 | ab2/2 g2/2 | c3/4",80); s.pads(["vatr","vatr","vntr"],8,"Cm G",46,floor=55)
    t=16; march(t,CA,80); s.mel([("tbn",0,0),("horn",0,0)],t,A,98); t=48; s.crash(t,92); march(t,CA,84); s.mel([("vn2",12,0),("va",0,0),("horn",0,0)],t,A,98); s.pads(["tbn","tbn","aah"],t,CA,64,floor=48); s.bass("tuba",t,CA,74,floor=33)
    t=80; s.crash(t,94); march(t,CB,82); s.mel(["vn1",("horn",-12,2)],t,B,98); s.pads(["aah","aah","tbn","tbn"],t,CB,70,floor=48); s.arp("vaf",t,CB,64,"0 1 2 1",.25,floor=50,hold=.24)
    t=112; ch="Cm Cm Ab Ab Fm Fm G G"; s.bass("cb",t,ch,60); s.hit("taiko",t,8,"7.......5.......",.25,43,64); s.mel("cello",t,"g3/2 c4/2 | eb4/3 d4/1 | c4/2 ab3/2 | eb4/4",84); s.mel("cor",t+16,"f4/2 ab4/2 | c5/3 ab4/1 | b4/2 d5/2 | g4/4",80); s.pads(["vatr","vntr"],t,ch,42,floor=57); s.roll("timp",t+24,8,43,30,110); s.swell(["vatr","vntr"],t+16,t+32,60,127)
    t=144; s.crash(t,112); march(t,CA,96); s.mel([("tpt",12,-4),("horn",0,6),("tbn",0,2),("vn1",12,2)],t,A,106); s.pads(["aah","aah","aah","tbn"],t,CA,86,floor=52); s.bass("tuba",t,CA,86,floor=33); s.arp("vn2f",t,CA,72,"3 4 5 4",.25,floor=50,hold=.24); s.bass("organ",t,CA,52,floor=36)
    t=176; s.crash(t,112); s.pads(["vn1","vn2","va","tbn","tbn"],t,"Cm Cm",96,floor=50); s.bass("cb",t,"Cm Cm",98); s.bass("tuba",t,"Cm Cm",88,floor=33); s.mel("horn",t,"g4/1 eb4/1 c4/2 | c4/4",100); s.hit("taiko",t,1,"9.......9.......",.25,43,100); s.roll("timp",t+4,3,36,96,40)
    go(s,"azure-siege",185,.42,3)

def ruins():
    """잊힌 해도: E lydian, celesta and winds."""
    s=Score(76,31); s.bar=4
    A="b5/2 g#5/1 a#5/1 | b5/1 e5/3 | c#6/2 a#5/1 f#5/1 | g#5/4 | b5/1 c#6/1 d#6/2 | c#6/1 g#5/3 | a5/1 b5/1 f#5/2 | e5/4"; CA="E E F#/E E G#m C#m A:2 B:2 E"
    B="g5/2 b5/1 d6/1 | c#6/3 b5/1 | a5/2 f#5/1 a5/1 | b5/4 | g5/2 e5/1 g5/1 | f#5/2 a5/2 | g#5/1 a#5/1 b5/1 d#6/1 | c#6/4"; CB="G A D Bm C D E F#"
    st="0 - 4 - 6 - 5 -"; w="4 7 6 8 5 9 6 7"
    s.arp("cel",0,"E F#/E E F#/E",52,"9 - 7 - 8 - 6 - - - 5 - - - - -",.5,floor=52,hold=3); s.pads(["vntr","vntr","vatr"],4,"F#/E E F#/E",32,floor=62); s.bass("cb",4,"E E E",40); s.mel("shaku",10,"b4/1 e5/1 | f#5/4",60)
    def bed(t,c,v): s.arp("cel",t,c,v,w,.5,floor=52,hold=1.1); s.arp("harp",t,c,v,st,.5,floor=45,hold=1.8); s.bass("cb",t,c,v-4); s.pads(["vntr","vntr","vatr"],t,c,v-16,floor=60)
    t=16; bed(t,CA,50); s.mel("flute",t,A,80); t=48; bed(t,CA,52); s.mel("clar",t,A,82,-12); s.mel("oboe",t,"r/4 | r/2 e6/1 b5/1 | r/4 | r/2 b5/2 | r/4 | r/2 e6/2 | r/4 | b5/4",56)
    t=80; bed(t,CB,54); s.mel("cor",t,B,84,-12); s.mel("violin",t+16,"e6/2 c6/1 e6/1 | d6/2 f#6/2 | b5/1 c#6/1 d#6/2 | a#5/4",62)
    t=112; bed(t,CB,60); s.mel(["vn1",("flute",0,-6)],t,B,90); s.pads(["ooh","ooh","ooh","horn"],t,CB,58,floor=55); s.bass("vc",t,CB,60,floor=36); s.timp(t,CB,46,"6...",1); s.crash(t,56)
    t=144; bed(t,CA,56); s.mel(["flute",("vibe",0,-14)],t,A,78); s.pads(["ooh","ooh"],t,CA,46,floor=60)
    t=176; s.arp("cel",t,"F#/E E",46,"9 - 7 - 8 - 6 -",.5,floor=52,hold=3); s.pads(["vntr","vntr","vatr"],t,"F#/E E",32,floor=62); s.bass("cb",t,"E E",38); s.mel("shaku",t,"a#4/2 f#4/2 | e4/4",56)
    go(s,"azure-ruins",185,.62,4.4)

def court():
    """왕궁의 밀서: G minor, harpsichord and a string quartet, 3/4."""
    s=Score(112,32); s.bar=3
    A="d5/1 g5/1 bb5/1 | a5/1.5 g5/.5 f#5/1 | g5/1 d5/1 eb5/1 | d5/2 c5/1 | bb4/1 d5/1 g5/1 | f5/1.5 eb5/.5 d5/1 | eb5/1 c5/1 a4/1 | bb4/1 a4/2"; CA="Gm D Gm:2 Cm:1 D Gm Bb Cm D"
    A2="d5/1 g5/1 bb5/1 | a5/1.5 g5/.5 f#5/1 | g5/1 d5/1 eb5/1 | d5/2 c5/1 | bb4/1 d5/1 g5/1 | a5/1.5 bb5/.5 c6/1 | bb5/1 a5/1 f#5/1 | g5/3"; CA2="Gm D Gm:2 Cm:1 D Gm F D Gm"
    B="f5/1 bb5/1 d6/1 | c6/1.5 bb5/.5 a5/1 | bb5/1 f5/1 g5/1 | f5/2 eb5/1 | d5/1 f5/1 bb5/1 | a5/1.5 g5/.5 f5/1 | g5/1 eb5/1 c5/1 | d5/3"; CB="Bb F Bb:2 Eb:1 Bb Bb F Cm D"
    def cemb(t,c,v): s.arp("cemb",t,c,v,"0 2 3 4 3 2",.5,floor=50,hold=.6); s.bass("cembd",t,c,v-6,floor=36,pat=[(0,.9,0),(1,.8,12),(2,.8,7)])
    for k,p in enumerate((43,50,55,58,62,67,70,74)): s.add("cembd",k*.09,2.5,p,80)
    s.mel("cembd",3,"d5/.5 eb5/.5 d5/.5 c5/.5 bb4/.5 a4/.5 | g4/.5 a4/.5 bb4/.5 c5/.5 d5/1 | f#4/3",78)
    t=12
    for m,c in ((A,CA),(A2,CA2)): s.mel("cembd",t,m,88); s.bass("cembd",t,c,74,floor=43,pat=W); s.bass("cello",t,c,50,floor=36); t+=24
    for m,c in ((A,CA),(A2,CA2)): cemb(t,c,66); s.mel(["violin"],t,m,86); s.pads(["vn2","va"],t,c,52,floor=55); s.bass("vc",t,c,64,floor=36,pat=W); t+=24
    cemb(t,CB,66); s.mel("oboe",t,B,82); s.pads(["vn2","va"],t,CB,50,floor=55); s.bass("vc",t,CB,60,floor=36,pat=W); t+=24
    cemb(t,CB,72); s.mel(["vn1",("oboe",0,-8)],t,B,92); s.pads(["vn2","va","horn"],t,CB,60,floor=53); s.bass("vc",t,CB,68,floor=36,pat=W); s.bass("cb",t,CB,62); s.timp(t,CB,44,"6..",1); t+=24
    cemb(t,CA2,76); s.mel(["vn1",("violin",0,-6),("vn2",-12,0)],t,A2,96); s.pads(["va","horn"],t,CA2,60,floor=53); s.bass("vc",t,CA2,72,floor=36,pat=W); s.bass("cb",t,CA2,66); s.timp(t,CA2,50,"6..",1); t+=24
    for k,p in enumerate((43,50,55,58,62,67,70,74,79)): s.add("cembd",t+k*.12,4,p,84)
    s.pads(["va","vc"],t,"Gm Gm",44,floor=48); go(s,"azure-court",t+7,.32,2.2)

def stings():
    s=Score(330,41); s.bar=6; s.roll("timp",0,6,45,40,96); s.mel(["horn",("tpt",0,-4)],0,"a4/2 d5/1 d5/2 e5/1 | f#5/2 a5/1 d6/3 | d6/12",98); s.pads(["vn1","vn2","va","tbn"],6,"G:3 A:3 D D",88,floor=52); s.crash(12,104); s.bass("cb",6,"G:3 A:3 D D",90); s.arp("harp",6,"G:3 A:3 D",80,"0 1 2 3 4 5 6 7 8",.334,floor=43); s.mel("glock",12,"d6/1 f#6/1 a6/4",50); s.timp(12,"D",90,"9.....",1); go(s,"azure-sting-depart",25,.42,2.2)
    s=Score(96,42); s.bar=4; s.arp("harp",0,"E:2",76,"0 1 2 3 4 5 6 7 8 9 10 11",.166,floor=45,hold=3); s.arp("cel",1,"E:3",60,"4 5 6 7 8 9",.25,floor=52,hold=2); s.pads(["vn1","vn2","va","ooh","ooh"],2,"F#/E:2 E:5",74,floor=57); s.bass("cb",2,"E:7",70); s.mel(["flute",("vn1",0,-4)],2,"c#6/1 d#6/1 e6/5",88); s.mel("horn",2,"f#4/1 a#4/1 b4/5",76); s.crash(4,70); go(s,"azure-sting-discover",9.5,.6,3)
    s=Score(132,43); s.bar=4; s.mel(["tpt",("horn",-12,4),("tpt",-5,-8)],0,"a4/.5 a4/.5 a4/.5 d5/1.5 f#5/1 | a5/1.5 g5/.5 b5/1 c#6/1 | d6/4",106); s.pads(["tbn","tbn","vn2","va","aah"],1.5,"D:2.5 G:2 A:2 D:4",94,floor=50); s.bass("cb",1.5,"D:2.5 G:2 A:2 D:4",94); s.bass("tuba",1.5,"D:2.5 G:2 A:2 D:4",84,floor=33); s.roll("timp",6,2,45,60,108); s.crash(8,114); s.timp(8,"D",100,"9.9.",.5); s.mel("vn1",8,"f#6/4",100); go(s,"azure-sting-win",13,.4,2.4)
    s=Score(66,44); s.bar=4; s.mel(["cello",("va",0,-8)],0,"a4/1 f4/1 e4/1 d4/1 | bb3/2 a3/2 | d4/3",88); s.pads(["vatr","vatr","vc"],0,"Dm Bb:2 A:2 Dm:3",58,floor=48); s.bass("cb",0,"Dm Bb:2 A:2 Dm:3",64); s.mel("horn",4,"r/2 e4/1 c#4/1 | d4/3",62); s.roll("timp",8,2.5,38,54,18); go(s,"azure-sting-loss",11.5,.55,3)
if __name__=="__main__":
    for k in sys.argv[1:]: globals()[k]()
