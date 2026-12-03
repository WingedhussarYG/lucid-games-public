package main

import (
	"bytes"
	"compress/gzip"
	"encoding/gob"
	"path/filepath"
	"testing"
)

func campaignGameFor(t *testing.T, campaign, title string) (*Game, *Mission) {
	t.Helper()
	for ci, c := range campData {
		if c.Name != campaign {
			continue
		}
		for mi, sc := range c.Ms {
			if sc.Title == title {
				m := buildMission(ci, mi)
				return NewGame(m.Settings(1)), m
			}
		}
	}
	t.Fatalf("missing %s / %s", campaign, title)
	return nil, nil
}

func TestCampaignRelationsAllMissions(t *testing.T) {
	missions, factions, neutral := 0, 0, 0
	for ci, c := range campData {
		for mi := range c.Ms {
			m := buildMission(ci, mi)
			s := m.Settings(1)
			g := &Game{S: s}
			for i, ps := range s.Players {
				g.P = append(g.P, &Player{ID: i, Team: ps.Team, Human: ps.Human})
			}
			g.setupDiplomacy()
			missions++
			for i, f := range m.facs {
				id := i + 1
				factions++
				if f.Stance == 2 {
					neutral++
				}
				for _, side := range g.P {
					if g.Allied(g.Human, side.ID) && (side.Diplomacy[id] != f.Stance || g.P[id].Diplomacy[side.ID] != f.Stance) {
						t.Fatalf("%s/%s: %s stance %d, want %d", c.Name, m.Title, f.Name, side.Diplomacy[id], f.Stance)
					}
				}
				if f.PeaceWith != "" {
					other := m.facPID(f.PeaceWith)
					if other <= 0 || g.P[id].Enemy(other) || g.P[other].Enemy(id) {
						t.Fatalf("%s: wrong local garrison for %s", m.Title, f.Name)
					}
				}
			}
			for _, o := range m.scn.Objs {
				if o.Kind == "defend" {
					if id := m.facPID(arg(o.Args, 0)); id > 0 && g.P[0].Enemy(id) {
						t.Fatalf("%s: hostile protect target %s", m.Title, o.Args[0])
					}
				}
			}
		}
	}
	t.Logf("%d campaigns, %d missions, %d faction declarations (%d neutral)", len(campData), missions, factions, neutral)
}

func TestCampaignProtectedLandmarks(t *testing.T) {
	for _, row := range [][3]string{
		{"아이유브 왕조의 성전", "예루살렘", "성묘 성당"},
		{"서고트의 로마 진군", "살라리아 문", "성 베드로 성당"},
		{"무로마치 막부", "오닌의 난", "꽃의 궁전"},
		{"카스티야 변경의 전쟁", "알메나르", "알메나르 성"},
		{"다키아 전쟁과 동방 원정", "얼어붙은 다뉴브", "모이시아 요새"},
		{"다키아 전쟁과 동방 원정", "얼어붙은 다뉴브", "니코폴리스 요새"},
		{"남이탈리아의 노르만 기사들", "가르가노 산의 순례자", "미카엘 성지"},
		{"에티오피아 회복 전쟁", "산 위의 황후", "데브레 다모"},
	} {
		t.Run(row[0]+"/"+row[2], func(t *testing.T) {
			g, m := campaignGameFor(t, row[0], row[1])
			b := g.byLabel(row[2])
			if b == nil || g.canAimAt(0, b) {
				t.Fatal("protected building missing/attackable")
			}
			for i, o := range m.scn.Objs {
				if o.Kind != "defend" || o.Args[0] != row[2] {
					continue
				}
				if why := m.objFailed(g, i); why != "" {
					t.Fatal(why)
				}
				if row[0] == "아이유브 왕조의 성전" {
					if g.canAimAt(m.facPID("예루살렘"), b) {
						t.Fatal("local guards attacking their own church")
					}
					hp := b.HP
					g.groundImpact58(&Projectile{TX: b.CX(), TY: b.CY(), Owner: 0, Splash: 2, St: &Stats{Atk: 1000}})
					if b.HP >= hp {
						t.Fatal("siege collateral did not reach church")
					}
				}
				g.removeQuiet(b)
				if m.objFailed(g, i) == "" {
					t.Fatal("retainers substituted for destroyed structure")
				}
				if o.Optional {
					g.Time = 601
					m.Tick(g, .05)
					if g.Over || m.Obj[i].Done {
						t.Fatal("lost optional church was credited or ended the mission")
					}
				}
				return
			}
			t.Fatal("missing defence objective")
		})
	}
}

func TestCampaignChangesOfSide(t *testing.T) {
	g, m := campaignGameFor(t, "아케메네스의 정복", "메디아의 멍에")
	pid := m.facPID("메디아 본군")
	harpagus := g.byLabel("하르파고스")
	if harpagus == nil || !g.canAimAt(0, harpagus) {
		t.Fatal("premature defection")
	}
	g.P[0].Age = 2
	g.Time = 2
	m.Tick(g, .05)
	if harpagus.Owner != 0 || harpagus.ScenarioOrigin != pid || !g.P[0].Enemy(m.facPID("엑바타나")) {
		t.Fatal("Media failed to join Cyrus")
	}
	g, m = campaignGameFor(t, "지브롤터 해협을 건너", "과달레테")
	w, r := m.facPID("위티자의 아들들"), m.facPID("로데리크의 대군")
	if g.P[w].Enemy(r) || g.P[w].Enemy(0) {
		t.Fatal("wings attacked before betrayal")
	}
	g.Time = 301
	m.Tick(g, .05)
	if !g.Allied(0, w) || !g.P[w].Enemy(r) || !g.P[r].Enemy(w) {
		t.Fatal("wrong side after defection")
	}
	to := m.target(g, "로데리크의 대군")
	sent := 0
	for _, e := range g.Ents {
		if e.Owner == w && e.Ord == OAttackMove && e.GoalX == to.X && e.GoalY == to.Y {
			sent++
		}
	}
	if sent == 0 {
		t.Fatal("no reinforcements marched on Roderic")
	}
	g, m = campaignGameFor(t, "빈란드 사가", "카를세프니")
	pid = m.facPID("스크렐링 교역지")
	initial := g.count(pid, func(e *Ent) bool { return e.T == EUnit })
	g.Time = 331
	m.Tick(g, .05)
	if g.P[0].Enemy(pid) || g.count(pid, func(e *Ent) bool { return e.T == EUnit }) != initial {
		t.Fatal("trade village sent a premature raid")
	}
	m.complete(g, m.objIndex("o2"))
	m.fireObj(g, "o2")
	if !g.P[0].Enemy(pid) || g.count(pid, func(e *Ent) bool { return e.T == EUnit }) <= initial {
		t.Fatal("scripted raid failed")
	}
	m.Tick(g, .05)
	first := g.count(pid, func(e *Ent) bool { return e.T == EUnit })
	g.Time += 29
	m.Tick(g, .05)
	if g.count(pid, func(e *Ent) bool { return e.T == EUnit }) != first {
		t.Fatal("early follow-up raid")
	}
	g.Time += 2
	m.Tick(g, .05)
	if g.count(pid, func(e *Ent) bool { return e.T == EUnit }) <= first {
		t.Fatal("follow-up raid missing after delayed betrayal")
	}

}

// Encode the real previous save schema, including the old enemy matrix and
// unlabeled entities, then enter through the same loader used by the game.
func loadAsLegacyCampaign(t *testing.T, g *Game, edit func(*SaveGame)) *Game {
	t.Helper()
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { DeleteSave(name) })
	path := filepath.Join(saveDir(), name)
	raw, err := storageRead(path)
	if err != nil {
		t.Fatal(err)
	}
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	var meta SaveMeta
	var s SaveGame
	dec := gob.NewDecoder(z)
	if err = dec.Decode(&meta); err != nil {
		t.Fatal(err)
	}
	if err = dec.Decode(&s); err != nil {
		t.Fatal(err)
	}
	z.Close()
	s.RulesRevision = 60
	edit(&s)
	var data bytes.Buffer
	zw := gzip.NewWriter(&data)
	enc := gob.NewEncoder(zw)
	if err = enc.Encode(meta); err != nil {
		t.Fatal(err)
	}
	if err = enc.Encode(s); err != nil {
		t.Fatal(err)
	}
	if err = zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err = storageWrite(path, data.Bytes()); err != nil {
		t.Fatal(err)
	}
	restored, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	return restored
}

func TestCampaignLegacyDiplomacy(t *testing.T) {
	g, m := campaignGameFor(t, "광개토대왕", ancientTexts56["GW04"].Title)
	pid := m.facPID("동쪽 숙신 마을")
	l := loadAsLegacyCampaign(t, g, func(s *SaveGame) {
		s.Players[0].Diplomacy[pid], s.Players[pid].Diplomacy[0] = 0, 0
	})
	if l.P[0].Diplomacy[pid] != 2 || l.P[pid].Diplomacy[0] != 2 {
		t.Fatal("historical neutral village was not restored")
	}
	g, m = campaignGameFor(t, "빈란드 사가", "카를세프니")
	m.fireObj(g, "o2")
	l = loadAsLegacyCampaign(t, g, func(s *SaveGame) {})
	if !l.P[0].Enemy(m.facPID("스크렐링 교역지")) {
		t.Fatal("legacy betrayal reverted")
	}
}

func TestCampaignAllStartsAndProtection(t *testing.T) {
	count, goals := 0, 0
	for ci, c := range campData {
		for mi := range c.Ms {
			m := buildMission(ci, mi)
			g := NewGame(m.Settings(1))
			count++
			for i, f := range m.facs {
				pid := i + 1
				if g.P[0].Diplomacy[pid] != f.Stance || g.P[pid].Diplomacy[0] != f.Stance {
					t.Errorf("%s/%s: %s start relation differs from the scenario", c.Name, m.Title, f.Name)
				}
			}
			for i, o := range m.scn.Objs {
				if o.Kind != "defend" {
					continue
				}
				goals++
				if m.Obj[i].Hidden {
					continue
				}
				if why := m.objFailed(g, i); why != "" {
					t.Errorf("%s/%s: already lost %s on load (%s)", c.Name, m.Title, o.Text, why)
				}
			}
		}
	}
	t.Logf("Started %d missions; checked %d defence objectives", count, goals)
}

func TestCampaignCivilianProtection(t *testing.T) {
	for _, r := range [][4]string{{"바이바르스", "안티오키아의 출구", "주민 피난 구역", "civilians"}, {"악비", "동정호의 양식", "호반 주민", "people"}} {
		g, m := campaignGameFor(t, r[0], r[1])
		pid := m.facPID(r[2])
		i := m.objIndex(r[3])
		for _, e := range g.Ents {
			if e.Owner == pid && e.IsVillager() {
				if g.canAimAt(0, e) {
					t.Fatal("hostile civilian", r[2])
				}
				g.removeQuiet(e)
			}
		}
		if !g.facAlive(pid) || m.objFailed(g, i) == "" {
			t.Fatal("empty buildings credited as civilians", r[2])
		}
	}
}

func TestCampaignPersistedChoices(t *testing.T) {
	g, m := ragnarGame59(t, 0, 1)
	m.run(g, []ScnAct{Betray("서쪽 해안 마을")})
	l := loadAsLegacyCampaign(t, g, func(s *SaveGame) {})
	if !l.P[0].Enemy(m.facPID("서쪽 해안 마을")) || l.P[0].Diplomacy[m.facPID("북쪽 해안 마을")] != 2 {
		t.Fatal("legacy raid choice reverted")
	}
	g, m = campaignGameFor(t, "아케메네스의 정복", "메디아의 멍에")
	l = loadAsLegacyCampaign(t, g, func(s *SaveGame) { s.ObjDone[m.objIndex("o1")] = true })
	if e := l.byLabel("하르파고스"); e == nil || e.Owner != 0 || !l.Flags["joined:메디아 본군"] {
		t.Fatal("old failed defection not repaired")
	}
}
