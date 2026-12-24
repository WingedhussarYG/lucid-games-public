"""충돌하는 세계: seven peoples, each with a tune for peace and one for war, for full orchestra, organ and choir."""
from rl import *
I.update({"march":(128,56,.15,1,.45)})
def tale(name,bpm,seed,A,CA,B,CB,secs,intro,outro,wet=.46,tail=3.2,floor=36):
    """secs: (tune, leads, pad voices, pad floor, velocity, extra(s,t,chords,v))"""
    s=T(bpm,seed); t=intro(s)
    for tune,lead,pad,pf,v,extra in secs:
        m,c=(A,CA) if tune=="A" else (B,CB)
        if lead: s.mel(lead,t,m,v)
        if pad: s.pads(pad,t,c,max(30,v-34),floor=pf)
        s.bass("cb",t,c,v-22)
        if v>=96: s.crash(t,v+2); s.bass("tuba",t,c,v-24,floor=33); s.bass("vc",t,c,v-20,floor=floor)
        extra(s,t,c,v); t+=32
    outro(s,t); go(s,name,s.end,wet,tail)
def end(s,x): s.end=x
def pomp(sn="8..8 8.7. 8.7. 8788",tk="9.....5.8...6.5.",k=0):
    def f(s,t,c,v):
        s.bass("cbf",t,c,v-18+k,pat=[(0,1.4,0),(1.5,.4,0),(2,.9,0),(3,.9,0)]); s.ost("vcf",t,c,v-24+k,"0 - 0 0 7 - 0 0 12 - 7 7 0 - 7 7",.25,0,36,(0,4,8,12)); s.ost("vaf",t,c,v-32+k,"0 - 12 12 7 - 12 12 T - 12 12 7 - 12 12",.25,0,48,(0,4,8,12)); s.timp(t,c,v-16+k,"9.76",1); s.hit("kit",t,8,sn,.25,38,v-50+k); s.hit("taiko",t,8,tk,.25,45,v-18+k)
    return f
def harp(p="0 1 2 3 4 5 4 3",st=.5,h=2,k=0,who="harp",fl=48): return lambda s,t,c,v:s.arp(who,t,c,v-30+k,p,st,floor=fl,hold=h)
def both(*f): return lambda s,t,c,v:[g(s,t,c,v) for g in f]
def lift(p=38): return lambda s,t,c,v:(s.roll("timp",t+28,4,p,24,104),s.hit("kit",t+28,1,"3344 4455 5566 6788",.25,38,56))
# ---------------------------------------------------------------- peoples of Earth and their fleets
PA="d4/2 a4/1.5 f4/.5 | g4/2 f4/1 d4/1 | c5/2 bb4/1 a4/1 | a4/4 | f4/2 d5/1.5 c5/.5 | bb4/2 a4/1 g4/1 | f4/1 g4/1 a4/1 c5/1 | d5/4"; PCA="Dm Gm F Am Bb Gm F D"
PB="f5/3 e5/1 | d5/2 a4/2 | bb4/2 d5/1 f5/1 | e5/4 | g5/3 f5/1 | e5/2 c5/2 | d5/1 c5/1 bb4/1 d5/1 | c#5/2 e5/2"; PCB="Dm Dm Bb C Gm Am Bb A"
def powers():
    """국경 성계: a horn call over idling engines, then the fleet in review order."""
    def intro(s): s.bass("cb",0,"Dm Dm Bb A",56); s.pads(["vatr","vntr"],0,"Dm Dm Bb A",36,floor=57); s.ost("vcf",8,"Bb A",58,"0 0 0 7 0 0 0 7",.5,0,36,(0,4)); s.mel("horn",2,"a3/1 d4/1 | a4/3 g4/1 | f4/2 d4/2 | e4/2 c#4/2",80); return 16
    def outro(s,t): s.crash(t,88); s.pads(["horn","horn","tbn","va","vn2"],t,"Bb C D D",66,floor=50); s.bass("cb",t,"Bb C D D",74); s.mel("tpt",t,"f4/2 d5/2 | e5/2 g5/2 | f#5/8",88); s.roll("timp",t+8,5,38,70,24); end(s,t+17)
    st=lambda s,t,c,v:(s.ost("vcf",t,c,v-34,"0 0 0 7 0 0 0 7",.5,0,36,(0,4)),s.hit("kit",t,8,"4...3.4.4...3.44",.25,38,v-56))
    tale("galaxy-powers",98,91,PA,PCA,PB,PCB,[("A",["horn"],["vatr","vntr"],55,84,st),("A",["horn",("clar",12,-10)],["vn2","va","vntr"],55,88,both(st,harp("- 5 - 6 - 7 - 6",.5,1.5,0,"cel",60))),("B",["vn1",("cello",-12,-2)],["vn2","va","horn"],52,92,both(harp(),lift())),("A",["tpt",("horn",0,4),("vn1",12,0)],["aah","tbn","tbn"],50,104,pomp()),("B",["vn1",("vn1f",0,-4),("horn",-12,4),("tpt",0,-8)],["aah","aah","tbn","tbn"],50,106,both(pomp(),harp("0 1 2 1",.25,.24,4,"vn2f",54)))],intro,outro)
SA="f#5/3 e5/1 | d5/2 c#5/1 a4/1 | b4/3 d5/1 | e5/4 | f#5/3 a5/1 | g5/2 e5/2 | f#5/1 e5/1 d5/1 c#5/1 | d5/4"; SCA="DM9 Bm9 GM7 As4:2 A:2 D Em9 Bm:3 A:1 D"
SB="a5/3 g5/1 | f#5/2 d5/2 | c6/3 b5/1 | a5/4 | bb5/3 a5/1 | f5/2 d5/2 | e5/2 f#5/1 g5/1 | a5/4"; SCB="D Bm C F Bb Dm Em A"
def holy():
    """별빛 성전: the hymn of Chronica Divina, now sung by the people who march under it."""
    up="0 2 4 5 7 5 4 2"
    def intro(s): s.pads(["vntr","vn1","vatr"],0,"DM9 GM7 DM9 As4",38,floor=62); s.bass("cb",0,"D5 G5/D D5 A5",44); s.arp("harp",0,"DM9 GM7 DM9 As4",52,up,.5,floor=50,hold=2.5); s.mel("ooh",8,"a4/4 | b4/2 a4/2",64); return 16
    def outro(s,t): s.pads(["ooh","ooh","ooh"],t,"GM7 DM9 D",56,floor=57); s.pads(["vntr","vn1"],t,"GM7 DM9 D",44,floor=66); s.bass("cb",t,"G D D",48); s.arp("harp",t,"GM7 DM9",52,up,.5,floor=50,hold=3); s.mel("glock",t+4,"a6/2 f#6/2 | d6/4",40); end(s,t+13)
    st=harp(up,.5,2.5,2,"harp",50); star=harp("- 6 - 8 - 7 - 9",.5,2.5,-14,"cel",60); org=lambda s,t,c,v:s.bass("organ",t,c,v-26,floor=36)
    tale("galaxy-holy",78,92,SA,SCA,SB,SCB,[("A",["ooh"],["vntr","vatr"],60,84,both(st,star)),("A",["violin",("ooh",0,-8)],["vn2","va","ooh"],57,88,both(st,org)),("B",["flute",("vn1",0,-6)],["vntr","vn2","va"],57,86,both(harp("0 2 3 4 5 4 3 2",.25,1,0),lift(45))),("A",[("vn1",12,0),"aah",("horn",-12,0),("vn2",0,2)],["aah","aah","va","tbn"],52,102,both(st,org,lambda s,t,c,v:(s.timp(t,c,v-30,"8...",1),s.mel("tub",t,"d5/8 b4/8 d5/8 a4/4 d5/4",62)))),("B",[("vn1",0,2),"aah",("tpt",0,-8),("horn",-12,4)],["aah","aah","tbn","tbn"],52,106,both(harp("0 1 2 3 4 5 6 5 4 3 2 1",.333,.8,6),org,lambda s,t,c,v:s.timp(t,c,v-20,"9..6",1)))],intro,outro,.56,4)
WA="c#4/1 d4/1 g#4/2 | g4/1 f#4/1 d4/2 | c#4/1 d4/1 a4/2 | g#4/4 | c#5/1 b4/1 g#4/2 | a4/1 g#4/1 d4/2 | e4/1 d4/1 c4/1 d#4/1 | c#4/4"; WCA="C#5 D5 A/C# C#m C#m D5 E:2 G#:2 C#5"
WB="g#4/3 a4/1 | e4/2 c4/2 | d#4/1 e4/1 a4/2 | g#4/4 | c5/2 b4/1 g#4/1 | a4/2 f4/2 | e4/1 d4/1 g#4/1 d4/1 | c#4/4"; WCB="C#m Am Am C#m E Dm E7 C#5"
def swarm():
    """둥지: the swarm's four notes, passed from throat to throat in the dark."""
    def skit(s,t,c,v): s.hit("wood",t,8,"5..4.3...5.43...",.25,52,v-48); s.hit("wood",t,8,"...3...44....3.5",.25,66,v-54); s.hit("taiko",t,8,"7......5....6...",.25,41,v-26)
    def crawl(s,t,c,v): s.ost("vcf",t,c,v-28,"0 1 0 - 0 - 1 0 - 0 - 6 0 - 1 -",.25,0,36,(0,6,11))
    def intro(s): s.bass("cb",0,"C#5 C#5 D5 C#5",58,floor=25); s.pads(["vatr","vatr"],0,"C#5 C#5 D5 C#5",42,floor=49); skit(s,0,"",70); s.hit("wood",16,0,"",1,1,1); s.mel("bcl",4,"c#3/1 d3/1 g#3/2 | g3/1 f#3/1 d3/2 | c#3/4",78); return 16
    def outro(s,t): s.bass("cb",t,"C#5 C#5 C#5",56,floor=25); s.pads(["vatr","ooh"],t,"C#5 D5 C#5",44,floor=49); s.mel("bcl",t,"c#4/1 d4/1 g#4/2 | g4/2 d4/2 | c#4/4",70); end(s,t+13)
    tale("galaxy-swarm",84,93,WA,WCA,WB,WCB,[("A",["bcl",("bsn",-12,-4)],["vatr","vatr"],49,82,skit),("A",["cello",("bcl",12,-8)],["vatr","va","ooh"],49,88,both(skit,crawl)),("B",["cor",("vn2",12,-10)],["vntr","vatr","ooh"],56,84,both(crawl,lift(37))),("A",["horn",("tbn",-12,2),("vn1f",12,-2)],["aah","aah","tbn"],49,102,both(skit,crawl,lambda s,t,c,v:(s.timp(t,c,v-18,"9.6.",1),s.hit("gran",t,8,"9.....7.",.5,40,v)))),("B",["vn1",("horn",0,4),("tbn",-12,0),("vn1f",12,0)],["aah","aah","tbn","tbn"],47,104,both(skit,crawl,lambda s,t,c,v:(s.arp("vaf",t,c,v-34,"0 1 2 3 2 1 0 2",.25,floor=48,hold=.24),s.timp(t,c,v-14,"9.67",1),s.hit("gran",t,8,"9..7..8.",.5,40,v))))],intro,outro,.5,3.4)
DA="c5/3 db5/1 | c5/2 ab4/2 | bb4/2 ab4/1 g4/1 | f4/4 | ab4/2 c5/1 f5/1 | eb5/2 db5/2 | c5/2 bb4/1 g4/1 | f4/4"; DCA="Fm Fm Eb Fm Fm Ab:2 Db:2 C7 Fm"
DB="ab5/2 gb5/2 | f5/2 c5/2 | a5/2 ab5/2 | f5/4 | db5/2 e5/2 | ab5/2 c5/2 | b4/2 d5/2 | c5/2 e5/2"; DCB="Ab Fm A:2 Fm:2 Fm Dbm Ab G C"
def dead():
    """죽은 왕들의 행렬: organ, low men's voices and a bell that is never in a hurry."""
    org=lambda s,t,c,v:(s.pads(["organ","organ","organ"],t,c,v-24,floor=48,breathe=False),s.bass("organ",t,c,v-20,floor=36)); bell=lambda s,t,c,v:[s.add("bell",t+k*16,7,53,v-18) or s.add("tub",t+k*16,7,53,v-28) for k in range(2)]
    def intro(s): bell(s,0,"",86); s.bass("organ",0,"Fm Fm Db C",60,floor=29); s.bass("cb",0,"Fm Fm Db C",54,floor=24); s.pads(["ooh","ooh","ooh"],4,"Fm Db C",52,floor=43); return 16
    def outro(s,t): org(s,t,"Db C Fm Fm",84); s.bass("cb",t,"Db C Fm Fm",70); s.add("bell",t+8,8,53,78); s.pads(["aah","aah","aah"],t,"Db C Fm Fm",56,floor=43); end(s,t+17)
    slow=lambda s,t,c,v:(s.hit("gran",t,8,"9.....6.",.5,40,v-4),s.hit("march",t,8,"6...3.33",.5,38,v-44))
    tale("galaxy-dead",70,94,DA,DCA,DB,DCB,[("A",[("aah",-12,0)],["ooh","ooh"],41,84,both(org,bell)),("A",["cello",("bsn",-12,-4)],["ooh","ooh","vatr"],44,88,both(slow,bell)),("B",[("violin",0,0)],["vntr","vatr","ooh"],55,84,both(harp("0 2 3 4 3 2",.667,2,0,"cemb",41),lift(41))),("A",["horn",("tbn",-12,2),("aah",-12,2)],["aah","aah","aah","tbn"],44,104,both(org,slow,bell,lambda s,t,c,v:s.timp(t,c,v-16,"9..7",1))),("B",["vn1",("tpt",-12,0),("horn",-12,4)],["aah","aah","aah","tbn"],46,106,both(org,slow,bell,lambda s,t,c,v:(s.timp(t,c,v-14,"9.67",1),s.arp("vaf",t,c,v-34,"0 1 2 1 0 1 2 1",.25,floor=48,hold=.24))))],intro,outro,.66,4.6)
MA="e5/1 a5/1 g5/1 e5/1 | f5/2 c5/2 | d5/1 g5/1 f5/1 d5/1 | e5/4 | e5/1 a5/1 b5/1 c6/1 | b5/2 g5/2 | a5/1 g5/1 f5/1 a5/1 | g#5/4"; MCA="Am F G C Am Em F E"
MB="c6/3 b5/1 | a5/2 e5/2 | f5/3 g5/1 | a5/4 | d6/3 c6/1 | b5/2 g5/2 | c6/1 b5/1 a5/1 g#5/1 | a5/4"; MCB="F Am Dm F G Em Am:3 E:1 Am"
def machine():
    """자동 항로: everything on the grid. Marimba, plucked strings, struck metal; warmth only when the horns enter."""
    tick=lambda s,t,c,v:(s.arp("mar",t,c,v-28,"0 2 3 2 4 2 3 2",.25,floor=48,hold=.3),s.ost("pizzb",t,c,v-16,"0 - - 0 - - 0 -",.5,0,36,(0,)),s.hit("agogo",t,8,"5...3...4...3...",.25,62,v-54),s.hit("kit",t,8,"3333",1,37,v-52))
    vib=harp("4 - 3 5 - 4 6 -",.25,.8,0,"vibe",48)
    def intro(s): s.arp("mar",0,"Am Am F E",60,"0 2 3 2 4 2 3 2",.25,floor=48,hold=.3); s.ost("pizzb",4,"Am F E",70,"0 - - 0 - - 0 -",.5,0,36,(0,)); s.hit("agogo",8,2,"5...3...4...3...",.25,62,30); s.bass("cb",8,"F E",48); return 16
    def outro(s,t): tick(s,t,"Am F Am",70); s.bass("cb",t,"Am F Am",50); s.pads(["horn","horn"],t,"Am F Am",46,floor=52); s.add("tub",t+12,4,57,66); s.add("vibe",t+12,4,81,66); end(s,t+15)
    tale("galaxy-machine",116,95,MA,MCA,MB,MCB,[("A",["clar",("vibe",0,-10)],None,0,82,tick),("A",["vn1f",("glock",0,-26)],["va","vatr"],52,84,both(tick,vib)),("B",["horn",("cello",0,-2)] if False else [("horn",-12,0)],["vn2","va","vntr"],57,86,both(tick,lift(45))),("A",["vn1",("tpt",0,-6),("horn",-12,2)],["tbn","tbn","horn"],50,102,both(tick,vib,pomp("8.6. 8.6. 8.6. 8666","9...7...9...7.7."))),("B",["vn1",("vn1f",0,-4),("tpt",-12,-2),("horn",-12,4)],["tbn","tbn","aah","aah"],50,104,both(tick,vib,pomp("8.6. 8.6. 8.6. 8666","9...7...9...7.7.")))],intro,outro,.36,2.4)
TA="e4/1 g4/.5 a4/.5 b4/2 | d5/1 b4/1 a4/2 | g4/1 a4/1 b4/1 d5/1 | e5/4 | e5/1 d5/.5 b4/.5 a4/2 | g4/1 a4/1 b4/1 g4/1 | a4/1 g4/1 e4/1 d4/1 | e4/4"; TCA="Em G G Em Em:2 Am:2 Em Am:3 D:1 Em"
TB="b4/2 e5/2 | f#5/1 g5/1 e5/2 | a5/2 g5/1 f#5/1 | e5/2 b4/2 | c5/2 e5/2 | g5/1 f#5/1 d5/2 | e5/1 g5/1 f#5/1 d#5/1 | e5/4"; TCB="Em Em D Em C G Em:2 B:2 Em"
def tribe():
    """불가의 부족들: war drums at rest, horns across a valley, a song everyone knows."""
    dr=lambda s,t,c,v:(s.hit("taiko",t,8,"9..5.6..8..5.65.",.25,42,v-14),s.hit("taiko",t,8,"..4...4...4..4.4",.25,56,v-32),s.hit("wood",t,8,"5..3 5..3 5.33 5..3",.25,58,v-52),s.hit("gran",t,8,"9.......",.5,40,v-10))
    chant=lambda s,t,c,v:s.pads(["aah","aah","aah"],t,c,v-22,floor=42)
    def intro(s): dr(s,0,"",74); s.hit("taiko",0,1,"9",1,40,70); s.bass("cb",0,"E5 E5 E5 E5",50); s.mel("horn",4,"b3/1.5 b3/.5 e4/2 | r/2 d4/1 b3/1 | e4/4",88); return 16
    def outro(s,t): dr(s,t,"",80); s.pads(["aah","aah","aah"],t,"Em D Em",66,floor=42); s.bass("cb",t,"Em D Em",62); s.mel("horn",t,"b3/1.5 b3/.5 e4/2 | d4/2 f#4/2 | e4/4",88); s.add("gran",t+12,4,40,100); end(s,t+15)
    tale("galaxy-tribe",92,96,TA,TCA,TB,TCB,[("A",["cello",("bsn",-12,-6)],["ooh","ooh"],43,86,dr),("A",["horn",("fid",12,-6)],["aah","aah","aah"],42,90,dr),("B",["fid",("flute",0,-6)],["vn2","va","ooh"],52,86,both(harp("0 2 3 4 3 2",.667,2,0),lift(40))),("A",["horn",("tbn",-12,4),("aah",0,0),("vn1f",12,-6)],["aah","aah","tbn"],43,104,both(dr,lambda s,t,c,v:s.timp(t,c,v-14,"9.77",1))),("B",["vn1",("horn",-12,6),("tpt",0,-8),("fid",0,-6)],["aah","aah","aah","tbn"],45,106,both(dr,pomp("8.66 8.6. 8.66 8.6.","9..6..8.9.6.8.6.")))],intro,outro,.5,3.4)
EA="g4/1 d5/1 c5/1 bb4/1 | a4/2 f4/2 | bb4/1 c5/1 d5/1 f5/1 | d5/4 | eb5/2 d5/1 c5/1 | d5/2 bb4/2 | c5/1 bb4/1 a4/1 f#4/1 | g4/4"; ECA="Gm F Bb Gm Cm Bb Cm:2 D:2 Gm"
EB="bb5/3 a5/1 | g5/2 d5/2 | eb5/2 g5/1 bb5/1 | a5/4 | f5/3 g5/1 | a5/1 bb5/1 c6/2 | bb5/1 a5/1 g5/1 f#5/1 | g5/4"; ECB="Bb Gm Eb F Bb F Gm:3 D:1 Gm"
def crown():
    """왕관과 군기: court strings and an old harpsichord that ends up in front of an army."""
    walk=lambda s,t,c,v:(s.bass("pizzb",t,c,v-16,pat=[(0,.9,0),(1,.9,7),(2,.9,12),(3,.9,7)]),s.arp("cemb",t,c,v-26,R4,.5,floor=50,hold=.6))
    def intro(s): rollup(s,0,(43,50,55,58,62,67,70),78); s.arp("cemb",4,"Gm F D",60,R4,.5,floor=50); s.mel("oboe",4,"d5/2 bb4/1 g4/1 | a4/2 c5/1 a4/1 | f#4/4",74); s.bass("vc",4,"Gm F D",48,floor=36); return 16
    def outro(s,t): s.crash(t,92); s.pads(["horn","horn","tbn","vn2","va"],t,"Eb F G G",74,floor=50); s.bass("cb",t,"Eb F G G",80); s.mel(["tpt",("vn1",0,0)],t,"bb4/2 g5/2 | a5/2 f5/2 | g5/8",96); s.roll("timp",t+8,6,43,84,30); rollup(s,t+8,(43,50,55,59,62,67,71,74,79),80); end(s,t+17)
    tale("galaxy-crown",94,97,EA,ECA,EB,ECB,[("A",["oboe"],["vatr","vntr"],55,82,walk),("A",["violin",("cello",-12,-2)],["vn2","va"],55,88,both(walk,lambda s,t,c,v:s.hit("march",t,8,"4...3.4.4...3.44",.25,38,v-56))),("B",["clar",("vn1",0,-4)],["vn2","va","horn"],52,86,both(harp(),lift(43))),("A",["tpt",("horn",0,4),("vn1",12,0)],["aah","tbn","tbn"],50,104,both(pomp("8..8 8.8. 8..8 8888"),harp(R8,.25,.4,6,"cembd",50))),("B",["vn1",("vn1f",0,-4),("tpt",-12,2),("horn",-12,4)],["aah","aah","tbn","tbn"],50,106,both(pomp("8..8 8.8. 8..8 8888"),harp(R8,.25,.4,6,"cembd",50)))],intro,outro,.42,2.8)
# ---------------------------------------------------------------- war
def eng(acc="0 1 2 1 0 1 2 1",who="vaf",k=-8): return lambda s,t,c,v:(s.arp(who,t,c,v+k,acc,.25,floor=50,hold=.22),s.arp("vn2f",t,c,v+k-6,"2 3 4 3 2 3 4 3",.25,floor=55,hold=.22))
def dk(sn,tk,g="9.......7......."): return lambda s,t,n,v:(s.hit("kit",t,n,sn,.25,38,v-30),s.hit("taiko",t,n,tk,.25,45,v),s.hit("gran",t,n,g,.25,40,v))
def war_powers(): war("galaxy-war-powers",148,101,"d4/1 d4/.5 a4/.5 d5/1.5 c5/.5 | bb4/1 a4/1 f4/2 | g4/1 g4/.5 bb4/.5 d5/1.5 f5/.5 | e5/3 c#5/1 | f5/1 e5/.5 d5/.5 a4/1 d5/1 | c5/1 bb4/.5 a4/.5 f4/2 | g4/1 a4/1 bb4/1 e5/1 | d5/4","Dm Bb Gm A Dm F Gm:3 A:1 Dm","a5/2 f5/1 d5/1 | g5/2 e5/2 | f5/1 g5/1 a5/1 c6/1 | a5/4 | bb5/2 a5/1 g5/1 | f5/2 d5/2 | e5/1 f5/1 g5/1 e5/1 | d5/2 f#5/2","Dm C F F Gm Bb A7 D",eng(),dk("8.66 8.68 8.66 8888","9..6..8.9..6.8.8"),["horn",("tpt",0,-6)],["vn1",("tpt",0,0),("vn2",-12,0)])
def war_holy(): war("galaxy-war-holy",142,102,"b4/1 b4/1 f#5/2 | e5/1 d5/1 c#5/1 d5/1 | g5/1 g5/1 f#5/1 d5/1 | e5/3 c#5/1 | d5/1 d5/1 a5/2 | g5/1 f#5/1 e5/1 g5/1 | f#5/1 e5/1 d5/1 c#5/1 | b4/4","Bm Bm G A D Em Bm:3 F#:1 Bm","f#5/2 b5/2 | a5/1 g5/1 f#5/2 | e5/2 a5/2 | g5/1 f#5/1 e5/2 | d5/2 g5/2 | f#5/1 g5/1 a5/2 | b5/1 a5/1 g5/1 e5/1 | f#5/4","Bm D A Em G D Em F#",lambda s,t,c,v:(eng()(s,t,c,v-2),s.bass("organ",t,c,v-14,floor=36),s.arp("harp",t,c,v-16,R8,.25,floor=50,hold=.6)),dk("7... 7.66 7... 7.66","9.....6.8...6..."),["aah",("vn1",0,0)],["aah",("vn1",0,2),("tpt",0,-8)],lambda s,t,c:s.pads(["ooh","ooh","ooh"],t,c,62,floor=57),root=47)
def war_swarm(): war("galaxy-war-swarm",152,103,"c#5/1 d5/.5 g#5/1.5 g5/1 | f#5/1 d5/1 c#5/2 | c#5/1 d5/.5 a5/1.5 g#5/1 | g#5/4 | b5/1 a5/.5 g#5/1.5 e5/1 | f5/1 e5/1 d5/2 | e5/1 d5/1 c5/1 d#5/1 | c#5/4","C#5 D5 A C#m E Dm E:2 G#:2 C#m","e5/2 g#5/2 | a5/2 c6/2 | b5/2 g#5/2 | f#5/2 d5/2 | e5/2 g#5/2 | c6/2 a5/2 | g#5/1 a5/1 g#5/1 d#5/1 | g#5/4","C#m Am E D C#m Am G# C#m",lambda s,t,c,v:s.ost("vaf",t,c,v-6,"0 1 0 12 0 1 6 0 12 0 1 0 7 6 1 0",.25,0,48,(0,3,8,12)),lambda s,t,n,v:(s.hit("taiko",t,n,"9..8..7.9..8.7.8",.25,42,v+2),s.hit("wood",t,n,"6.46.46.6.46.466",.25,54,v-30),s.hit("gran",t,n,"9.....8...7.....",.25,40,v),s.hit("tabla",t,n,"..6.66....6.6.66",.25,48,v-14)),["horn",("vn2",0,-2),("bcl",-12,0)],["vn1",("horn",-12,4),("tbn",-12,0)],root=37)
def war_dead(): war("galaxy-war-dead",136,104,"f4/1 f4/.5 f4/.5 c5/2 | db5/1 c5/1 ab4/2 | bb4/1 bb4/.5 bb4/.5 f5/2 | eb5/1 db5/1 c5/2 | ab5/1 g5/1 f5/1 c5/1 | db5/1 eb5/1 f5/2 | e5/1 g5/1 c5/1 bb4/1 | ab4/1 g4/1 f4/2","Fm Db Bbm Ab:2 C:2 Fm Db C7 Fm",DB,DCB,lambda s,t,c,v:(eng("0 1 2 1 0 1 2 1")(s,t,c,v-4),s.pads(["organ","organ","organ"],t,c,v-18,floor=48,breathe=False),s.bass("organ",t,c,v-10,floor=36)),dk("8... 8.6. 8... 8.66","9...6...9...6.6."),["tbn",("aah",0,-2),("horn",0,2)],["vn1",("aah",0,-4),("horn",-12,2)],lambda s,t,c:s.pads(["aah","aah","aah"],t,c,58,floor=43),root=41)
def war_machine(): war("galaxy-war-machine",156,105,"a4/.5 a4/.5 e5/1 d5/.5 e5/.5 c5/1 | b4/.5 c5/.5 d5/1 b4/2 | a4/.5 a4/.5 f5/1 e5/.5 f5/.5 d5/1 | e5/4 | a5/.5 a5/.5 e5/1 g5/.5 f5/.5 e5/1 | d5/.5 e5/.5 f5/1 d5/2 | c5/1 b4/1 d5/1 g#4/1 | a4/4","Am G Dm C Am Dm Am:1 E:3 Am",MB,MCB,lambda s,t,c,v:(s.arp("vaf",t,c,v-6,"0 2 3 2 4 2 3 2",.25,floor=48,hold=.2),s.arp("mar",t,c,v-6,"0 2 3 2 4 2 3 2",.25,floor=48,hold=.25),s.arp("vibe",t,c,v-26,"4 - 3 5 - 4 6 -",.25,floor=60,hold=.4)),lambda s,t,n,v:(s.hit("kit",t,n,"8.68 8.68 8.68 8868",.25,38,v-32),s.hit("taiko",t,n,"9...8...9...8.8.",.25,45,v),s.hit("agogo",t,n,"7.5.7.5.7.5.7.55",.25,64,v-42),s.hit("gran",t,n,"9.......",.5,40,v)),["horn",("clar",0,-2)],["vn1",("tpt",-12,2),("horn",-12,2)],root=45)
def war_tribe(): war("galaxy-war-tribe",146,106,"e4/.5 e4/.5 e4/1 g4/.5 a4/.5 b4/1 | b4/.5 a4/.5 g4/1 e4/2 | e4/.5 e4/.5 e4/1 b4/.5 d5/.5 e5/1 | d5/4 | e5/1 d5/.5 b4/.5 d5/1 b4/1 | a4/1 g4/.5 a4/.5 b4/2 | g4/.5 a4/.5 g4/.5 e4/.5 d4/1 f#4/1 | e4/4","Em Em Em G G Am:2 Em:2 C:2 D:2 Em",TB,TCB,lambda s,t,c,v:(s.arp("vaf",t,c,v-10,"0 0 1 0 2 0 1 0",.25,floor=50,hold=.2),s.bass("bsn",t,c,v-16,floor=36,pat=STOMP)),lambda s,t,n,v:(s.hit("taiko",t,n,"9..6..8.9.6.8.88",.25,42,v+6),s.hit("taiko",t,n,"..5...5..5.5..55",.25,56,v-14),s.hit("gran",t,n,"9.......8...7...",.25,40,v+4),s.hit("wood",t,n,"6..5 6..5 6.55 6..5",.25,60,v-32)),["horn",("aah",0,0),("tbn",-12,2)],["vn1",("horn",-12,6),("aah",0,-4),("tpt",0,-6)],lambda s,t,c:s.pads(["aah","aah","aah"],t,c,58,floor=43),root=40)
def war_crown(): war("galaxy-war-crown",140,107,"g4/1 g4/.5 a4/.5 bb4/1 d5/1 | c5/1 bb4/1 a4/2 | bb4/1 bb4/.5 c5/.5 d5/1 g5/1 | f5/4 | eb5/1 d5/.5 c5/.5 g5/1 eb5/1 | d5/1 c5/.5 bb4/.5 f5/1 d5/1 | c5/1 eb5/1 a4/1 f#4/1 | g4/4","Gm F Gm Bb Cm Bb Cm:2 D:2 Gm",EB,ECB,lambda s,t,c,v:(eng()(s,t,c,v),s.arp("cembd",t,c,v-8,R8,.25,floor=50,hold=.35)),dk("8..8 8.8. 8..8 8888","9..6..8.9..6.66."),["tpt",("horn",0,2)],["vn1",("tpt",0,-2),("vn2",-12,0)],root=43)
def ends():
    for pre,k,sd,cembs in (("realm",0,111,True),("galaxy",0,113,False)):
        s=T(116 if cembs else 108,sd); ch="D:2 G:2 A:2 Bm:2 G:2 A:2 D:8" if cembs else "C:2 Ab:2 Bb:2 C:2 Ab:2 Bb:2 C:8"
        m="a4/.5 a4/.5 d5/1 d5/.5 e5/.5 g5/1 | e5/1.5 f#5/.5 f#5/2 | g5/1 b5/1 a5/1 c#6/1 | d6/8" if cembs else "g4/.75 g4/.25 c5/1 eb5/1.5 c5/.5 | d5/1.5 f5/.5 e5/2 | ab5/1.5 g5/.5 f5/1 bb5/1 | c6/8"
        s.crash(0,104); s.mel(["tpt",("horn",-12,6),("vn1",0,0)],0,m,106); s.pads(["aah","aah","tbn","tbn","va"],0,ch,90,floor=50); s.bass("cb",0,ch,92); s.bass("tuba",0,ch,82,floor=33); s.roll("timp",8,4,45 if cembs else 43,50,112); s.crash(12,118); s.timp(12,ch.split()[-1],98,"9.67 9...",1); s.arp("cembd" if cembs else "harp",0,ch,84,R8,.25,floor=50,hold=.5)
        if not cembs: s.bass("organ",0,ch,80,floor=36)
        s.mel("tub",12,"d5/2 a4/2 d5/4" if cembs else "c5/2 g4/2 c5/4",80); go(s,pre+"-won",21,.46,3)
        s=T(62,sd+1); ch="Dm Bb:2 Gm:2 A Dm:6" if cembs else "Cm Ab:2 Fm:2 G Cm:6"
        s.mel(["cello",("cor",0,-8)],0,"d4/1.5 e4/.5 f4/1 a4/1 | bb4/1.5 a4/.5 g4/1 d4/1 | e4/1 c#4/1 a3/2 | d4/5" if cembs else "c4/1.5 d4/.5 eb4/1 g4/1 | ab4/1.5 g4/.5 f4/1 c4/1 | d4/1 b3/1 g3/2 | c4/5",88); s.pads(["vatr","vntr","ooh","ooh"],0,ch,54,floor=50); s.bass("cb",0,ch,60); s.roll("timp",12,4,38 if cembs else 36,50,14); s.add("bell",12,6,50 if cembs else 48,64); go(s,pre+"-lost",18,.58,3.6)
FLEET=[powers,holy,swarm,dead,machine,tribe,crown,war_powers,war_holy,war_swarm,war_dead,war_machine,war_tribe,war_crown,ends]
if __name__=="__main__":
    for k in sys.argv[1:] or [f.__name__ for f in FLEET]: globals()[k]()
