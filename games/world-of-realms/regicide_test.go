package main

import "testing"

func TestRegicideKingStart(t *testing.T) {
	g := NewGame(Settings{Mode: "regicide", MapType: "aruen_plain", MapSize: 96, Seed: 9,
		Players: []PlayerSetup{{CivKey: "francia", Human: true}, {CivKey: "england", Color: 1}}})
	for _, p := range g.P {
		var king *Ent
		for _, e := range g.Ents {
			if e.King && e.Owner == p.ID {
				king = e
			}
		}
		if king == nil {
			t.Fatalf("player %d has no king", p.ID)
		}
		host := g.E(king.In)
		if p.Human {
			// 사람 플레이어의 왕은 성 밖에서 시작하고 직접 조종한다
			if host != nil {
				t.Fatalf("human king should start outside (in=%d)", king.In)
			}
			continue
		}
		if host == nil || host.BK != BCastle {
			t.Fatalf("player %d king not in castle at start (in=%d)", p.ID, king.In)
		}
		// 성이 무너지면 다른 건물로 숨는다
		g.kill(host, -1)
		g.rebuildGrid()
		if king.In != 0 || king.Dead {
			t.Fatalf("king not ejected from destroyed castle (in=%d dead=%v)", king.In, king.Dead)
		}
		runUntil(g, 90, func() bool { return king.In != 0 || king.Dead })
		if king.Dead {
			t.Fatalf("player %d king died", p.ID)
		}
		if b := g.E(king.In); b == nil || b.T != EBuilding {
			t.Errorf("player %d king did not hide (ord %d at %.1f,%.1f)", p.ID, king.Ord, king.X, king.Y)
		}
	}
}
