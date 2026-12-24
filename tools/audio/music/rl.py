"""왕국의 세계: every region's tune kept in its own scale and metre, played by harpsichord and orchestra."""
from az import *
I.update({"fid":(0,110,-.2,-1,.5),"ocar":(0,79,-.15,-2,.65),"whis":(0,78,-.15,-5,.65),"uke":(8,24,-.35,0,.4),"sham":(0,106,-.3,0,.4),"wood":(0,115,.35,-4,.5),"bell":(8,14,.4,-2,.75),"steel12":(8,25,.3,-3,.4)})
EST=[(0,.9,0),(1,.4,7),(1.5,.4,12),(2,.9,0),(3,.4,7),(3.5,.4,7)]; HALF=[(0,1.9,0),(2,1.9,7)]; ONE=[(0,1.8,0),(2,1.8,0)]; STOMP=[(0,.8,0),(1,.4,0),(1.5,.4,0),(2,.8,0),(3,.8,7)]
def T(bpm,seed,bar=4,tune=None): s=Score(bpm,seed); s.bar=bar; s.tune=tune or {}; return s
def rollup(s,t,ps,v=82,who="cembd",ln=4,gap=.11):
    for k,p in enumerate(ps): s.add(who,t+k*gap,ln-k*gap,p,v)
def cemb(s,t,m,ch,v,who="cemb",tr=0,left=True):
    """right hand has the tune with short turns on long notes, left hand a rolled fifth and a walking tenor"""
    s.mel(who,t,m,v,tr,.98); at=0
    for w in m.replace("|"," ").split():
        n,d=w.split("/"); d=float(d)
        if n!="r" and d>=2: p=note(n)+tr; [s.add(who,t+at+d/2+k*.11,.12,p+x,v-10) for k,x in enumerate((2,0))]
        at+=d
    if left:
        for a,d,c in s.chords(ch):
            r=low(c["root"]+tr,41); q=c["q"][1] if len(c["q"])>2 else 7
            for k,iv in enumerate((0,7,12)): s.add(who,t+a+k*.035,min(d,1.9),r+iv,v-12)
            for x,iv in ((1,7),(1.5,12),(2,12+q),(2.5,12),(3,7),(3.5,12)):
                if x<d-1e-6: s.add(who,t+a+x,.55,r+iv,v-20)
def drone(s,t,bars,root,v,who=("vc","va")):
    c=" ".join([root+"5"]*bars); s.bass(who[0],t,c,v,floor=36); s.bass(who[1],t,c,v-6,tr=7,floor=50)
R4="0 2 3 4 3 2 3 2"; R8="0 2 3 4 5 4 3 2"; HI="3 4 5 6 7 6 5 4"

def menu():
    """성문 앞에서: D dorian pavane. Opens alone on the harpsichord, which never leaves."""
    s=T(80,61); A="a4/2 d5/1 e5/1 | f5/2 e5/1 d5/1 | c5/1.5 d5/.5 e5/1 c5/1 | a4/4 | a4/2 d5/1 e5/1 | f5/1 g5/1 a5/2 | g5/1 f5/1 e5/1 c5/1 | d5/4"; CA="Dm Bb C Am Dm Dm/F C:2 Am:2 Dm"
    B="a5/2 g5/1 f5/1 | g5/2 e5/2 | f5/1 e5/1 d5/1 f5/1 | e5/3 a4/1 | d5/1 e5/1 f5/1 g5/1 | a5/2 c6/1 a5/1 | bb5/1 a5/1 g5/1 e5/1 | d5/4"; CB="F C Dm Am Bb F Gm:2 A7:2 Dm"
    rollup(s,0,(38,45,50,57,62,65,69,74)); s.mel("cembd",4,"a5/.5 g5/.5 f5/.5 e5/.5 d5/1 c5/1 | d5/4",78)
    t=12; cemb(s,t,A,CA,84,"cembd")
    t=44; s.arp("cembd",t,CA,70,R4,.5,floor=50); s.mel("rec",t,A,82,12); s.mel("cello",t,"d4/4 | d4/2 f4/2 | e4/2 g4/2 | e4/4 | f4/4 | a4/2 f4/2 | e4/2 a3/2 | d4/4",72); s.pads(["vatr","vntr"],t,CA,40,floor=57); s.bass("cb",t,CA,46)
    t=76; s.arp("cembd",t,CB,74,R8,.25,floor=50,hold=.5); s.mel(["vn1",("oboe",0,-10)],t,B,86); s.pads(["vn2","va","ooh","ooh"],t,CB,52,floor=55); s.bass("vc",t,CB,62,floor=36); s.bass("cb",t,CB,56); s.mel("horn",t+16,"r/2 f4/1 g4/1 | a4/4 | g4/2 c#5/2 | a4/4",66)
    t=108; cemb(s,t,A,CA,86,"cemb",0); s.pads(["ooh","ooh","ooh"],t,CA,44,floor=57); s.bass("vc",t,CA,50,floor=36); s.hit("kit",t,8,"5...3.4.",.5,54,38)
    t=140; s.crash(t,98); s.arp("cembd",t,CB,92,R8,.25,floor=50,hold=.4); s.mel(["vn1",("vn1f",0,-4),("flute",0,-8),("horn",-12,0)],t,B,102); s.pads(["aah","aah","tbn","va"],t,CB,72,floor=52); s.bass("cb",t,CB,80); s.bass("tuba",t,CB,66,floor=33); s.timp(t,CB,74,"9...5.6.",.5)
    t=172; s.crash(t,102); s.arp("cembd",t,CA,96,R8,.25,floor=50,hold=.4); s.mel(["vn1",("vn1f",0,-4),("tpt",0,-4),("horn",-12,2)],t,A,106,12 if False else 0); s.mel("picc",t,A,66,12); s.pads(["aah","aah","aah","tbn"],t,CA,82,floor=52); s.bass("cb",t,CA,86); s.bass("tuba",t,CA,74,floor=33); s.timp(t,CA,82,"9...5.6.",.5); s.mel("tub",t,"d5/8 e5/8 d5/8 e5/4 d5/4",56)
    t=204; s.crash(t,92); s.pads(["vn1","vn2","va","horn"],t,"D",76,floor=55); s.bass("cb",t,"D",80); s.add("timp",t,4,38,98); s.mel("cembd",t+4,"a5/.5 g5/.5 f#5/.5 e5/.5 d5/1 a4/1",80); rollup(s,t+8,(38,45,50,57,62,66,69,74,78),86,ln=5); go(s,"realm-menu",t+13,.38,2.6)

def euro(name,bpm,seed,A,CA,B,CB,lead,second,drum,snare,low5,ending,harm=("horn",0),plk="lute",bar=4,solo="cembd",k=1.):
    """west of the Bug: harpsichord drives; 6 sections"""
    s=T(bpm,seed,bar); L=8*bar; b6=bar==6; st=1 if b6 else .5; f8=1 if b6 else .25
    pat="0 2 3 4 3 2" if b6 else R4; fast="0 2 4 3 2 3" if b6 else R8; bs=[(0,1.6,0),(3,1.6,7)] if b6 else EST
    rollup(s,0,[low5,low5+7,low5+12,low5+19,low5+24,low5+28 if ending=="M" else low5+27,low5+31],80,gap=.11*(3 if b6 else 1),ln=bar); s.arp("cembd",bar,CA.split()[0].split(":")[0]+(" "+CA.split()[0].split(":")[0]),68,pat,st,floor=50)
    t=3*bar; cemb(s,t,A,CA,84,"cembd",left=not b6)
    if b6: s.arp("cemb",t,CA,60,pat,1,floor=43)
    s.bass("vc",t,CA,46,floor=36)
    for lead,second,plk in ([(lead,second,plk),('oboe','clar','lute')] if b6 else [(lead,second,plk)]):
        t+=L; s.arp(plk,t,CA,66,pat,st,floor=50); s.arp("cemb",t,CA,60,"- 3 - 4 - 3" if b6 else "- 3 - 4 - 3 - 2",st,floor=50); s.mel(lead,t,A,86); s.bass("pizzb",t,CA,68,pat=bs[:1]+bs[3:4] if not b6 else bs); s.pads(["vatr","vntr"],t,CA,38,floor=57); s.hit("kit",t,8,drum,st if b6 else .25,54,46)
        t+=L; cemb(s,t,B,CB,88,"cembd",left=not b6); s.arp("cemb",t,CB,58,pat,st,floor=43) if b6 else None; s.pads(["vn2","va"],t,CB,52,floor=55); s.bass("vc",t,CB,62,floor=36); s.mel(second,t,B,70,-12); s.hit("kit",t,8,drum,st if b6 else .25,54,40)
        t+=L; s.crash(t,84); s.mel(["vn1",(lead,0,-2)],t,B,94); s.arp("cembd",t,CB,82,pat,st,floor=50); s.bass("vcf",t,CB,80,floor=36,pat=bs); s.bass("cb",t,CB,74); s.pads([harm[0],harm[0],"va"],t,CB,60,floor=52); s.hit("taiko",t,8,snare,st if b6 else .25,48,76*k); s.hit("kit",t,8,drum,st if b6 else .25,54,56)
        t+=L; hush=CB; s.arp("cemb",t,hush,74,fast,f8,floor=50,hold=f8*2); s.mel("cello",t,B,82,-12); s.pads(["vntr","vatr"],t,hush,42,floor=60); s.roll("timp",t+L-bar,bar,low(chord(CB.split()[-1].split(":")[0])["root"],38),20,92)
        t+=L; s.crash(t,102); s.mel(["vn1",("vn1f",0,-4),("tpt",0,-7),(lead,0,-4)],t,A,104); s.mel([("horn",-12,2)],t,A,92); s.arp("cembd",t,CA,96,fast,f8 if b6 else .25,floor=50,hold=f8*1.6); s.arp("cemb",t,CA,82,"3 4 6 5 4 5" if b6 else HI,f8 if b6 else .25,floor=50,hold=f8*1.6); s.bass("vcf",t,CA,88,floor=36,pat=bs); s.bass("cb",t,CA,86); s.bass("tuba",t,CA,66,floor=33); s.pads(["tbn","tbn","aah","aah"],t,CA,68,floor=50); s.timp(t,CA,84,"9..6.5" if b6 else "9.57",1); s.hit("taiko",t,8,snare,st if b6 else .25,48,92*k); s.hit("kit",t,8,drum,st if b6 else .25,54,58); s.hit("kit",t,8,"7..5.6" if b6 else "7.56 6.5. 7.56 6.56",st if b6 else .25,38,50)
    t+=L; r=CA.split()[-1].split(":")[0]; s.crash(t,92); s.pads(["vn1","vn2","va",harm[0]],t,r,78,floor=55); s.bass("cb",t,r,80); s.arp("cembd",t+bar,r,78,fast,f8,floor=50,hold=f8*2); rollup(s,t+2*bar,[low5,low5+7,low5+12,low5+19,low5+24,low5+28,low5+31,low5+36],88,ln=bar*1.3,gap=.1*(3 if b6 else 1)); go(s,name,t+3.3*bar,.34,2.3)
def central(): euro("realm-central",92,62,"g5/1 eb5/1 f5/1 g5/1 | ab5/1.5 g5/.5 f5/2 | g5/1 f5/1 eb5/1 d5/1 | c5/2 g4/2 | c5/1 d5/1 eb5/1 f5/1 | g5/1.5 ab5/.5 bb5/2 | ab5/1 g5/1 f5/1 d5/1 | c5/4","Cm Fm Cm:3 G:1 Cm Ab Eb Fm:2 G7:2 Cm","eb5/2 f5/1 g5/1 | bb5/2 g5/2 | ab5/1 g5/1 f5/1 eb5/1 | f5/3 bb4/1 | eb5/1 f5/1 g5/1 ab5/1 | bb5/1 c6/1 bb5/1 g5/1 | f5/1 ab5/1 g5/1 d5/1 | c5/4","Eb Eb Ab Bb Cm Eb Fm:2 G:2 Cm","shawm","bsn","5..3 4... 5..3 4.3.","8... 6.6. 8... 6.66",36,"m")
def med(): euro("realm-med",348,63,"a5/3 f#5/2 g5/1 | a5/2 b5/1 c6/3 | b5/2 a5/1 g5/2 b5/1 | a5/6 | d5/2 e5/1 f#5/3 | g5/2 f#5/1 e5/3 | c5/2 e5/1 g5/2 e5/1 | d5/6","D D:3 C:3 G D D Em C D","f#5/2 g5/1 a5/3 | g5/2 a5/1 b5/3 | c6/2 b5/1 a5/2 g5/1 | a5/6 | b5/2 a5/1 g5/3 | a5/2 g5/1 f#5/3 | g5/2 e5/1 c5/2 e5/1 | d5/6","D G C:3 Am:3 D G D C D","rec","oboe","7.45.4","8..5.4",38,"M",plk="mand",bar=6)
def roman():
    """로마: slow C dorian. Lyre, aulos and, at the end, the legions."""
    s=T(80,64); A="c5/2 eb5/1 f5/1 | g5/3 f5/1 | f5/1 eb5/1 d5/1 bb4/1 | c5/4 | g5/2 a5/1 bb5/1 | c6/2 bb5/1 g5/1 | a5/1 g5/1 f5/1 d5/1 | c5/4"; CA="Cm Eb Bb Cm Gm Cm F:3 Bb:1 Cm"
    B="g5/1 g5/.5 g5/.5 c6/2 | bb5/1 a5/1 g5/2 | f5/1 f5/.5 f5/.5 bb5/2 | a5/1 g5/1 f5/2 | eb5/1 f5/1 g5/1 a5/1 | bb5/2 g5/2 | f5/1 eb5/1 d5/1 bb4/1 | c5/4"; CB="Cm Gm Bb F Cm Eb Bb Cm"
    s.arp("harp",0,"Cm Bb Cm",70,R4,.5,floor=48,hold=2.5); rollup(s,0,(36,43,48,55,60,63,67),70)
    t=12; s.arp("harp",t,CA,64,R4,.5,floor=48,hold=2); s.mel("oboe",t,A,84); s.bass("vc",t,CA,46,floor=36)
    t=44; cemb(s,t,A,CA,82,"cembd"); s.pads(["vntr","vatr"],t,CA,44,floor=57); s.bass("cb",t,CA,50); s.mel("clar",t,"r/4 | r/2 bb4/1 g4/1 | r/4 | r/1 eb4/1 g4/2 | r/4 | r/2 eb5/1 c5/1 | r/4 | g4/4",62)
    t=76; s.mel("horn",t,B,86,-12); s.arp("cemb",t,CB,62,R4,.5,floor=48); s.pads(["vn2","va"],t,CB,50,floor=55); s.bass("cb",t,CB,60); s.hit("kit",t,8,"5..4 5...",.5,38,34); s.timp(t,CB,44,"8...",1)
    t=108; s.crash(t,86); s.mel(["vn1",("oboe",0,-6)],t,B,94); s.mel("horn",t,"g4/4 | bb4/4 | d5/4 | c5/4 | g4/4 | g4/2 bb4/2 | d5/2 f4/2 | g4/4",78); s.pads(["tbn","tbn","va"],t,CB,60,floor=50); s.bass("cb",t,CB,74); s.bass("vcf",t,CB,70,floor=36,pat=ONE); s.arp("cembd",t,CB,78,R8,.25,floor=48,hold=.5); s.timp(t,CB,66,"8.56",1)
    t=140; s.arp("harp",t,CA,62,R8,.25,floor=48,hold=1.4); s.mel("violin",t,A,80); s.pads(["ooh","ooh","ooh"],t,CA,46,floor=57); s.bass("vc",t,CA,54,floor=36); s.roll("timp",t+28,4,36+0,20,94); s.hit("kit",t+28,1,"4444 5555 6666 7788",.25,38,56)
    for a,m,c in ((172,A,CA),(204,B,CB)): s.crash(a,106); s.mel(["tpt",("horn",-12,8),("tbn",-12,2),("vn1",12 if m is A else 0,0)],a,m,106); s.pads(["aah","aah","aah","va"],a,c,80,floor=52); s.arp("cembd",a,c,94,R8,.25,floor=48,hold=.4); s.bass("cb",a,c,88); s.bass("tuba",a,c,80,floor=33); s.bass("vcf",a,c,84,floor=36,pat=STOMP); s.timp(a,c,86,"9.67",1); s.hit("kit",a,8,"8..6 8.6. 8..6 8666",.25,38,56); s.hit("gran",a,8,"9...7...",.5,40,84)
    t=236; s.crash(t,108); s.pads(["tpt","horn","tbn","vn1","vn2"],t,"Cm C",92,floor=52); s.bass("tuba",t,"Cm C",90,floor=33); s.bass("cb",t,"Cm C",90); s.roll("timp",t,7,36,96,50); rollup(s,t+8,(36,43,48,55,60,64,67,72),84,ln=4); go(s,"realm-roman",t+12,.42,2.8)
def nordic():
    """북방: B minor, fiddle over low strings and men's voices. The harpsichord only glitters, like frost."""
    s=T(76,65); A="b4/3 c#5/1 | d5/2 c#5/1 b4/1 | a4/3 b4/1 | f#4/4 | b4/2 d5/1 e5/1 | f#5/2 e5/1 d5/1 | e5/2 c#5/1 a4/1 | b4/4"; CA="Bm Bm A F#m Bm D A Bm"
    B="f#5/3 e5/1 | d5/2 e5/2 | f#5/2 a5/1 f#5/1 | e5/4 | g5/3 f#5/1 | e5/2 d5/1 c#5/1 | d5/2 a4/1 c#5/1 | b4/4"; CB="Bm G:2 A:2 D A G Em:3 A:1 D:3 F#m:1 Bm"; lo="0 2 3 2"
    drone(s,0,4,"B",50,("cb","vc")); s.hit("gran",0,4,"7.......",.5,40,60); s.mel("horn",4,"b3/2 f#4/2 | e4/3 d4/1 | b3/4",70)
    t=16; drone(s,t,8,"B",48,("cb","vc")) ; s.mel("fid",t,A,84); s.arp("harp",t,CA,56,"0 - 2 - 3 - 2 -",.5,floor=47,hold=2)
    t=48; s.pads(["ooh","ooh","ooh"],t,CA,56,tr=0,floor=43); s.mel("cello",t,A,88,-12); s.arp("cemb",t,CA,52,"0 2 3 4 5 4 3 2",.5,floor=59,hold=1.5); s.bass("cb",t,CA,56); s.hit("gran",t,8,"7.....5.",.5,40,64)
    t=80; s.mel(["vn1",("fid",0,-6)],t,B,90); s.pads(["vn2","va","horn"],t,CB,56,floor=50); s.bass("vc",t,CB,66,floor=35); s.bass("cb",t,CB,64); s.arp("cemb",t,CB,60,R4,.5,floor=54,hold=1.2); s.timp(t,CB,58,"8..5",1)
    t=112; s.pads(["aah","aah","aah"],t,CB,66,floor=43); s.mel("rec",t,B,80); s.arp("harp",t,CB,58,R4,.5,floor=47,hold=2); s.bass("cb",t,CB,56); s.roll("timp",t+28,4,47,20,96)
    t=144; s.crash(t,104); s.mel(["vn1",("vn1f",12,-8),("horn",0,4),("tbn",-12,2)],t,A,104); s.pads(["aah","aah","aah","aah"],t,CA,86,floor=45); s.bass("cb",t,CA,88); s.bass("tuba",t,CA,78,floor=33); s.bass("vcf",t,CA,80,floor=35,pat=STOMP); s.arp("cembd",t,CA,84,R8,.25,floor=47,hold=.6); s.hit("gran",t,8,"9..67.6.",.5,40,96); s.timp(t,CA,80,"9.67",1)
    t=176; s.crash(t,104); s.mel(["vn1",("horn",-12,4),("tpt",0,-8),("fid",0,-4)],t,B,106); s.pads(["aah","aah","aah","tbn"],t,CB,86,floor=45); s.bass("cb",t,CB,88); s.bass("tuba",t,CB,80,floor=33); s.arp("cembd",t,CB,86,R8,.25,floor=47,hold=.6); s.hit("gran",t,8,"9..67.6.",.5,40,98); s.timp(t,CB,82,"9.67",1)
    t=208; drone(s,t,4,"B",56,("cb","vc")); s.mel("fid",t,"b4/3 c#5/1 | d5/2 c#5/1 a4/1 | b4/8",80); s.pads(["ooh","ooh"],t,"Bm Bm B5 B5",44,floor=47); s.arp("cemb",t+8,"Bm Bm",52,"0 2 3 4 5 6 7 8",.5,floor=47,hold=2); go(s,"realm-nordic",t+17,.52,3.4)
def easteu():
    """동유럽: D, the sharp fourth and flat second of a village dance, 112 bpm and getting louder."""
    s=T(112,66); A="d5/1 eb5/.5 f#5/.5 g5/1 f#5/1 | eb5/1 f#5/.5 eb5/.5 d5/2 | g5/1 a5/.5 bb5/.5 a5/1 g5/1 | f#5/3 d5/1 | d5/1 eb5/.5 f#5/.5 g5/1 f#5/1 | eb5/1 f#5/.5 eb5/.5 d5/2 | c5/1 eb5/1 d5/1 c5/1 | d5/4"; CA="D Eb:2 D:2 Gm D D Eb:2 D:2 Cm D"
    B="a5/1.5 bb5/.5 a5/1 g5/1 | f#5/2 a5/2 | g5/1.5 a5/.5 bb5/1 g5/1 | eb5/4 | c5/1 d5/1 eb5/1 g5/1 | f#5/1 g5/1 a5/2 | bb5/1 a5/.5 g5/.5 f#5/1 eb5/1 | d5/4"; CB="D D Gm Eb Cm D Gm:2 D:1 Eb:1 D"; oom=[(0,.6,0),(2,.6,7)]; off="- 3 - 3 - 4 - 3"
    s.arp("dulc",0,"D D D D",66,R8,.25,floor=50,hold=.5); s.bass("pizzb",8,"D D",70,pat=oom)
    def bed(t,c,v): s.bass("pizzb",t,c,v+6,pat=oom); s.arp("vaf",t,c,v-6,off,.5,floor=50,hold=.3); s.arp("dulc",t,c,v-4,R8,.25,floor=50,hold=.4)
    t=16; bed(t,CA,62); s.mel("violin",t,A,88); t=48; bed(t,CA,66); s.mel(["rec",("violin",-12,-4)],t,A,84); s.hit("kit",t,8,"7..4 6.4. 7.44 6.4.",.25,54,50)
    t=80; cemb(s,t,B,CB,84,"cembd"); s.bass("vc",t,CB,58,floor=36); s.pads(["vatr","vntr"],t,CB,44,floor=57)
    t=112; bed(t,CB,74); s.crash(t,86); s.mel(["vn1",("violin",0,-2),("clar",-12,-4)],t,B,96); s.pads(["horn","horn"],t,CB,58,floor=50); s.bass("cb",t,CB,74,pat=oom); s.hit("kit",t,8,"8..5 7.5. 8.55 7.5.",.25,54,56); s.hit("taiko",t,8,"8...6.4.8...6.6.",.25,48,76)
    t=144; ch="Gm Gm D D Cm Eb D D"; s.arp("cemb",t,ch,64,R4,.5,floor=50,hold=1); s.mel("cello",t,"g4/3 a4/1 | bb4/2 g4/2 | a4/3 g4/1 | f#4/4 | eb4/2 g4/2 | bb4/2 a4/1 g4/1 | f#4/1 g4/1 eb4/1 f#4/1 | d4/4",88); s.pads(["ooh","ooh","ooh"],t,ch,50,floor=52); s.bass("cb",t,ch,50); s.roll("timp",t+28,4,38,20,100); s.hit("kit",t+28,1,"4444 5555 6666 8899",.25,38,64)
    for a,m,c in ((176,A,CA),(208,B,CB)): bed(a,c,86); s.crash(a,104); s.mel(["vn1",("vn1f",0,-3),("shawm",0,-4),("picc",12,-20)],a,m,106); s.mel("horn",a,m,88,-12); s.pads(["tbn","tbn","aah","aah"],a,c,70,floor=50); s.bass("cb",a,c,88,pat=oom); s.bass("tuba",a,c,76,floor=33,pat=oom); s.arp("cembd",a,c,90,R8,.25,floor=50,hold=.4); s.hit("kit",a,8,"8..5 7.5. 8.55 7.5.",.25,54,58); s.hit("taiko",a,8,"9...7.5.9...7.77",.25,48,92); s.timp(a,c,82,"9.7.",1)
    t=240; s.crash(t,108); s.mel(["vn1","violin",("horn",-12,0)],t,"d5/.5 eb5/.5 f#5/.5 g5/.5 a5/1 d6/1 | d6/1",106); s.pads(["tbn","tbn","va","vn2"],t,"D D:1",90,floor=50); s.bass("cb",t,"D D:1",92,pat=[(0,.8,0),(2,.8,0)]); s.add("timp",t+4,2,38,112); go(s,"realm-easteu",t+6,.32,2)
def caucasus():
    """캅카스: B flat minor in three, a duduk line and three-part men's singing."""
    s=T(76,67,3); A="f5/2 gb5/1 | f5/1 eb5/1 db5/1 | eb5/2 c5/1 | db5/3 | f5/1 ab5/1 bb5/1 | ab5/1.5 gb5/.5 f5/1 | eb5/1 f5/.5 eb5/.5 c5/1 | bb4/3"; CA="Bbm Bbm Ab Bbm Db Db Ab Bbm"
    B="bb5/2 ab5/1 | gb5/2 f5/1 | eb5/1 f5/1 gb5/1 | f5/3 | db5/1 eb5/1 f5/1 | ab5/2 gb5/1 | f5/1 eb5/1 c5/1 | bb4/3"; CB="Bbm Gb Ebm Db Bbm Db F7 Bbm"; w=[(0,2.8,0)]; fr="7..5.."
    drone(s,0,4,"Bb",46,("cb","vc")); s.mel("bcl",3,"bb3/1.5 c4/.5 db4/1 | c4/3 | bb3/3",72)
    t=12; drone(s,t,8,"Bb",46,("cb","vc")); s.mel("bcl",t,A,84,-12); s.arp("cemb",t,CA,42,"- - 2 - 3 -",.5,floor=58,hold=2)
    t=36; s.pads(["aah","ooh","ooh"],t,CA,60,floor=45); s.mel("cor",t,A,84,-12); s.bass("cb",t,CA,52); s.hit("taiko",t,8,fr,.5,50,46)
    t=60; s.arp("cemb",t,CB,66,"0 2 3 4 3 2",.5,floor=46,hold=1); s.mel(["violin"],t,B,84); s.pads(["vatr","va"],t,CB,46,floor=53); s.bass("vc",t,CB,60,floor=34); s.hit("taiko",t,8,fr,.5,50,54)
    t=84; s.mel(["vn1",("bcl",-12,-2)],t,B,92); s.pads(["horn","va","ooh","ooh"],t,CB,60,floor=49); s.bass("vc",t,CB,70,floor=34); s.bass("cb",t,CB,66); s.arp("cemb",t,CB,70,"0 2 3 4 3 2",.5,floor=46,hold=1); s.timp(t,CB,56,"8.5",1)
    t=108; s.pads(["aah","aah","aah"],t,CA,70,floor=43); s.mel("bcl",t,"bb4/3 | r/1 ab4/1 f4/1 | eb4/3 | f4/3 | r/1 db5/1 bb4/1 | ab4/3 | c5/2 ab4/1 | bb4/3",66); s.roll("timp",t+21,3,46,20,92)
    for a,m,c in ((132,A,CA),(156,B,CB)): s.crash(a,98); s.mel(["vn1",("horn",-12,4),("cello",-12,0)],a,m,102); s.pads(["aah","aah","aah","tbn"],a,c,80,floor=46); s.bass("cb",a,c,84); s.bass("tuba",a,c,70,floor=33); s.arp("cembd",a,c,82,"0 2 3 4 5 4 3 4 5 4 3 2",.25,floor=46,hold=.6); s.timp(a,c,78,"9.6",1); s.hit("taiko",a,8,"9..6.6",.5,48,86)
    t=180; drone(s,t,4,"Bb",50,("cb","vc")); s.mel("bcl",t,"f4/2 eb4/1 | db4/1 c4/1 ab3/1 | bb3/6",74); s.pads(["ooh","ooh"],t+6,"Bb5 Bb5",44,floor=46); s.arp("cemb",t+6,"Bbm Bbm",44,"0 2 3 4 5 6",.5,floor=46,hold=2); go(s,"realm-caucasus",t+13,.55,3.6)

def desert(name,bpm,seed,A,CA,B,CB,tune,drum,tek,ney,k=0):
    s=T(bpm,seed,4,tune); q="D5 D5 D5 D5 D5 D5 D5 D5"
    def dr(t,n,v): s.hit("tabla",t,n,drum,.25,41,v); s.hit("tabla",t,n,tek,.25,60,v-16); s.hit("kit",t,n,"..3. 3.3. ..3. 3.3.",.25,54,v-30)
    s.arp("guitar",0,"D5 D5 D5 D5",66,"0 - 1 2 - 1 2 1",.25,floor=38,hold=.8); s.mel(ney,4,"a4/2 g4/.5 a4/.5 bb4/1 | a4/4",74); dr(8,2,44)
    t=16; s.mel(["guitar",("mand",12,-14)],t,A,88,-12); dr(t,8,52); s.bass("cb",t,q,46)
    t=48; s.mel(ney,t,A,84); s.arp("guitar",t,q,62,"0 - 1 2 - 1 2 1",.25,floor=38,hold=.6); dr(t,8,58); s.bass("cb",t,q,52); s.pads(["vatr","vatr"],t,q,38,floor=50); s.mel("cemb",t,"r/3 a5/.25 bb5/.25 a5/.25 g5/.25 | r/4 | r/3 d6/.25 c6/.25 bb5/.25 a5/.25 | r/2 a5/.5 g5/.5 f#5/.5 g5/.5 | r/4 | r/3 bb5/.25 a5/.25 g5/.25 f5/.25 | r/4 | r/2 d6/.5 c6/.5 bb5/.5 a5/.5".replace("f#5","f#5" if not k else "f5").replace("f5/.25","f#5/.25" if not k else "f5/.25"),58)
    t=80; s.mel(["vn1",("cello",-12,0)],t,B,90); s.pads(["va","vc"],t,CB,52,floor=43); s.bass("cb",t,CB,64); dr(t,8,66); s.arp("cemb",t,CB,60,"0 1 2 3 2 1 2 1",.25,floor=50,hold=.4)
    t=112; s.mel("cor",t,B,84,-12); s.arp("harp",t,q,56,"0 1 2 3 4 3 2 1",.25,floor=38,hold=1.4); s.bass("vc",t,q,50,floor=38); s.mel(ney,t+16,"a5/4 | r/2 g5/1 f5/1 | r/2 e5/2 | d5/4".replace("f5","f#5" if not k else "f5").replace("e5","eb5" if not k else "e5"),62); s.roll("tabla",t+28,4,46,30,96)
    for a,m,c in ((144,A,CA),(176,B,CB)): s.crash(a,94); s.mel(["vn1",("vn1f",0,-4),("shawm",0,-6),("guitar",-12,0)],a,m,102); s.mel("horn",a,m,84,-12); s.bass("vcf",a,c,84,floor=36,pat=[(0,.9,0),(1.5,.4,0),(2,.9,7),(3.5,.4,7)]); s.bass("cb",a,c,82); s.pads(["tbn","ooh","ooh"],a,c,60,floor=48); s.arp("cembd",a,c,82,"0 1 2 3 4 3 2 1",.25,floor=50,hold=.4); dr(a,8,86); s.hit("taiko",a,8,"9.....6.8...6...",.25,45,80)
    t=208; dr(t,2,48); s.mel(["guitar",("mand",12,-14)],t,"d5/.5 c5/.5 d5/1 a4/2 | d4/4",80); s.mel(ney,t+4,"d5/4",60); s.bass("cb",t,"D5 D5 D5",50); go(s,name,t+11,.46,3)
def mideast(): desert("realm-mideast",92,68,"a5/1.5 bb5/.25 a5/.25 g5/.5 f#5/.5 g5/1 | a5/3 g5/1 | f#5/1 g5/.5 f#5/.5 eb5/1 f#5/1 | d5/4 | d5/1 eb5/.5 f#5/.5 g5/1 a5/1 | bb5/1.5 a5/.5 g5/2 | f#5/.5 g5/.5 f#5/.5 eb5/.5 d5/.5 eb5/.5 c5/1 | d5/4","D D D D D Gm D:2 Cm:2 D","d6/1.5 c6/.5 bb5/1 a5/1 | bb5/1 a5/.5 g5/.5 a5/2 | g5/1 a5/.5 g5/.5 f#5/1 g5/1 | a5/4 | bb5/1 a5/1 g5/1 bb5/1 | a5/1 g5/.5 f#5/.5 g5/2 | f#5/.5 eb5/.5 f#5/.5 g5/.5 f#5/1 eb5/1 | d5/4","Gm D Gm:2 D:2 D Gm Cm? D Eb D".replace("Cm?","Gm").replace("Gm Gm D Eb D","Gm Gm D:3 Eb:1 D").replace("D Gm:2","D Gm:2"),{},"9.......8.......","....7..6....7.6.","shaku")
def bayati(): desert("realm-bayati",84,69,"d5/1 e5/.5 f5/.5 g5/2 | f5/.5 g5/.5 f5/.5 e5/.5 d5/2 | c5/1 d5/.5 e5/.5 f5/1 e5/1 | d5/4 | g5/1 a5/.5 bb5/.5 a5/2 | g5/.5 a5/.5 g5/.5 f5/.5 g5/2 | f5/1 g5/.5 f5/.5 e5/1 c5/1 | d5/4","D5 D5 F D5 Gm:2 D5:2 Gm C5 D5","a5/2 g5/.5 a5/.5 bb5/1 | a5/4 | c6/1 bb5/.5 a5/.5 g5/1 a5/1 | bb5/1 a5/1 g5/2 | f5/.5 g5/.5 a5/.5 g5/.5 f5/1 g5/1 | a5/1 g5/1 f5/1 e5/1 | f5/.5 e5/.5 d5/.5 c5/.5 d5/1 e5/1 | d5/4","D5 D5 F Gm F Dm C5 D5",{4:-50},"9.....7.8.......","..6...6...7.6.6.","flute",1)
def steppe():
    """초원: B pentatonic at a canter. Horse-head fiddle, open fifths, no walls anywhere."""
    s=T(112,70); A="b4/1 b4/.5 d5/.5 e5/1 f#5/1 | a5/2 f#5/2 | e5/1 f#5/.5 e5/.5 d5/1 b4/1 | d5/4 | b4/1 b4/.5 d5/.5 e5/1 f#5/1 | b5/2 a5/1 f#5/1 | e5/.5 f#5/.5 e5/.5 d5/.5 a4/1 d5/1 | b4/4"; CA="Bm D Em:2 Bm:2 D Bm Bm A:2 D:2 Bm"
    B="f#5/3 a5/1 | b5/4 | a5/1.5 b5/.5 a5/1 f#5/1 | e5/4 | d6/2 b5/1 a5/1 | b5/1.5 a5/.5 f#5/2 | e5/1 d5/.5 e5/.5 f#5/1 d5/1 | b4/4"; CB="D G D A G Bm Em:2 D:2 Bm"; gal="8.67 8.67 8.67 8.67"; gl=[(0,.4,0),(.5,.2,0),(.75,.2,7),(1,.4,0),(1.5,.2,0),(1.75,.2,7),(2,.4,0),(2.5,.2,0),(2.75,.2,7),(3,.4,0),(3.5,.2,0),(3.75,.2,7)]
    drone(s,0,4,"B",56,("cb","ooh")); s.hit("wood",4,3,gal,.25,64,34); s.mel("cello",4,"b3/3 a3/1 | f#3/2 a3/2 | b3/4",84)
    def bed(t,c,v): s.bass("vcf",t,c,v,floor=35,pat=gl); s.hit("taiko",t,8,gal,.25,45,v-12); s.hit("wood",t,8,gal,.25,64,v-36)
    t=16; bed(t,CA,58); s.mel("fid",t,A,86); t=48; bed(t,CA,62); s.mel(["shaku",("fid",-12,-4)],t,A,84,0); s.arp("koto",t,CA,58,"0 - 2 - 3 - 2 -",.5,floor=47,hold=1)
    t=80; s.mel("cello",t,B,92,-12); s.arp("koto",t,CB,62,R4,.5,floor=47,hold=1.4); s.arp("cemb",t,CB,46,"- 3 - 4 - 3 - 2",.5,floor=54,hold=.7); s.pads(["vntr","vatr"],t,CB,42,floor=57); s.bass("cb",t,CB,56)
    t=112; bed(t,CB,72); s.crash(t,84); s.mel(["vn1",("fid",0,-4)],t,B,96); s.pads(["horn","horn","va"],t,CB,60,floor=47); s.bass("cb",t,CB,74); s.mel("horn",t,"r/4 | r/2 d4/1 g4/1 | r/4 | r/2 a4/1 c#5/1 | r/4 | r/2 f#4/1 a4/1 | r/4 | b4/4",74)
    t=144; drone(s,t,8,"B",54,("cb","ooh")); s.mel("shaku",t,"f#5/3 e5/.5 f#5/.5 | b5/4 | a5/2 f#5/1 e5/1 | f#5/4 | r/1 d5/1 e5/1 f#5/1 | e5/2 d5/2 | a4/2 d5/2 | b4/4",78); s.arp("koto",t,"Bm D A Bm D Em A Bm",50,"0 2 3 5 4 3",.667,floor=47,hold=2.5); s.roll("taiko",t+24,8,45,24,110)
    for a,m,c in ((176,A,CA),(208,B,CB)): bed(a,c,92); s.crash(a,106); s.mel(["vn1",("vn1f",12,-8),("horn",-12,8),("tpt",0,-6)],a,m,106); s.pads(["aah","aah","aah","tbn"],a,c,80,floor=47); s.bass("cb",a,c,88); s.bass("tuba",a,c,78,floor=33); s.timp(a,c,84,"9.77",1)
    t=240; s.crash(t,98); drone(s,t,3,"B",70,("cb","ooh")); s.mel(["horn",("fid",12,-6)],t,"f#4/1 a4/1 b4/2 | b4/6",92); s.hit("wood",t,3,"6.45 5.34 4.23 3.2.",.25,64,30); go(s,"realm-steppe",t+13,.46,3.2)
def eastasia():
    """동아시아: D pentatonic. Zither, bamboo flute, one cello; the harpsichord doubles the zither very quietly."""
    s=T(72,71); A="a5/2 b5/1 a5/1 | f#5/3 e5/1 | d5/1 e5/1 f#5/1 a5/1 | e5/4 | b5/2 d6/1 b5/1 | a5/3 f#5/1 | e5/1 f#5/.5 e5/.5 d5/1 b4/1 | d5/4"; CA="D Bm D A G D Em:2 G:2 D"
    B="d6/2 e6/1 d6/1 | b5/3 a5/1 | f#5/1 a5/1 b5/2 | a5/4 | b5/1 a5/1 f#5/1 e5/1 | f#5/2 a5/2 | e5/1 d5/.5 e5/.5 b4/1 e5/1 | d5/4"; CB="Bm G Bm D G:2 D:2 D A:2 Em:2 D"; z="0 - 2 3 - 4 3 2"
    s.arp("koto",0,"D D Bm A",74,"0 2 3 4 5 - - -",.25,floor=50,hold=3); s.mel("koto",2,"d6/.5 b5/.5 a5/1 | r/2 f#5/.5 e5/.5 d5/1",66); s.add("tub",0,6,50,40)
    t=16; s.arp("koto",t,CA,60,z,.5,floor=50,hold=2); s.mel("shaku",t,A,82); s.bass("cb",t,CA,38)
    t=48; s.mel(["koto",("cemb",0,-18)],t,A,88); s.arp("harp",t,CA,46,"0 - 2 - 3 - 2 -",.5,floor=43,hold=2); s.mel("cello",t,"f#4/4 | d4/4 | a3/2 d4/2 | c#4/4 | d4/4 | f#4/4 | g4/2 e4/2 | f#4/4",68); s.pads(["vntr","vatr"],t,CA,36,floor=62)
    t=80; s.mel(["violin",("shaku",0,-8)],t,B,84); s.arp("koto",t,CB,62,z,.5,floor=50,hold=2); s.arp("cemb",t,CB,40,"- - 5 - - - 4 -",.5,floor=50,hold=2); s.pads(["vn2","va"],t,CB,46,floor=55); s.bass("vc",t,CB,56,floor=38); s.hit("taiko",t,8,"7.....4.5.......",.25,48,50)
    t=112; s.mel("cello",t,B,90,-12); s.arp("koto",t,CB,56,"0 2 3 4 5 4 3 2",.25,floor=50,hold=1); s.pads(["ooh","ooh","ooh"],t,CB,46,floor=57); s.bass("cb",t,CB,50); s.mel("glock",t,"r/2 f#6/1 b6/1 | r/4 | r/4 | r/2 a6/1 f#6/1 | r/4 | r/4 | r/4 | d6/4",36); s.roll("taiko",t+28,4,46,16,80)
    t=144; s.crash(t,86); s.mel(["vn1",("flute",0,-6),("vn2",-12,0)],t,A,98); s.pads(["horn","horn","va","ooh"],t,CA,64,floor=52); s.bass("cb",t,CA,74); s.bass("vc",t,CA,70,floor=38); s.arp("koto",t,CA,76,R8,.25,floor=50,hold=.8); s.hit("taiko",t,8,"9.....6.7...5.6.",.25,46,80); s.timp(t,CA,62,"8..5",1)
    t=176; s.crash(t,86); s.mel(["vn1",("shaku",0,0),("horn",-12,0)],t,B,98); s.pads(["aah","aah","va"],t,CB,62,floor=52); s.bass("cb",t,CB,74); s.bass("vc",t,CB,68,floor=38); s.arp("koto",t,CB,76,R8,.25,floor=50,hold=.8); s.hit("taiko",t,8,"9.....6.7...5.6.",.25,46,80)
    t=208; s.arp("koto",t,"D G D",58,"0 2 3 4 5 6 7 8",.5,floor=50,hold=3); s.mel("shaku",t,"a5/2 b5/1 a5/1 | e5/2 f#5/1 e5/1 | d5/5",74); s.add("tub",t+8,6,50,38); go(s,"realm-eastasia",t+14,.55,3.6)
def seasia():
    """동남아시아: five notes set evenly apart, as in a gamelan. Gongs mark the cycle, the top bells fill it."""
    s=T(88,72,4,{2:40,5:-20,7:20,10:-40}); A="g5/1 bb5/1 g5/1 f5/1 | d5/2 f5/2 | g5/1 f5/1 d5/1 c5/1 | d5/4 | f5/1 g5/1 bb5/1 c6/1 | bb5/2 g5/2 | f5/1 d5/1 f5/1 d5/1 | c5/4"; B="c6/2 bb5/1 g5/1 | bb5/1 c6/1 d6/2 | c6/1 bb5/1 g5/1 f5/1 | g5/4 | d5/1 f5/1 g5/1 bb5/1 | g5/2 f5/2 | d5/1 c5/1 d5/1 f5/1 | c5/4"; five=(60,62,65,67,70)
    def lock(t,bars,v,o=12,who=("vibe","kal")):
        a="0.2.1.0.3.2.1.2."; b=".3.4.3.2.4.3.2.4"
        for k in range(bars):
            for i in range(16):
                for g,w,d in ((a[i],who[0],0),(b[i],who[1],-4)):
                    if g!=".": s.add(w,t+k*4+i*.25,.6,five[(int(g)+(k%4==3))%5]+o,v+d+(6 if i%8==0 else 0))
    def gong(t,bars,v): 
        for k in range(bars): s.add("tub",t+k*4,5,36+(0 if k%2==0 else 7)+12,v-(14 if k%2 else 0)); s.add("bell",t+k*4+2,3,60,v-26)
        s.hit("tabla",t,bars,"7..5.45.6.4.5.54",.25,50,v)
    gong(0,4,60); s.mel("vibe",0,"c5/2 d5/2 | f5/2 g5/2 | bb5/2 g5/2 | f5/2 d5/2",66); lock(8,2,46)
    t=16; gong(t,8,60); lock(t,8,46); s.mel("pan",t,A,86); t=48; gong(t,8,64); lock(t,8,52,12,("glock","kal")); s.mel(["mar",("vibe",0,-6)],t,A,88); s.bass("cb",t,"C5 C5 G5 G5 F5 C5 G5 C5",46)
    t=80; gong(t,8,58); s.mel("fid",t,B,78); lock(t,8,42,12,("kal","mar")); s.pads(["vatr","vatr"],t,"C5 C5 C5 C5 G5 G5 G5 C5",36,floor=48)
    t=112; s.mel("flute",t,B,82); s.arp("harp",t,"C5 C5 C5 C5 G5 G5 G5 C5",56,"0 1 2 3 2 1",.5,floor=48,hold=2); s.add("tub",t,8,48,50); s.add("tub",t+16,8,55,48); s.pads(["ooh","ooh"],t,"C5 C5 C5 C5 G5 G5 G5 C5",44,floor=55); s.roll("tabla",t+28,4,50,20,84)
    for a,m in ((144,A),(176,B)): gong(a,8,82); lock(a,8,66,24,("glock","vibe")); lock(a,8,62,12,("mar","kal")); s.mel(["vn1",("pan",0,0),("vibe",0,-10)],a,m,98); s.mel("horn",a,m,80,-12); s.bass("cb",a,"C5 C5 G5 G5 F5 C5 G5 C5",74); s.hit("taiko",a,8,"9.....5.7...5...",.25,45,76); s.crash(a,82)
    t=208; gong(t,2,56); lock(t,2,44); s.mel("vibe",t,"g5/1 f5/1 d5/1 f5/1 | c5/4",66); s.add("tub",t+8,8,48,70); s.mel("pan",t+8,"c5/4",56); go(s,"realm-seasia",t+15,.55,3.6)
def raga(name,bpm,seed,A,B,CA,CB,k):
    """tanpura all the way through; the orchestra may only widen it"""
    s=T(bpm,seed); q="C5 C5 C5 C5 C5 C5 C5 C5"
    def tan(t,bars,v):
        for b in range(bars*2): [s.add("sitar",t+b*2+i*.5,2.6,p,v-(8 if i in(1,2) else 0)) for i,p in enumerate((43,48,48,36))]
    def tab(t,n,v): s.hit("tabla",t,n,"9..6..8.9.6.....",.25,40,v); s.hit("tabla",t,n,"..6.66..7..666.6",.25,64,v-14)
    tan(0,4,52); s.mel("flute",4,"g5/3 f5/1 | e5/2 g5/2 | c5/4".replace("e5","e5" if not k else "eb5"),76)
    t=16; tan(t,8,46); s.mel("flute",t,A,86); s.bass("vc",t,q,38,floor=36)
    t=48; tan(t,8,46); s.mel("sitar",t,A,92); tab(t,8,60); s.bass("cb",t,q,44); s.pads(["vatr","vntr"],t,q,36,floor=55)
    t=80; tan(t,8,44); s.mel(["violin",("cello",-12,-2)],t,B,88); tab(t,8,64); s.bass("cb",t,CB,56); s.pads(["va","vn2"],t,CB,46,floor=53)
    t=112; tan(t,8,46); s.mel("sitar",t,"c5/.5 g4/.5 c5/.5 e5/.5 g5/1 e5/1 | f5/.5 g5/.5 f5/.5 e5/.5 g5/2 | c6/1 g5/.5 e5/.5 f5/1 g5/1 | e5/4 | g5/.25 f5/.25 e5/.25 f5/.25 g5/1 c6/2 | g5/.25 f5/.25 e5/.25 c5/.25 e5/1 g5/2 | f5/.5 e5/.5 c5/.5 e5/.5 g4/1 e5/1 | c5/4".replace("e5","eb5" if k else "e5"),88); s.mel("tabla",t+16,"c3/.5 c4/.25 c4/.25 c3/.5 c4/.5 c4/.25 c4/.25 c4/.5 c3/1 | c3/.25 c3/.25 c4/.5 c3/.5 c4/.5 c4/.25 c4/.25 c4/.25 c4/.25 c3/1 | c3/.5 c4/.5 c3/.5 c4/.5 c3/.25 c4/.25 c4/.25 c4/.25 c3/.25 c4/.25 c4/.25 c4/.25 | c3/.25 c4/.25 c4/.25 c4/.25 c3/.25 c4/.25 c4/.25 c4/.25 c3/.5 c3/.5 c3/1",74); s.pads(["ooh","ooh"],t,q,40,floor=55)
    for a,m,c in ((144,A,CA),(176,B,CB)): tan(a,8,64); tab(a,8,88); s.crash(a,86); s.mel(["vn1",("vn1f",12,-10),("flute",12,-8),("sitar",0,0)],a,m,100); s.mel("horn",a,m,82,-12); s.pads(["aah","aah","va"],a,c,62,floor=52); s.bass("cb",a,c,80); s.bass("vcf",a,c,74,floor=36,pat=[(0,.9,0),(1.5,.4,0),(2,.9,7),(3.5,.4,0)]); s.hit("taiko",a,8,"9.....6.8...6...",.25,43,82)
    t=208; tan(t,3,46); s.mel("flute",t,"g5/1 f5/1 e5/1 g5/1 | c5/5".replace("e5","eb5" if k else "e5"),74); s.bass("cb",t,"C5 C5 C5",44); go(s,name,t+12,.52,3.4)
def southasia(): raga("realm-southasia",88,73,"g5/2 ab5/1 g5/1 | f5/1 e5/1 f5/1 g5/1 | e5/2 db5/1 e5/1 | c5/4 | c5/1 db5/1 e5/1 f5/1 | g5/1 ab5/1 b5/1 c6/1 | b5/.5 ab5/.5 g5/.5 f5/.5 e5/1 db5/1 | c5/4","c6/3 b5/1 | c6/2 db6/1 c6/1 | b5/1 ab5/1 g5/2 | ab5/1 g5/1 f5/1 e5/1 | f5/1 g5/.5 ab5/.5 g5/1 f5/1 | e5/2 g5/2 | f5/.5 e5/.5 f5/1 e5/1 db5/1 | c5/4","C5 C5 C5 C5 C C C5 C5","C5 C5 C5 Fm Fm C C5 C5",0)
def kafi(): raga("realm-kafi",92,74,"eb5/1 f5/1 g5/2 | a5/1 g5/.5 f5/.5 g5/2 | bb5/1 a5/1 g5/1 f5/1 | g5/4 | f5/1 g5/.5 f5/.5 eb5/1 d5/1 | eb5/1 f5/1 g5/1 eb5/1 | d5/1 eb5/.5 d5/.5 bb4/1 d5/1 | c5/4","g5/1 a5/1 bb5/1 c6/1 | d6/2 c6/2 | eb6/1 d6/1 c6/1 bb5/1 | c6/4 | bb5/1 c6/.5 bb5/.5 a5/1 g5/1 | a5/1 bb5/1 g5/2 | f5/.5 g5/.5 f5/.5 eb5/.5 d5/1 eb5/1 | c5/4","Cm Cm Gm Cm Bb Cm Gm Cm","Cm Gm Cm F Gm Gm Bb Cm",1)
def africa():
    """아프리카: C pentatonic in twelve. Three against two from the first bar to the last."""
    s=T(372,75,12); A="g5/3 a5/2 g5/1 e5/3 g5/3 | a5/2 c6/1 a5/3 g5/6 | e5/3 g5/2 e5/1 d5/3 e5/3 | d5/6 r/6 | g5/3 a5/2 c6/1 d6/3 c6/3 | a5/2 g5/1 a5/3 e5/6 | g5/2 e5/1 d5/2 e5/1 c5/3 d5/3 | c5/9 r/3"; CA="C F:6 C:6 C:6 G:6 G C F:6 C:6 G:6 C:6 C"
    B="c5/3 e5/3 g5/6 | r/6 g5/3 a5/3 | c6/6 a5/3 g5/3 | a5/9 r/3 | c6/3 d6/3 c6/6 | r/6 a5/3 g5/3 | e5/3 g5/3 d5/3 e5/3 | c5/9 r/3"; CB="C C F:6 C:6 F F:6 C:6 Am:6 C:6 C:6 G:6 C"
    def groove(t,bars,v,ch):
        s.arp("mar",t,ch,v,"0 2 3 1 3 2 0 3 4 1 3 2",1,floor=48,hold=.9); s.arp("kal",t,ch,v-10,"4 - 3 - 5 - 4 - 6 - 5 -",1,floor=55,hold=1.5); s.hit("tabla",t,bars,"9..5.58..5.6",1,43,v+4); s.hit("tabla",t,bars,"..6.6...6.6.",1,58,v-8); s.hit("agogo",t,bars,"6.5.56.5.5.5",1,50,v-26); s.hit("kit",t,bars,"3.33.33.33.3",1,54,v-30)
    s.arp("mar",0,"C C",60,"0 2 3 1 3 2 0 3 4 1 3 2",1,floor=48,hold=.9); s.arp("kal",12,"C",54,"4 - 3 - 5 - 4 - 6 - 5 -",1,floor=55,hold=1.5); groove(24,2,58,"C C")
    t=48; groove(t,8,58,CA); s.mel("pan",t,A,86); s.bass("pizzb",t,CA,66,pat=[(0,2,0),(4,1.5,7),(6,2,0),(10,1.5,7)])
    t=144; groove(t,8,62,CB); s.mel(["horn"],t,B,84,-12); s.pads(["ooh","ooh","ooh"],t,CB,50,floor=55); s.bass("cb",t,CB,60)
    t=240; s.arp("harp",t,CA,60,"0 2 3 4 3 2",1,floor=48,hold=3); s.mel("flute",t,A,80); s.bass("vc",t,CA,54,floor=36); s.pads(["vntr","vatr"],t,CA,40,floor=57); s.hit("tabla",t,8,"7.....5..4..",1,43,44); s.roll("tabla",t+84,12,50,30,96,6)
    for a,m,c in ((336,A,CA),(432,B,CB)): groove(a,8,82,c); s.crash(a,96); s.mel(["vn1",("vn1f",0,-4),("pan",0,-2),("mar",0,2)],a,m,102); s.mel("horn",a,m,88,-12); s.pads(["aah","aah","aah","tbn"],a,c,74,floor=50); s.bass("cb",a,c,84,pat=[(0,2.5,0),(4,1.5,7),(6,2.5,0),(10,1.5,7)]); s.hit("taiko",a,8,"9..6..8..6.7",1,43,90)
    t=528; groove(t,2,58,"C C"); s.mel("pan",t,"g5/3 a5/2 g5/1 e5/3 d5/3 | c5/12",72); s.add("mar",t+24,4,48,84); s.add("tabla",t+24,2,43,90); go(s,"realm-africa",t+28,.4,2.4)
def meso():
    """중앙아메리카: C, five notes, clay flutes and slit drums."""
    s=T(96,76); A="c5/1 eb5/.5 f5/.5 g5/2 | bb5/1 g5/1 f5/1 eb5/1 | f5/1.5 g5/.5 f5/2 | eb5/4 | g5/1 bb5/.5 c6/.5 bb5/2 | g5/1 f5/1 g5/1 bb5/1 | g5/.5 f5/.5 eb5/.5 f5/.5 eb5/1 bb4/1 | c5/4"; CA="Cm Eb Bb Eb Eb Cm Eb Cm"
    B="g5/3 f5/.5 g5/.5 | c6/2 bb5/2 | g5/1 bb5/1 g5/1 f5/1 | g5/4 | eb5/1 f5/1 g5/2 | f5/1 eb5/1 bb4/2 | c5/1 eb5/1 f5/1 eb5/1 | c5/4"; CB="Cm Cm Eb Cm Eb Bb Cm Cm"; sl="8..6 .6.. 8.6. 5.66"
    def dr(t,n,v): s.hit("taiko",t,n,"9.....6.8..6....",.25,42,v); s.hit("wood",t,n,sl,.25,55,v-22); s.hit("wood",t,n,"..5. 5..5 ..5. .5..",.25,62,v-28); s.hit("kit",t,n,"3.3.3.3.",.5,54,v-34)
    dr(0,4,58); s.mel("ocar",6,"g4/1 bb4/1 | c5/4",76)
    t=16; dr(t,8,58); s.mel("ocar",t,A,84); s.arp("mar",t,CA,60,"0 - 2 1 - 2 0 -",.25,floor=48,hold=.5)
    t=48; dr(t,8,64); s.mel(["pan",("ocar",-12,-6)],t,A,86); s.arp("mar",t,CA,64,"0 2 3 1 3 2 0 3",.25,floor=48,hold=.5); s.bass("pizzb",t,CA,68,pat=ONE); s.bass("cb",t,CA,50)
    t=80; s.mel("pan",t,B,80); s.arp("harp",t,CB,58,R4,.5,floor=48,hold=2); s.pads(["ooh","ooh","ooh"],t,CB,50,floor=51); s.bass("vc",t,CB,56,floor=36); s.hit("taiko",t,8,"7.......4.......",.25,42,50)
    t=112; dr(t,8,72); s.mel(["cello",("bsn",-12,0)],t,B,90,-12); s.arp("vaf",t,CB,58,"0 1 2 1 0 1 2 1",.25,floor=48,hold=.2); s.bass("cb",t,CB,68,pat=STOMP); s.roll("taiko",t+28,4,42,30,110)
    for a,m,c in ((144,A,CA),(176,B,CB)): dr(a,8,92); s.crash(a,98); s.mel(["vn1",("pan",0,0),("tpt",0,-8)],a,m,102); s.mel(["horn"],a,m,94,-12); s.pads(["aah","aah","aah","tbn"],a,c,78,floor=48); s.bass("cb",a,c,86,pat=STOMP); s.bass("tuba",a,c,76,floor=33); s.arp("mar",a,c,84,"0 2 3 1 3 2 0 3",.25,floor=48,hold=.5); s.timp(a,c,82,"9.67",1)
    t=208; dr(t,2,54); s.mel("ocar",t,"g5/.5 f5/.5 eb5/.5 f5/.5 eb5/1 bb4/1 | c5/5",74); s.add("gran",t+8,4,40,80); go(s,"realm-meso",t+12,.5,3)
def andes():
    """안데스: D, panpipes over a small guitar, thin air and a big sky."""
    s=T(100,77); A="a5/.5 c6/.5 d6/1 c6/.5 a5/.5 g5/1 | a5/1 g5/.5 f5/.5 d5/2 | f5/.5 g5/.5 a5/1 c6/.5 a5/.5 g5/1 | a5/4 | d6/1 c6/.5 a5/.5 c6/1 a5/1 | g5/1 a5/.5 g5/.5 f5/2 | f5/.5 d5/.5 f5/.5 g5/.5 f5/1 c5/1 | d5/4"; CA="Dm Dm F Dm Dm C:2 F:2 F:3 C:1 Dm"
    B="d5/.5 f5/.5 a5/1 a5/.5 g5/.5 a5/1 | c6/1 a5/.5 g5/.5 f5/2 | g5/.5 a5/.5 c6/1 c6/.5 a5/.5 g5/1 | a5/4 | c6/.5 d6/.5 f6/1 d6/.5 c6/.5 a5/1 | c6/1 a5/.5 g5/.5 a5/2 | g5/.5 f5/.5 g5/.5 a5/.5 f5/1 c5/1 | d5/4"; CB="Dm F C F F F C:2 F:2 Dm"; hu="0 2 3 2 3 4 3 2"
    def bed(t,c,v): s.arp("uke",t,c,v,hu,.25,floor=57,hold=.4); s.arp("steel",t,c,v-6,"0 - 2 3 0 - 3 2",.5,floor=45,hold=.8); s.hit("gran",t,8,"8..5.6..",.5,40,v+6); s.hit("kit",t,8,"3.43 3.43",.5,54,v-24)
    s.arp("harp",0,"Dm C F Dm",68,"0 2 3 4 5 4 3 2",.5,floor=50,hold=2); s.mel("pan",4,"d5/1 c5/.5 a4/.5 c5/2 | a4/4",70)
    t=16; s.arp("harp",t,CA,62,R4,.5,floor=50,hold=1.6); s.mel("pan",t,A,86); s.bass("vc",t,CA,44,floor=36); t=48; bed(t,CA,60); s.mel(["rec",("pan",-12,-2)],t,A,84); s.bass("pizzb",t,CA,68,pat=HALF)
    t=80; bed(t,CB,64); s.mel(["pan",("flute",0,-6)],t,B,90); s.bass("pizzb",t,CB,70,pat=HALF); s.pads(["vatr","vntr"],t,CB,42,floor=57)
    t=112; ch="Bb F C Dm Bb F Am Dm"; s.pads(["vn2","va","ooh","ooh"],t,ch,52,floor=55); s.arp("harp",t,ch,60,R8,.25,floor=50,hold=1); s.mel("cello",t,"d4/2 f4/2 | a4/3 g4/1 | e4/2 g4/2 | f4/4 | f4/2 bb4/2 | c5/3 a4/1 | c5/2 e4/2 | d4/4",86); s.bass("cb",t,ch,54); s.roll("timp",t+28,4,38,20,92)
    for a,m,c in ((144,A,CA),(176,B,CB)): bed(a,c,80); s.crash(a,94); s.mel(["vn1",("pan",0,2),("vn1f",0,-6)],a,m,102); s.mel("horn",a,m,86,-12); s.pads(["aah","aah","tbn","va"],a,c,68,floor=52); s.bass("cb",a,c,82,pat=HALF); s.timp(a,c,72,"9.5.",1)
    t=208; s.arp("harp",t,"C:2 F:2 Dm",62,"0 2 3 4 5 6 7 8",.5,floor=50,hold=2.5); s.mel("pan",t,"g5/.5 f5/.5 g5/.5 a5/.5 f5/1 c5/1 | d5/5",74); go(s,"realm-andes",t+11,.52,3)

def war(name,bpm,seed,A,CA,B,CB,drv,drums,lead,hero,extra=None,tune=None,root=38):
    """battle form: alarm, charge, answer, a held breath, everything"""
    s=T(bpm,seed,4,tune); r=CA.split()[0].split(":")[0]; dq=[(k*.5,.35,0) for k in range(8)]
    s.crash(0,92); s.roll("timp",0,4,root,90,40); drv(s,0," ".join([r]*4),62); drums(s,0,4,62); s.mel(["horn",("tbn",-12,-2)],8,A.split("|")[0]+" | "+A.split("|")[1],90,-12 if note(A.split("/")[0])>66 else 0)
    t=16; s.crash(t,96); drv(s,t,CA,74); drums(s,t,8,74); s.mel(lead,t,A,94); s.bass("vcf",t,CA,80,floor=36,pat=dq); s.bass("cb",t,CA,76)
    t=48; s.crash(t,100); drv(s,t,CB,78); drums(s,t,8,80); s.mel(hero,t,B,98); s.bass("vcf",t,CB,84,floor=36,pat=dq); s.bass("cb",t,CB,80); s.pads(["tbn","tbn","horn"],t,CB,62,floor=50)
    t=80; s.crash(t,102); drv(s,t,CA,86); drums(s,t,8,88); s.mel(hero+[("horn",-12,4)],t,A,102); s.bass("vcf",t,CA,88,floor=36,pat=dq); s.bass("cb",t,CA,86); s.bass("tuba",t,CA,78,floor=33); s.pads(["aah","aah","tbn"],t,CA,72,floor=50); s.timp(t,CA,86,"9.67",1)
    t=112; s.pads(["vatr","vntr","vatr"],t,CB,56,floor=52); s.mel("cello",t,B,88,-12); s.bass("cb",t,CB,58); drums(s,t,8,46); s.hit("kit",t+24,2,"3333 4444 5555 6666",.25,38,56); s.roll("timp",t+24,8,root,24,112); s.swell(["vatr","vntr"],t+16,t+32,60,127)
    if extra: extra(s,t,CB)
    for a,m,c,x in ((144,A,CA,0),(176,B,CB,2)): s.crash(a,112); drv(s,a,c,94); drums(s,a,8,98); s.mel(hero+[("horn",-12,8),("tbn",-12,2),("vn1f",12 if m is A else 0,-6)],a,m,108+x//2); s.pads(["aah","aah","aah","tbn"],a,c,84,floor=50); s.bass("vcf",a,c,94,floor=36,pat=dq); s.bass("cb",a,c,92); s.bass("tuba",a,c,86,floor=33); s.timp(a,c,94,"9.78",1)
    t=208; s.crash(t,114); s.pads(["vn1","vn2","va","tbn","horn"],t,r+" "+r+":2",98,floor=50); s.bass("cb",t,r+" "+r+":2",98); s.bass("tuba",t,r+" "+r+":2",92,floor=33); s.roll("timp",t,5,root,108,60); drums(s,t,1,90); s.add("gran",t+4,3,40,118); go(s,name,t+7,.34,2.2)
def kitd(sn,tk): 
    return lambda s,t,n,v: (s.hit("kit",t,n,sn,.25,38,v-34),s.hit("taiko",t,n,tk,.25,45,v))
def war_europe(): war("realm-war-europe",144,81,"d5/1 a5/1.5 g5/.5 f5/1 | e5/1 f5/1 g5/2 | f5/1 d5/1 bb4/1 d5/1 | c5/3 a4/1 | d5/1 a5/1.5 bb5/.5 a5/1 | g5/1 a5/1 bb5/1 c6/1 | a5/1 f5/1 e5/1 c#5/1 | d5/4","Dm C Bb F Dm Gm Dm:2 A:2 Dm","f5/2 g5/1 a5/1 | c6/2 a5/2 | bb5/1.5 a5/.5 g5/1 f5/1 | a5/4 | d6/2 c6/1 bb5/1 | a5/1 g5/1 f5/1 d5/1 | e5/1 g5/1 a5/1 c#5/1 | d5/4","Dm F Gm Dm Bb Dm A7 Dm",lambda s,t,c,v:(s.arp("cembd",t,c,v+4,R8,.25,floor=50,hold=.35),s.arp("cemb",t,c,v-6,HI,.25,floor=50,hold=.35)),kitd("8.66 8.6. 8.66 8.66","9..6..6.8...6.6."),["shawm",("vn1",0,-2),("rec",0,-4)],["vn1",("tpt",0,-4),("shawm",0,-8)],lambda s,t,c:s.arp("cembd",t,c,72,R8,.25,floor=50,hold=.6))
def war_north(): war("realm-war-north",138,82,"e4/1.5 e4/.5 g4/1 a4/1 | b4/2 a4/1 g4/1 | a4/1.5 a4/.5 f#4/1 d4/1 | e4/4 | e4/1.5 g4/.5 b4/1 d5/1 | c5/2 b4/1 a4/1 | b4/1 g4/1 f#4/1 d#4/1 | e4/4","Em Em D Em Em Am Em:2 B:2 Em","b5/2 g5/1 e5/1 | a5/2 f#5/2 | g5/1 a5/1 b5/1 g5/1 | f#5/4 | e5/2 g5/1 b5/1 | c6/2 b5/1 a5/1 | g5/1 f#5/1 e5/1 d#5/1 | e5/4","Em D G D Em Am Em:3 B:1 Em",lambda s,t,c,v:(s.arp("vaf",t,c,v-8,"0 1 2 1 0 1 2 1",.25,floor=50,hold=.2),s.arp("cemb",t,c,v-16,R4,.5,floor=52,hold=.5)),kitd("7... 6... 7... 6.66","9..67.6.9..67.67"),["horn",("cello",-12,2),("fid",12,-4)],["vn1",("horn",-12,4),("aah",-12,-4)],lambda s,t,c:s.pads(["aah","aah","aah"],t,c,60,floor=43),root=40)
def war_orient(): war("realm-war-orient",138,83,"d5/.5 d5/.5 eb5/.5 f#5/.5 g5/1 f#5/1 | a5/1 g5/.5 f#5/.5 eb5/2 | c5/.5 c5/.5 d5/.5 eb5/.5 g5/1 eb5/1 | d5/4 | a5/1 bb5/.5 a5/.5 g5/1 a5/1 | bb5/1 c6/1 bb5/2 | a5/.5 g5/.5 f#5/.5 g5/.5 f#5/1 eb5/1 | d5/4","D D:2 Eb:2 Cm D D Gm D:3 Eb:1 D","d6/2 c6/1 bb5/1 | a5/4 | g5/1 a5/1 bb5/1 g5/1 | f#5/4 | eb5/1 g5/1 bb5/1 a5/.5 g5/.5 | f#5/1 g5/1 a5/2 | g5/1 f#5/1 eb5/1 c5/1 | d5/4","Gm D Gm D Eb D Cm D",lambda s,t,c,v:(s.arp("cemb",t,c,v-6,"0 1 2 3 2 1 2 1",.25,floor=50,hold=.35),s.arp("guitar",t,c,v-6,"0 - 2 3 - 2 3 2",.25,floor=43,hold=.4)),lambda s,t,n,v:(s.hit("tabla",t,n,"9..7..8.9...8...",.25,41,v+6),s.hit("tabla",t,n,"..6.6..6..6.6.66",.25,60,v-8),s.hit("taiko",t,n,"9.......8...6...",.25,43,v),s.hit("kit",t,n,"5.45 5.45 5.45 5.55",.25,54,v-30)),["shawm",("vn1",0,-2)],["vn1",("shawm",0,-4),("tpt",0,-8)],lambda s,t,c:s.mel("shaku",t+16,"bb5/3 a5/1 | a5/4 | g5/2 eb5/2 | d5/4",76))
def war_east(): war("realm-war-east",140,84,"a4/1 c5/.5 d5/.5 e5/2 | g5/1 e5/.5 d5/.5 e5/2 | d5/1 e5/.5 d5/.5 c5/1 a4/1 | e5/4 | a5/1 g5/.5 e5/.5 g5/2 | e5/1 d5/.5 c5/.5 d5/2 | e5/.5 d5/.5 c5/.5 d5/.5 e5/1 g4/1 | a4/4","Am C Dm:2 Am:2 Em Am G C:3 G:1 Am","c6/2 a5/1 g5/1 | a5/4 | g5/1 a5/.5 g5/.5 e5/1 d5/1 | e5/4 | a5/1 c6/1 d6/2 | c6/1 a5/1 g5/2 | e5/1 g5/1 d5/1 e5/1 | a4/4","Am F C Em Dm Am:2 C:2 Em:2 G:2 Am",lambda s,t,c,v:(s.arp("koto",t,c,v,R8,.25,floor=48,hold=.5),s.arp("vaf",t,c,v-12,"0 1 2 1 0 1 2 1",.25,floor=50,hold=.2)),lambda s,t,n,v:(s.hit("taiko",t,n,"9..68.6.9.6.8.67",.25,43,v+4),s.hit("taiko",t,n,"..5...5...5..5.5",.25,57,v-12),s.hit("wood",t,n,"6.6. 6.66",.5,66,v-34)),["shaku",("vn1",0,-4),("fid",-12,0)],["vn1",("shaku",0,0),("tpt",-12,-4)],lambda s,t,c:s.mel("shaku",t+8,"g5/2 e5/2 | e5/4 | a5/2 d6/2 | c6/4 | b5/2 d6/2 | a5/4",74),root=45)
def war_south(): war("realm-war-south",136,85,"c5/.5 c5/.5 db5/.5 e5/.5 f5/1 e5/1 | g5/2 f5/.5 e5/.5 db5/1 | e5/1 f5/.5 g5/.5 ab5/1 g5/1 | g5/4 | c6/1 b5/.5 ab5/.5 g5/1 f5/1 | e5/.5 f5/.5 g5/.5 ab5/.5 g5/2 | f5/.5 e5/.5 db5/.5 e5/.5 f5/1 db5/1 | c5/4","C C:3 Db:1 C:2 Fm:2 C C:3 Fm:1 C Db C","g5/2 ab5/1 g5/1 | f5/2 e5/2 | f5/1 g5/1 ab5/1 c6/1 | g5/4 | db6/2 c6/1 ab5/1 | c6/2 g5/2 | f5/1 ab5/1 g5/1 e5/1 | c5/4","C Fm:2 C:2 Fm C Db C Fm:2 C:2 C",lambda s,t,c,v:(s.arp("sitar",t,c,v-4,"0 2 3 2 0 2 3 2",.25,floor=48,hold=.5),s.arp("vibe",t,c,v-26,"3 - 4 - 5 - 4 -",.25,floor=60,hold=.5)),lambda s,t,n,v:(s.hit("tabla",t,n,"9..68..69.6.8.68",.25,40,v+6),s.hit("tabla",t,n,"..66.66..66.6.66",.25,64,v-8),s.hit("taiko",t,n,"9.......8.....6.",.25,43,v),s.hit("bell",t,n,"5.......",.5,48,v-36)),["sitar",("vn1",0,-4)],["vn1",("shawm",0,-6),("tpt",0,-8)],lambda s,t,c:s.mel("flute",t+16,"db6/3 c6/1 | c6/4 | c6/2 g5/2 | c6/4",74),root=36)
def war_tribal(): war("realm-war-tribal",146,86,"c5/1 c5/.5 eb5/.5 f5/1 g5/1 | bb5/1 g5/1 f5/2 | g5/1 f5/.5 eb5/.5 f5/1 eb5/1 | c5/4 | g5/1 g5/.5 bb5/.5 c6/1 bb5/1 | g5/1 bb5/1 g5/2 | f5/.5 g5/.5 f5/.5 eb5/.5 c5/1 bb4/1 | c5/4","Cm Eb:2 Bb:2 Eb Cm Cm Eb Bb:2 Cm:2 Cm","c5/2 eb5/2 | f5/4 | g5/2 bb5/2 | g5/4 | c6/2 bb5/2 | g5/2 f5/2 | eb5/1 f5/1 eb5/1 bb4/1 | c5/4","Cm Bb Eb Cm Cm Eb:2 Bb:2 Eb Cm",lambda s,t,c,v:s.arp("mar",t,c,v+2,"0 2 3 1 3 2 0 3",.25,floor=48,hold=.4),lambda s,t,n,v:(s.hit("taiko",t,n,"9..6..8..6..8.6.",.25,42,v+6),s.hit("tabla",t,n,"..66..6..66..6.6",.25,56,v-4),s.hit("wood",t,n,"7..6..7...6.6...",.25,60,v-26),s.hit("kit",t,n,"4.44 4.44",.5,54,v-32)),["pan",("horn",-12,4)],["vn1",("horn",-12,4),("aah",0,-6),("pan",0,0)],lambda s,t,c:s.mel("ocar",t+16,"g5/3 f5/1 | g5/2 f5/2 | eb5/2 bb4/2 | c5/4",74),root=36)
ALL=[menu,central,med,roman,nordic,easteu,caucasus,mideast,bayati,steppe,eastasia,seasia,southasia,kafi,africa,meso,andes,war_europe,war_north,war_orient,war_east,war_south,war_tribal]
if __name__=="__main__":
    for k in sys.argv[1:] or [f.__name__ for f in ALL]: globals()[k]()
