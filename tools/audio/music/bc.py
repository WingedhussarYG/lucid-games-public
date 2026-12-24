from az import *
MARCH=[(0,.8,0),(1.25,.4,0),(2,.8,0),(3.25,.4,0)]
# --------------------------------------------------------------- 대양 함대
def flag():
    """대양의 깃발: Bb major, restrained naval hymn. 4/4 at 88."""
    s=Score(88,51); s.bar=4
    A="f4/1 bb4/1.5 c5/.5 d5/1 | eb5/1 d5/1 c5/2 | d5/1 f5/1.5 eb5/.5 d5/1 | c5/4 | bb4/1 d5/1.5 eb5/.5 f5/1 | g5/1 f5/1 d5/2 | eb5/1 d5/.5 c5/.5 d5/1 a4/1 | bb4/4"; CA="Bb Eb:2 F:2 Gm F Bb Eb:2 Bb:2 Cm:2 F:2 Bb"
    B="g5/2 f5/1 eb5/1 | f5/3 d5/1 | eb5/2 d5/1 c5/1 | d5/4 | g5/2 a5/1 bb5/1 | f5/2 d5/2 | eb5/1 f5/1 g5/1 eb5/1 | f5/4"; CB="Eb Bb Cm Gm Eb Bb/D Cm F"
    s.bass("cb",0,"Bb Bb Eb/Bb F/Bb",50); s.pads(["vatr","vntr"],4,"Bb Eb F",34,floor=60); s.hit("kit",8,2,"3...3.4.3...3.44",.25,38,34); s.mel("horn",2,"f3/1 bb3/1 | d4/2 f4/2 | g4/2 eb4/2 | f4/4",76)
    t=16; s.mel(["horn"],t,A,88); s.pads(["vc","va","vn2"],t,CA,52,floor=48); s.bass("cb",t,CA,56); s.hit("kit",t,8,"3...3.4.3...3.44",.25,38,36)
    t=48; s.mel(["vn1",("clar",-12,-6)],t,A,88); s.pads(["vn2","va","horn"],t,CA,56,floor=52); s.bass("vc",t,CA,64,floor=36,pat=[(0,1.9,0),(2,1.9,7)]); s.bass("cb",t,CA,62); s.timp(t,CA,46,"7...",1)
    t=80; s.mel(["vn1",("cello",-12,0)],t,B,92); s.pads(["vn2","va","ooh","ooh"],t,CB,56,floor=52); s.bass("cb",t,CB,66); s.bass("vcf",t,CB,60,floor=36,pat=[(k,.9,0) for k in range(4)]); s.mel("horn",t,"r/4 | r/2 f4/1 bb4/1 | r/4 | r/2 g4/1 bb4/1 | r/4 | r/2 f4/1 d5/1 | r/4 | c5/2 a4/2",74); s.roll("timp",t+28,4,41,24,96); s.hit("kit",t+28,1,"4444 5555 6666 7889",.25,38,70)
    t=112; s.crash(t,98); s.mel(["tpt",("horn",0,2),("vn1",12,0),("tbn",-12,-2)],t,A,102); s.pads(["aah","aah","vn2","va"],t,CA,78,floor=55); s.bass("cbf",t,CA,84,pat=MARCH); s.bass("tuba",t,CA,78,floor=33); s.timp(t,CA,82,"9.65",1); s.hit("kit",t,8,"8...7.6.8...7.66",.25,38,54); s.hit("taiko",t,8,"9.......7.......",.25,45,76)
    t=144; s.crash(t,98); s.mel(["vn1",("vn1f",0,-4),("tpt",0,-6),("horn",-12,2)],t,B,102); s.pads(["aah","aah","tbn","tbn"],t,CB,78,floor=50); s.bass("cbf",t,CB,84,pat=MARCH); s.bass("tuba",t,CB,78,floor=33); s.timp(t,CB,82,"9.65",1); s.hit("kit",t,8,"8...7.6.8...7.66",.25,38,56)
    t=176; s.crash(t,96); s.mel("horn",t,"bb4/1 d5/1 eb5/1 f5/1 | bb4/4",92); s.pads(["vn1","vn2","va","tbn"],t,"Eb:2 F:2 Bb",82,floor=52); s.bass("cb",t,"Eb:2 F:2 Bb",84); s.roll("timp",t+4,3,34,80,30); go(s,"blue-flag",185,.46,3)
def chart():
    """작전 해도: E minor, a steady pulse with room to think. 4/4 at 104."""
    s=Score(104,52); s.bar=4
    A="e4/2 g4/1 f#4/1 | b4/3 a4/1 | g4/2 a4/1 b4/1 | f#4/4 | c5/2 b4/1 a4/1 | b4/2 g4/2 | a4/1 g4/1 f#4/1 d#4/1 | e4/4"; CA="Em Em C B C G Am:2 B:2 Em"
    B="g5/3 f#5/1 | e5/2 d5/2 | c5/2 d5/1 e5/1 | b4/4 | a4/2 c5/1 e5/1 | d5/2 b4/2 | c5/1 b4/1 a4/1 c5/1 | b4/4"; CB="C G Am Em Am G F B"
    P="0 - 0 - 7 - 0 - 0 - 0 - 7 - 10 -"
    def pulse(t,c,v,n): s.ost("vcf",t,c,v,P,.25,0,36,(0,8)); s.hit("kit",t,n,"4..3 3.3. 4..3 3.33",.25,37,v-26); s.hit("taiko",t,n,"6.......4..3....",.25,43,v-14)
    pulse(0,"Em Em Em Em",60,4); s.bass("cb",0,"Em Em C B",46); s.add("vibe",0,5,76,60); s.add("vibe",8,5,79,60); s.pads(["vatr","vntr"],8,"C B",34,floor=57)
    t=16; pulse(t,CA,64,8); s.bass("cb",t,CA,54); s.mel(["clar",("bsn",-12,-8)],t,A,82); t=48; pulse(t,CA,68,8); s.bass("cb",t,CA,58); s.mel(["horn"],t,A,84); s.pads(["vntr","vatr"],t,CA,40,floor=60); s.ost("pizz",t,CA,48,"12 - - 7 - - 12 - - 7 - - 12 - 7 -",.25,0,52)
    t=80; pulse(t,CB,66,8); s.bass("cb",t,CB,60); s.mel(["vn1",("cello",-12,-2)],t,B,86); s.pads(["vn2","va"],t,CB,50,floor=54)
    t=112; pulse(t,CB,74,8); s.crash(t,60); s.bass("cb",t,CB,68); s.mel([("vn1",0,2),("horn",-12,0),("oboe",0,-10)],t,B,92); s.pads(["tbn","tbn","va"],t,CB,58,floor=48); s.timp(t,CB,56,"8..5",1); s.ost("vaf",t,CB,54,"0 - 7 12 - 7 0 - 7 12 - 7 0 7 12 7",.25,0,48,(0,6,12))
    t=144; pulse(t,CA,68,8); s.bass("cb",t,CA,58); s.mel(["cello",("clar",0,-6)],t,A,84); s.pads(["vntr","vatr"],t,CA,40,floor=60)
    for k in range(4): s.add("vibe",t+k*8,5,(76,79,76,71)[k],56)
    t=176; pulse(t,"Em Em",56,2); s.bass("cb",t,"Em Em",44); s.add("vibe",t,6,76,56); go(s,"blue-chart",185,.4,2.6)
def hunt():
    """접촉 전: the sonar and the dark. F# minor, 60 bpm feel."""
    s=Score(76,53); s.bar=4
    ch="F#m F#m D/F# D/F# Bm/F# Bm/F# C# C#"
    for r in range(3):
        t=r*32; s.bass("cb",t,ch,52+r*4,floor=28); s.pads(["vatr","vntr"],t,ch,30+r*6,floor=57)
        for k in range(8):
            if k%2==0: s.add("vibe",t+k*4,5,85,72); s.add("vibe",t+k*4+.75,4,85,42); s.add("vibe",t+k*4+1.5,3,85,26)
            s.add("agogo",t+k*4+2.5,1,38,22)
        s.hit("taiko",t,8,"4..3............" if r<2 else "5..4....3..3....",.25,41,46+r*8); s.roll("timp",t+28,4,37,14,52+r*14)
    s.mel("clar",8,"c#4/3 d4/1 | c#4/4 | r/4 | f#4/2 e4/2 | d4/3 c#4/1 | r/4",70); s.mel("cello",32,"f#3/4 | a3/3 g#3/1 | f#3/4 | a3/2 d4/2 | c#4/3 b3/1 | f#3/4 | g#3/2 b3/2 | c#4/4",78); s.mel("cor",68,"c#5/2 b4/1 a4/1 | r/4 | a4/2 f#4/2 | r/4 | d5/2 c#5/1 b4/1 | g#4/4",68)
    s.ost("pizz",64,ch,44,"0 - - 0 - - 0 - 0 - - 0 - 1 0 -",.25,0,42)
    t=96; s.ost("vcf",t,ch,60,"0 - 0 - 0 - 0 - 0 - 0 - 1 - 0 -",.25,0,36,(0,)); s.bass("cb",t,ch,64,floor=28); s.pads(["vatr","vntr","vntr"],t,ch,50,floor=57); s.swell(["vatr","vntr"],t,t+32,60,120); s.mel(["horn"],t,"f#3/4 | c#4/3 d4/1 | f#4/4 | a4/2 f#4/2 | b3/2 d4/2 | f#4/3 e#4/1 | g#4/2 b4/2 | c#5/4".replace("e#4","f4"),78)
    for k in range(4): s.add("vibe",t+k*8,5,85,76); s.add("vibe",t+k*8+.75,4,85,44)
    s.hit("kit",t+16,4,"3... ..3. 3... .333",.25,38,38)
    t=128; s.bass("cb",t,"F#m F#m",46,floor=28); s.add("vibe",t,6,85,60); s.add("vibe",t+.75,4,85,36); s.pads(["vatr","vntr"],t,"F#m F#m",28,floor=57); go(s,"blue-hunt",137,.62,4)
def greatwar():
    """함대 결전, 세계대전: the fleet theme as a march, D minor, 4/4 at 116."""
    s=Score(116,54); s.bar=4
    CA="Dm Bb F C Dm Bb Gm A"; A="d4/3 a4/1 | bb4/1.5 a4/.5 f4/2 | c5/3 a4/1 | g4/3 e4/1 | f4/1 g4/1 a4/1 d5/1 | f5/1.5 e5/.5 d5/2 | bb4/1 d5/1 g5/1.5 f5/.5 | e5/2 c#5/2"
    B="f5/1.5 f5/.5 e5/1 d5/1 | c5/2 a4/2 | bb4/1.5 bb4/.5 c5/1 d5/1 | c5/4 | d5/1.5 d5/.5 e5/1 f5/1 | g5/2 e5/2 | f5/1 e5/1 d5/1 bb4/1 | a4/4"; CB="Dm F Bb F Dm C Bb:2 Gm:2 A"
    oom=[(0,.6,0),(1,.4,7),(2,.6,0),(3,.4,7)]; sn="8.66 8.6. 8.66 8666"
    def m(t,c,v): s.bass("tuba",t,c,v,floor=33,pat=oom); s.bass("cbf",t,c,v,pat=oom); s.arp("vaf",t,c,v-14,"- 2 - 3 - 2 - 3",.5,floor=50,hold=.3); s.arp("vn2f",t,c,v-16,"- 3 - 4 - 3 - 4",.5,floor=52,hold=.3); s.hit("kit",t,8,sn,.25,38,v-28); s.hit("gran",t,8,"9.......7.......",.25,40,v); s.hit("kit",t,8,"....6.......6...",.25,49,v-34)
    s.hit("kit",0,4,sn,.25,38,48); s.hit("gran",0,4,"9.......7.......",.25,40,74); s.mel("tpt",4,"a4/.75 a4/.25 d5/1 a4/2 | r/2 a4/.75 a4/.25 d5/1 | f5/1 e5/1 c#5/2",86); s.bass("tuba",8,"Dm A",72,floor=33); s.roll("timp",12,4,45,30,100)
    t=16; s.crash(t,88); m(t,CA,80); s.mel(["horn",("tbn",-12,-4)],t,A,98); t=48; s.crash(t,96); m(t,CA,84); s.mel(["tpt",("vn1",12,0),("clar",0,-4)],t,A,98); s.pads(["horn","horn","tbn"],t,CA,64,floor=50); s.mel("tbn",t,"d3/2 f3/2 | bb2/2 d3/2 | f3/2 c3/2 | c3/2 e3/2 | d3/2 a3/2 | bb3/2 f3/2 | g3/2 bb3/2 | a3/4",74)
    t=80; s.crash(t,90); m(t,CB,80); s.mel(["vn1",("flute",0,-6),("vn2",-12,0)],t,B,94); s.mel("picc",t+16,"d6/.5 e6/.5 f6/.5 e6/.5 d6/1 a5/1 | c6/.5 d6/.5 e6/.5 g6/.5 e6/2 | f6/.5 e6/.5 d6/.5 bb5/.5 g5/1 bb5/1 | a5/4",66)
    t=112; ch="Bb Bb Gm Gm Eb Eb A A"; s.bass("cb",t,ch,66); s.hit("kit",t,8,"5..5 5.5. 5..5 5555",.25,38,42); s.hit("gran",t,8,"8...............",.25,40,70); s.mel("cello",t,"f3/2 bb3/2 | d4/3 c4/1 | bb3/2 g3/2 | d4/4",88); s.mel("cor",t+16,"eb4/2 g4/2 | bb4/3 g4/1 | a4/2 c#5/2 | e5/4",82); s.pads(["vatr","vntr"],t,ch,48,floor=57); s.roll("timp",t+24,8,45,24,110); s.swell(["vatr","vntr"],t+16,t+32,60,127)
    t=144; s.crash(t,112); m(t,CA,94); s.mel(["tpt",("horn",-12,8),("tbn",-12,4),("vn1",12,2)],t,A,108); s.pads(["aah","aah","tbn","horn"],t,CA,80,floor=50); s.timp(t,CA,92,"9.67",1); s.hit("taiko",t,8,"9..5.6..9..5.678",.25,45,88)
    t=176; s.crash(t,112); m(t,CB,94); s.mel(["tpt",("horn",-12,8),("vn1",0,2),("vn1f",12,-6)],t,B,108); s.pads(["aah","aah","tbn","tbn"],t,CB,82,floor=50); s.timp(t,CB,92,"9.67",1)
    t=208; s.crash(t,110); s.pads(["vn1","vn2","va","tbn","tbn"],t,"Dm Dm",98,floor=50); s.bass("tuba",t,"Dm Dm",92,floor=33); s.bass("cb",t,"Dm Dm",96); s.mel("horn",t,"a4/1 d5/1 f5/2 | a4/4",100); s.roll("timp",t,7,38,106,40); s.hit("kit",t,1,"9999 9999 8888 7777",.25,38,70); go(s,"blue-battle-ww",217,.36,2.4)
def deep():
    """심해: C minor, very slow, bass clarinet and cello."""
    s=Score(58,55); s.bar=4
    ch="Cm Cm Ab/C Ab/C Fm/C Fm/C Gs4/C G/C"
    def bed(t,v): s.bass("cb",t,ch,v,floor=24); s.pads(["vatr","vatr","vntr"],t,ch,v-18,floor=52); s.hit("taiko",t,8,"5.......3.......",.25,38,v)
    bed(0,48); s.mel("bcl",4,"c3/3 d3/1 | eb3/4 | c3/2 ab2/2 | f3/4 | ab3/3 g3/1 | d3/4 | g2/4",84); s.add("vibe",0,7,84,46); s.add("vibe",16,7,80,44)
    bed(32,54); s.mel("cello",32,"g3/3 ab3/1 | g3/2 eb3/2 | c4/3 bb3/1 | ab3/4 | f3/2 ab3/2 | c4/3 b3/1 | d4/2 c4/2 | b3/4",86); s.mel("bcl",36,"r/2 c3/1 eb3/1 | r/4 | r/2 eb3/2 | r/4 | r/2 f3/2 | g3/4",66); s.arp("cel",32,ch,30,"- - - 5 - - - -",.5,floor=60,hold=4)
    bed(64,60); s.mel(["cello",("cor",0,-6)],64,"eb4/3 d4/1 | c4/2 g3/2 | c4/3 eb4/1 | ab4/3 g4/1 | f4/2 c4/2 | ab4/3 f4/1 | g4/2 f4/1 d4/1 | g4/4",90); s.pads(["ooh","ooh"],64,ch,36,floor=58); s.roll("timp",92,4,43,12,64)
    s.bass("cb",96,"Cm Cm",46,floor=24); s.mel("bcl",96,"eb3/2 d3/2 | c3/4",76); s.add("vibe",96,7,84,44); s.pads(["vatr","vntr"],96,"Cm Cm",28,floor=52); go(s,"blue-deep",105,.75,5)
def giant():
    """거함 출현: B minor, trombones and low choir. 4/4 at 84."""
    s=Score(84,56); s.bar=4
    A="b3/2 f#4/2 | g4/1.5 f#4/.5 d4/2 | e4/2 g4/1 b4/1 | a#4/4 | b4/2 d5/1 c#5/1 | b4/1.5 g4/.5 e4/2 | f#4/1 g4/1 a#4/1 c#5/1 | b4/4"; CA="Bm G Em F# Bm Em F# Bm"
    B="d5/3 c#5/1 | b4/2 f#4/2 | c5/3 b4/1 | g4/4 | e5/2 d5/1 b4/1 | c#5/2 a#4/2 | b4/1 c#5/1 d5/1 e5/1 | f#5/4"; CB="Bm Bm C Em Em F# G F#"
    st="0 - - 0 - - 0 - 0 - - 0 1 - 0 -"
    def tread(t,c,v,n=8): s.ost("vcf",t,c,v,st,.25,0,36,(0,3,6,8,11)); s.ost("cbf",t,c,v,st,.25,0,24,(0,3,6,8,11)); s.hit("taiko",t,n,"9..9..7.8..8.66.",.25,41,v+4); s.timp(t,c,v,"9.6.",1)
    s.bass("cb",0,"Bm Bm C/B F#/B",66,floor=23); s.pads(["aah","aah","tbn"],4,"Bm C/B F#/B",56,floor=43); s.swell(["aah","tbn"],4,16,50,120); s.hit("taiko",0,4,"9...............",.25,38,96); s.roll("timp",12,4,42,30,110)
    t=16; s.crash(t,100); tread(t,CA,82); s.mel(["tbn",("tuba",-12,0),("horn",0,-2)],t,A,104); t=48; s.crash(t,104); tread(t,CA,86); s.mel([("horn",0,2),("vn2",12,0),("tbn",0,0),("va",0,0)],t,A,102); s.pads(["aah","aah","aah"],t,CA,80,floor=47)
    t=80; s.crash(t,104); tread(t,CB,84); s.mel(["vn1",("horn",-12,4),("vn2",-12,0)],t,B,102); s.pads(["aah","aah","tbn","tbn"],t,CB,80,floor=47); s.bass("tuba",t,CB,80,floor=30)
    t=112; ch="Bm Bm G G Em Em F# F#"; s.bass("cb",t,ch,64,floor=23); s.hit("taiko",t,8,"8.......5...4...",.25,38,70); s.pads(["ooh","ooh","aah"],t,ch,54,floor=43); s.mel("cello",t,"f#3/2 b3/2 | d4/3 c#4/1 | b3/2 g3/2 | d4/4",84); s.mel("bsn",t+16,"e3/2 g3/2 | b3/3 g3/1 | a#3/2 c#4/2 | f#3/4",80); s.roll("timp",t+24,8,42,24,112); s.swell(["ooh","aah"],t+16,t+32,60,127)
    t=144; s.crash(t,114); tread(t,CA,98); s.mel([("tbn",0,4),("tuba",-12,2),("horn",0,8),("tpt",12,-2),("vn1",12,2)],t,A,108); s.pads(["aah","aah","aah","aah"],t,CA,98,floor=47); s.bass("organ",t,CA,60,floor=35)
    t=176; s.crash(t,114); s.pads(["aah","aah","tbn","tbn","vn2","va"],t,"Bm Bm",100,floor=47); s.bass("cb",t,"Bm Bm",100,floor=23); s.bass("tuba",t,"Bm Bm",94,floor=30); s.hit("taiko",t,1,"9..9..9.9.......",.25,41,112); s.roll("timp",t+2,5,35,110,40); go(s,"blue-giant",185,.5,3.4)
# --------------------------------------------------------------- 신성 연대기
UP="0 2 4 5 7 5 4 2"; STAR="4 6 8 7 9 8 6 5"
def sky(s,t,ch,v,tr=0,organ=True):
    s.pads(["vntr","vn1","vn2","va"],t,ch,v,tr,floor=62); s.bass("cb",t,ch,v+4,tr)
    if organ: s.bass("organ",t,ch,v-6,tr,floor=36)
def quiet():
    """고요한 은하: long, sparing; for the star map."""
    s=Score(66,61); s.bar=4
    ch="GM9 GM9 Em9 Em9 CM7#11 CM7#11 Am9 D9 GM9 GM9 Bm7 Bm7 CM9 CM9 D9 D9"
    ch2="EbM7 EbM7 Gm9 Gm9 CM7#11 CM7#11 D9 D9"
    sky(s,0,ch,36,organ=False); s.arp("cel",0,ch,36,"9 - - - 6 - - 8 - - - 7 - - - -",.5,floor=60,hold=3); s.mel("ooh",16,"b4/4 | a4/2 f#4/2 | e4/4 | r/4 | d5/4 | b4/2 a4/2 | g4/4 | a4/4",60); s.mel("glock",2,"d6/6 r/8 b6/4 r/12 g6/4 r/12 a6/4",28)
    t=64; sky(s,t,ch2,42); s.arp("harp",t,ch2,42,"0 - 2 - 4 - 3 -",.5,floor=48,hold=2.4); s.mel("flute",t,"g5/3 f5/1 | d5/4 | bb4/2 d5/2 | f5/4 | f#5/3 e5/1 | b4/4 | a4/2 c5/2 | e5/4",70)
    t=96; sky(s,t,ch,44); s.arp("harp",t,ch,44,"0 - 2 4 - 5 3 -",.5,floor=48,hold=2); s.arp("cel",t,ch,30,"- - 8 - - - 9 -",.5,floor=60,hold=2.5); s.mel("cello",t,"d4/4 | b3/3 a3/1 | g3/4 | b3/2 f#4/2 | e4/4 | g4/2 f#4/1 e4/1 | c4/4 | a3/4",70); s.mel("ooh",t+32,"b4/4 | d5/3 b4/1 | a4/4 | f#4/4 | g4/3 b4/1 | e5/4 | d5/2 c5/1 a4/1 | a4/4",66)
    t=160; sky(s,t,"GM9 GM9 GM9",36,organ=False); s.arp("cel",t,"GM9 GM9 GM9",34,"9 - - - 6 - - 8 - - - 7 - - - -",.5,floor=60,hold=3); go(s,"chron-quiet",173,.8,6)
def unknown():
    """미지의 성역: whole tones, glass and alto flute."""
    s=Score(60,62); s.bar=4
    ch="CM7#11 CM7#11 F#m7 F#m7 AbM7 AbM7 D9 D9"; ch2="EM7#11 EM7#11 Bbm7 Bbm7 CM7#11 CM7#11 F#s4 F#"
    s.bass("cb",0,ch,42); s.pads(["vntr","vatr","vntr"],0,ch,32,floor=60); s.arp("vibe",0,ch,50,"4 - - 7 - 5 - -",.5,floor=57,hold=3); s.mel("shaku",4,"f#4/3 e4/1 | r/4 | c#5/2 a4/2 | r/4 | c5/3 bb4/1 | r/4 | e5/4",70); s.mel("glock",6,"f#6/4 r/12 g6/4 r/8 d6/4",30)
    t=32; s.bass("cb",t,ch2,44); s.pads(["vntr","vatr","ooh"],t,ch2,36,floor=60); s.arp("vibe",t,ch2,50,"4 - 6 - 7 - 5 -",.5,floor=57,hold=2.5); s.arp("cel",t,ch2,34,"- 9 - - 8 - - 10",.5,floor=60,hold=2.5); s.mel("cor",t,"a#4/3 g#4/1 | d#5/4 | c#5/2 bb4/2 | f4/4 | f#5/3 e5/1 | b4/4 | b4/2 c#5/2 | a#4/4",74)
    t=64; s.bass("cb",t,ch,48); s.pads(["vntr","vn2","ooh","ooh"],t,ch,42,floor=58); s.arp("harp",t,ch,44,"0 2 4 6 5 3 4 1",.5,floor=48,hold=1.6); s.arp("cel",t,ch,36,"- 9 - 7 - 8 - 10",.5,floor=60,hold=2); s.mel(["flute",("ooh",0,-12)],t,"e5/2 g5/1 f#5/1 | b5/4 | a5/2 e5/2 | c#5/4 | eb5/2 g5/1 c6/1 | bb5/4 | a5/2 f#5/2 | e5/4",76); s.roll("timp",t+28,4,38,10,54)
    t=96; s.bass("cb",t,"CM7#11 CM7#11",38); s.pads(["vntr","vatr","vntr"],t,"CM7#11 CM7#11",30,floor=60); s.arp("vibe",t,"CM7#11",46,"4 - - 7 - 5 - -",.5,floor=57,hold=4); go(s,"chron-unknown",105,.85,6.5)
def city():
    """빛의 도시: F major, warm winds and harp. 3/4 at 92."""
    s=Score(96,63); s.bar=3
    A="c5/1 f5/1 a5/1 | g5/2 e5/1 | f5/1 d5/1 f5/1 | c5/3 | d5/1 f5/1 bb5/1 | a5/2 f5/1 | g5/1 a5/.5 g5/.5 e5/1 | f5/3"; CA="F C Dm F Bb F C7 F"
    B="a5/1.5 g5/.5 a5/1 | c6/2 a5/1 | bb5/1.5 a5/.5 g5/1 | a5/3 | d5/1 e5/1 f5/1 | a5/2 g5/1 | f5/1 g5/1 e5/1 | f5/3"; CB="F/A Am Gm F Bb F/A Gm:2 C7:1 F"
    C="ab5/2 g5/1 | f5/2 c5/1 | eb5/2 db5/1 | c5/3 | f5/2 g5/1 | ab5/2 bb5/1 | g5/3 | g5/3"; CC="Fm7 Fm7 DbM7 Ab Bbm7 Db C C7"
    hp="0 2 3 4 3 2"
    def bed(t,c,v): s.arp("harp",t,c,v,hp,.5,floor=48,hold=1.5); s.bass("cb",t,c,v-4)
    bed(0,"F C/E Dm C7",54); s.pads(["vntr","vn2"],0,"F C/E Dm C7",36,floor=60); s.mel("glock",3,"g6/2 e6/1 | f6/1 d6/1 a6/1 | g6/3",32)
    t=12; bed(t,CA,58); s.mel("oboe",t,A,78); s.pads(["vn2","va"],t,CA,40,floor=57); t=36; bed(t,CA,58); s.mel(["flute",("clar",-12,-4)],t,A,82); s.pads(["vn2","va","vc"],t,CA,46,floor=52); s.arp("cel",t,CA,34,"- 6 - 8 - 7",.5,floor=60,hold=1.5)
    t=60; bed(t,CB,60); s.mel(["vn1"],t,B,86); s.pads(["vn2","va","horn"],t,CB,50,floor=53); t=84; s.arp("harp",t,CC,54,hp,.5,floor=48,hold=1.5); s.bass("cb",t,CC,52); s.pads(["ooh","ooh","vntr"],t,CC,44,floor=58); s.mel("cor",t,C,78,-12)
    t=108; bed(t,CB,66); s.mel(["vn1",("flute",0,-4),("vn2",-12,0)],t,B,94); s.pads(["ooh","ooh","horn","va"],t,CB,56,floor=53); s.bass("vc",t,CB,60,floor=40); s.arp("cel",t,CB,38,"- 6 - 8 - 7",.5,floor=60,hold=1.5); s.timp(t,CB,42,"6..",1)
    t=132; bed(t,CA,60); s.mel(["flute",("oboe",0,-8)],t,A,82); s.pads(["vn2","va","ooh"],t,CA,46,floor=55); t=156; bed(t,"Bb C7 F F",52); s.mel("clar",t,"d5/2 bb4/1 | g4/1 bb4/1 c5/1 | a4/6",70); s.mel("glock",t+6,"c7/2 a6/1 | f6/3",30); go(s,"chron-city",169,.55,3.6)
def accord():
    """별들의 조약: solo cello and strings, A minor to A major. 4/4 at 72."""
    s=Score(74,64); s.bar=4
    A="e4/2 a4/1 b4/1 | c5/2 b4/1 a4/1 | f4/2 a4/1 c5/1 | b4/4 | d5/2 c5/1 b4/1 | c5/1 a4/1 e4/2 | f4/1 e4/1 d4/1 g#4/1 | a4/4"; CA="Am F Dm E Dm Am Dm:2 E:2 Am"
    B="c#5/2 e5/1 d5/1 | c#5/2 a4/2 | b4/1 c#5/1 d5/1 f#5/1 | e5/4 | f#5/2 e5/1 d5/1 | c#5/2 e5/2 | d5/1 c#5/1 b4/1 e5/1 | a4/4"; CB="A F#m Bm E D A Bm:2 E:2 A"
    s.pads(["vn1","vn2","va"],0,"Am F E E",42,floor=57); s.bass("cb",0,"Am F E E",44); s.arp("harp",8,"E E",48,"0 2 3 4 5 4 3 2",.5,floor=48,hold=2)
    t=16; s.mel("cello",t,A,90,-12); s.pads(["vn2","va"],t,CA,42,floor=57); s.bass("cb",t,CA,46); s.arp("harp",t,CA,44,"0 - 2 - 3 - 2 -",.5,floor=48,hold=2)
    t=48; s.mel("cello",t,A,88,-12); s.mel("violin",t,"c5/3 d5/1 | f5/2 e5/2 | d5/2 f5/2 | e5/2 g#5/2 | f5/3 e5/1 | e5/2 c5/2 | a4/2 b4/2 | c5/4",74); s.pads(["vn2","va","vc"],t,CA,46,floor=48); s.bass("cb",t,CA,50)
    t=80; s.mel(["vn1",("cello",-12,0)],t,B,90); s.pads(["vn2","va","ooh"],t,CB,52,floor=54); s.bass("cb",t,CB,58); s.arp("harp",t,CB,54,"0 2 3 4 5 4 3 2",.5,floor=45,hold=1.5); s.mel("horn",t+16,"a4/2 f#4/2 | e4/4 | f#4/2 g#4/2 | a4/4",64)
    t=112; s.crash(t,56); s.mel(["vn1",("vn1f",0,-8),("cello",-12,2),("flute",0,-6)],t,B,98); s.pads(["ooh","aah","va","horn"],t,CB,62,floor=52); s.bass("cb",t,CB,66); s.bass("vc",t,CB,62,floor=36); s.arp("harp",t,CB,60,"0 2 3 4 5 4 3 2",.5,floor=45,hold=1.5); s.timp(t,CB,48,"7...",1)
    t=144; s.mel("cello",t,"c#4/2 b3/2 | a3/4",76); s.pads(["vn2","va","vn1"],t,"D:2 E:2 A",46,floor=57); s.bass("cb",t,"D:2 E:2 A",48); go(s,"chron-accord",153,.58,4)
def crusade():
    """성간 함대전: B minor, choir and brass over fast strings. 4/4 at 138."""
    s=Score(138,65); s.bar=4
    A="f#4/2 b4/1.5 c#5/.5 | d5/2 c#5/1 a4/1 | b4/1.5 d5/.5 g5/2 | f#5/3 e5/1 | d5/2 e5/1 f#5/1 | g5/2 e5/2 | c#5/1 d5/1 e5/1 c#5/1 | f#5/4"; CA="Bm D G D Bm Em A F#"
    B="b5/3 a5/1 | f#5/2 d5/2 | g5/3 f#5/1 | e5/2 c#5/2 | d5/2 f#5/2 | b5/2 a5/2 | g5/1 f#5/1 e5/1 g5/1 | f#5/4"; CB="G D Em A Bm G Em F#"
    o="0 7 12 7 0 7 12 7 0 7 12 14 12 7 12 7"; ac=(0,4,8,11)
    def drive(t,c,v,tr=0,hi=1):
        s.ost("vcf",t,c,v,"0 - 0 0 7 - 0 0 0 - 0 0 7 - 5 -",.25,tr,36,(0,4,8,12)); s.arp("vaf",t,c,v-8,"0 1 2 3 2 1 2 1",.25,tr,floor=50,hold=.22); s.bass("cbf",t,c,v+4,tr,pat=[(0,1.8,0),(2,1.8,0)])
        if hi: s.arp("vn2f",t,c,v-12,"3 4 5 6 5 4 5 4",.25,tr,floor=54,hold=.22)
        s.timp(t,c,v-4,"9..6",1,tr); s.hit("taiko",t,8,"9.....6.7...6.6.",.25,45,v)
    s.pads(["aah","aah","aah"],0,"Bm G Em F#",60,floor=55); s.swell(["aah"],0,16,50,125); s.bass("cb",0,"Bm G/B Em/B F#/B",64); s.arp("cel",0,"Bm G Em F#",50,STAR,.25,floor=60,hold=.8); s.roll("timp",8,8,42,20,108); s.arp("vaf",8,"Em F#",60,"0 1 2 3 2 1 2 1",.25,floor=50,hold=.22)
    t=16; s.crash(t,104); drive(t,CA,80,0,0); s.mel(["horn",("aah",0,-6)],t,A,100); s.pads(["vntr","vn1"],t,CA,44,floor=64); t=48; s.crash(t,106); drive(t,CA,86); s.mel(["vn1",("horn",0,2),("aah",0,0)],t,A,102); s.pads(["tbn","tbn","aah"],t,CA,68,floor=50); s.bass("tuba",t,CA,72,floor=33)
    t=80; s.crash(t,108); drive(t,CB,84); s.mel([("aah",0,4),("ooh",0,0),("vn1",0,0)],t,B,102); s.pads(["horn","tbn","tbn"],t,CB,66,floor=48); s.bass("organ",t,CB,58,floor=36); s.mel("tub",t,"b4/8 | e5/8 | b4/8 | e5/8",60)
    t=112; ch="Bm Bm EbM7 EbM7 Em Em F# F#"; s.crash(t,80); s.pads(["ooh","ooh","vntr"],t,ch,54,floor=60); s.bass("cb",t,ch,60); s.arp("harp",t,ch,62,UP,.25,floor=48,hold=1); s.arp("cel",t,ch,48,STAR,.25,floor=60,hold=.8); s.mel("ooh",t,"f#5/3 e5/1 | d5/4 | g5/3 f5/1 | d5/4",78); s.mel("horn",t+16,"b4/2 g4/2 | e5/4 | c#5/2 a#4/2 | f#5/4",90); s.roll("timp",t+20,12,42,20,112); s.arp("vaf",t+16,"Em Em F# F#",66,"0 1 2 3 2 1 2 1",.25,floor=50,hold=.22); s.swell(["ooh","vntr"],t+16,t+32,70,127)
    t=144; s.crash(t,116); drive(t,CA,94,3); s.mel([("tpt",0,0),("horn",0,6),("vn1",12,0),("aah",0,6)],t,A,106,3); s.pads(["aah","aah","tbn","tbn"],t,CA,84,3,floor=50); s.bass("tuba",t,CA,80,3,floor=33); s.bass("organ",t,CA,62,3,floor=36)
    t=176; s.crash(t,116); drive(t,CB,94,3); s.mel([("vn1",0,2),("vn1f",0,-2),("aah",0,8),("horn",-12,6),("tpt",-12,-2)],t,B,108,3); s.pads(["aah","aah","tbn","tbn"],t,CB,86,3,floor=50); s.bass("tuba",t,CB,82,3,floor=33); s.bass("organ",t,CB,66,3,floor=36); s.mel("tub",t,"b4/8 | e5/8 | b4/8 | e5/8",72,3)
    t=208; s.crash(t,114); s.pads(["aah","aah","aah","tbn","vn2","vn1"],t,"Dm Dm",100,floor=52); s.bass("cb",t,"Dm Dm",100); s.bass("organ",t,"Dm Dm",74,floor=36); s.roll("timp",t,7,38,110,40); s.arp("cel",t,"Dm Dm",60,STAR,.25,floor=60,hold=1); go(s,"chron-crusade",218,.52,3.8)
def swallowed():
    """삼켜지는 빛: the swarm and the dark kingdom. C# minor with a clashing second."""
    s=Score(92,66); s.bar=4
    A="c#4/1 d4/1 g#4/2 | g4/1 f#4/1 d4/2 | c#4/1 d4/1 a4/2 | g#4/4 | c#5/1 b4/1 g#4/2 | a4/1 g#4/1 d4/2 | e4/1 d4/1 c4/1 d#4/1 | c#4/4"; CA="C#5 D5 A/C# C#m C#m D5 G# C#5"
    B="e5/2 d5/2 | c#5/2 g#4/2 | f5/2 e5/2 | c#5/4 | a4/2 c5/2 | e5/2 g#4/2 | g4/2 a#4/2 | g#4/4"; CB="E C#m F C#m Am E D#dim G#"
    cr="0 - 1 0 - 0 1 - 0 - 0 1 - 3 1 -"
    def crawl(t,c,v): s.ost("vcf",t,c,v,cr,.25,0,37,(0,6,13)); s.ost("pizz",t,c,v-16,cr,.25,0,49,(0,6,13)); s.hit("taiko",t,8,"8..5..7...6.4...",.25,40,v); s.bass("cbf",t,c,v)
    s.bass("cb",0,"C#5 C#5 D5 C#5",58,floor=25); s.pads(["aah","aah"],0,"C#5 D5 C#5 D5",52,floor=44); s.pads(["vatr","vntr"],4,"D5 C#5 D5",40,floor=61); s.swell(["aah","vatr","vntr"],0,16,40,122); s.mel("bsn",4,"c#3/1 d3/1 c#3/2 | g3/2 f#3/2 | d3/4",78); s.roll("timp",12,4,37,16,100)
    t=16; s.crash(t,84); crawl(t,CA,74); s.mel([("tbn",0,0),("bsn",-12,0)],t,A,94); t=48; crawl(t,CA,78); s.crash(t,92); s.mel([("horn",0,2),("aah",0,4),("va",0,0)],t,A,96); s.pads(["vatr","vntr","vntr"],t,CA,54,floor=60); s.timp(t,CA,68,"9..5",1)
    t=80; s.crash(t,96); crawl(t,CB,80); s.mel(["vn1",("horn",-12,4)],t,B,98); s.pads(["aah","aah","aah","tbn"],t,CB,78,floor=44); s.bass("organ",t,CB,56,floor=37); s.timp(t,CB,76,"9..5",1); s.mel("tub",t,"c#5/16 | c#5/16",60)
    t=112; ch="C#5 C#5 D5 D5 C#5 C#5 G# G#"; s.bass("cb",t,ch,52,floor=25); s.pads(["ooh","ooh"],t,ch,50,floor=44); s.mel("vox",t,"g#4/2 a4/2 | g#4/4 | a4/2 bb4/2 | a4/4 | g#4/2 e4/2 | c#5/4 | c5/2 d#5/2 | g#4/4",70); s.arp("cel",t,ch,36,"- 7 - - 8 - - -",.25,floor=61,hold=1); s.roll("timp",t+22,10,44,14,110); s.swell(["ooh"],t+16,t+32,60,127)
    t=144; s.crash(t,112); crawl(t,CA,92); s.mel([("tbn",0,4),("tuba",-12,4),("horn",0,8),("vn1",12,0),("aah",0,8)],t,A,106); s.pads(["aah","aah","tbn"],t,CA,88,floor=44); s.bass("organ",t,CA,66,floor=37); s.timp(t,CA,92,"9.67",1)
    t=176; s.crash(t,110); s.pads(["aah","aah","tbn","tbn","vatr"],t,"C#5 C#5",96,floor=44); s.bass("cb",t,"C#5 C#5",98,floor=25); s.bass("organ",t,"C#5 C#5",70,floor=37); s.roll("timp",t,7,37,104,20); s.mel("tub",t,"c#5/8",80); go(s,"chron-swallowed",186,.62,4.4)
def maker():
    """별을 빚는 자: organ and full choir. Eb major, 4/4 at 76."""
    s=Score(78,67); s.bar=4
    A="bb4/2 eb5/2 | f5/1 g5/1 eb5/2 | ab5/2 g5/1 f5/1 | g5/4 | c6/2 bb5/1 ab5/1 | g5/2 eb5/2 | f5/1 ab5/1 g5/1 f5/1 | eb5/4"; CA="Eb Cm Ab Eb Ab Eb/G Bb Eb"
    B="gb5/2 f5/1 eb5/1 | db5/2 bb4/2 | cb5/2 eb5/1 gb5/1 | f5/4 | ab5/2 gb5/1 f5/1 | eb5/2 ab5/2 | g5/2 f5/2 | d5/2 f5/2".replace("cb5","b4"); CB="Ebm Gb B Bb Db Abm Eb/Bb Bb"
    s.bass("organ",0,"Eb Eb Ab/Eb Bb/Eb",60,floor=36); s.bass("cb",0,"Eb Eb Ab/Eb Bb/Eb",58); s.pads(["organ","organ","organ"],4,"Eb Ab Bb",42,floor=52); s.arp("cel",0,"Eb Eb Ab Bb",44,STAR,.25,floor=60,hold=1); s.roll("timp",12,4,46,14,96)
    t=16; s.crash(t,84); s.pads(["organ","organ","organ"],t,CA,46,floor=55); s.bass("organ",t,CA,60,floor=36); s.bass("cb",t,CA,64); s.mel([("aah",0,0),("horn",-12,4)],t,A,92); s.arp("harp",t,CA,56,UP,.5,floor=48,hold=1.5)
    t=48; s.crash(t,92); s.mel(["vn1",("aah",0,4),("horn",-12,2)],t,A,98); s.pads(["aah","aah","tbn","tbn"],t,CA,74,floor=50); s.bass("organ",t,CA,66,floor=36); s.bass("cb",t,CA,74); s.arp("vaf",t,CA,60,"0 1 2 3 2 1 2 1",.25,floor=50,hold=.24); s.timp(t,CA,68,"9...",1); s.mel("tub",t,"eb5/8 | eb5/8 | eb5/8 | bb4/8",62)
    t=80; s.mel(["vn1",("cello",-12,4)],t,B,92); s.pads(["ooh","ooh","ooh","va"],t,CB,62,floor=52); s.bass("cb",t,CB,66); s.arp("harp",t,CB,62,UP,.25,floor=48,hold=1); s.arp("cel",t,CB,44,STAR,.25,floor=60,hold=.8); s.roll("timp",t+24,8,46,16,112); s.swell(["ooh","va"],t+16,t+32,80,127)
    t=112; s.crash(t,114); s.mel([("tpt",0,0),("horn",-12,8),("vn1",0,2),("vn1f",12,-8),("aah",0,8)],t,A,106); s.pads(["aah","aah","aah","tbn","tbn"],t,CA,94,floor=50); s.pads(["organ","organ","organ"],t,CA,54,floor=55); s.bass("organ",t,CA,78,floor=36); s.bass("cb",t,CA,88); s.bass("tuba",t,CA,80,floor=33); s.arp("vaf",t,CA,72,"0 1 2 3 2 1 2 1",.25,floor=50,hold=.24); s.arp("cel",t,CA,54,STAR,.25,floor=60,hold=.8); s.timp(t,CA,92,"9.67",1); s.mel("tub",t,"eb5/4 bb4/4 | eb5/4 bb4/4 | eb5/4 bb4/4 | bb4/4 eb5/4",78); s.crash(t+16,104)
    t=144; s.crash(t,116); s.pads(["aah","aah","aah","tbn","tbn","vn1"],t,"Ab:2 Bb:2 Eb Eb",102,floor=52); s.bass("organ",t,"Ab:2 Bb:2 Eb Eb",80,floor=36); s.bass("cb",t,"Ab:2 Bb:2 Eb Eb",96); s.roll("timp",t+4,6,39,112,40); s.mel("tub",t+4,"eb5/4 | eb5/4",86); s.crash(t+4,118); go(s,"chron-maker",157,.66,5)
if __name__=="__main__":
    for k in sys.argv[1:]: globals()[k]()
