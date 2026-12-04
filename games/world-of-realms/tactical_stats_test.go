package main

import (
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"
)

// 컴퓨터끼리 여러 판을 돌려 통계를 낸다(판 길이, 끝난 방식, 역전). TAC_STATS=1 일 때만.
// TAC_STATS_SHARD=i/n 으로 나눠 돌릴 수 있다.
func TestTacticalStats(t *testing.T) {
	if os.Getenv("TAC_STATS") == "" {
		t.Skip("set TAC_STATS=1")
	}
	shard, shards := 0, 1
	fmt.Sscanf(os.Getenv("TAC_STATS_SHARD"), "%d/%d", &shard, &shards)
	seeds := 3
	if v, err := strconv.Atoi(os.Getenv("TAC_STATS_SEEDS")); err == nil {
		seeds = v
	}
	n := 0
	for mi := 0; mi < 4; mi++ {
		for si := 0; si < seeds; si++ {
			for _, cfg := range [][3]int{{120, 2, 2}, {144, 3, 3}} {
				n++
				if n%shards != shard {
					continue
				}
				size, d0, d1 := cfg[0], cfg[1], cfg[2]
				seed := int64(1000 + mi*100 + si*7 + size)
				g := tacGame(tmap(mi), size, seed, d0, tcv(mi+si), tcv(mi+si*3+2))
				g.P[1].AI.Diff = d1
				start := time.Now()
				t0, t1 := teamOf(g.P[0]), teamOf(g.P[1])
				maxLead := [2]float64{} // 각 편이 가장 크게 앞선 점수 차
				leadChanges, leader := 0, -1
				assaultT := 0.0
				hqMin := [2]float64{1, 1}
				last := 0.0
				for g.Time < 5400 && !g.Over {
					g.Update(0.05)
					if g.Time-last < 2 {
						continue
					}
					last = g.Time
					d := g.Tac.Score[t0] - g.Tac.Score[t1]
					if d > maxLead[0] {
						maxLead[0] = d
					}
					if -d > maxLead[1] {
						maxLead[1] = -d
					}
					now := leader
					if d > 15 {
						now = 0
					} else if d < -15 {
						now = 1
					}
					if now != leader {
						if leader >= 0 {
							leadChanges++
						}
						leader = now
					}
					as := false
					for _, sq := range g.Tac.Squads {
						if sq.job == tacJobAssault {
							as = true
						}
					}
					if as {
						assaultT += 2
					}
					for i := 0; i < 2; i++ {
						if hq := g.tacHQ(i); hq != nil {
							if f := hq.HP / hq.St.HP; f < hqMin[i] {
								hqMin[i] = f
							}
						} else {
							hqMin[i] = 0
						}
					}
				}
				w := -1
				if g.Over && g.Winner == t0 {
					w = 0
				} else if g.Over && g.Winner == t1 {
					w = 1
				}
				how, behind := "none", 0.0
				if w >= 0 {
					how = "hq" // 진 편은 건물이 모두 사라지므로 점수로 가린다
					if g.Tac.Score[teamOf(g.P[1-w])] <= 0 {
						how = "score"
					}
					behind = maxLead[1-w]
				}
				fmt.Printf("TACSTAT map=%s size=%d seed=%d diff=%d/%d time=%.0f winner=%d how=%s behind=%.0f leadchg=%d assault=%.0f hqmin=%.2f/%.2f tiers=%d/%d score=%.0f/%.0f kills=%d/%d real=%.1f\n",
					tmap(mi), size, seed, d0, d1, g.Time, w, how, behind, leadChanges, assaultT, hqMin[0], hqMin[1], g.P[0].Age, g.P[1].Age,
					g.Tac.Score[t0], g.Tac.Score[t1], g.P[0].Kills, g.P[1].Kills, time.Since(start).Seconds())
			}
		}
	}
}

// 기존 모드와 캠페인이 그대로인지: 정해진 시간 뒤의 상태 요약값을 찍는다. TAC_HASH=1 일 때만.
// 전술 전투를 고치기 전의 소스로 만든 시험 실행 파일과 출력을 견준다.
func TestClassicStateHash(t *testing.T) {
	if os.Getenv("TAC_HASH") == "" {
		t.Skip("set TAC_HASH=1")
	}
	sum := func(g *Game) string {
		h := uint64(1469598103934665603)
		add := func(s string) {
			for i := 0; i < len(s); i++ {
				h = (h ^ uint64(s[i])) * 1099511628211
			}
		}
		for _, e := range g.Ents {
			add(fmt.Sprintf("%d %d %d %.6f %.6f %.6f %v %d|", e.ID, e.T, e.Owner, e.X, e.Y, e.HP, e.Dead, e.Ord))
		}
		for _, p := range g.P {
			add(fmt.Sprintf("%.6f %.6f %.6f %.6f %d %d %d|", p.Res[0], p.Res[1], p.Res[2], p.Res[3], p.Age, p.Kills, p.Lost))
		}
		add(fmt.Sprint(g.rng.Int63()))
		return fmt.Sprintf("%016x ents=%d", h, len(g.Ents))
	}
	for i, m := range gameModes {
		if m.Key == "tactical" {
			continue
		}
		g := NewGame(Settings{Mode: m.Key, MapType: tmap(i), MapSize: 120, Seed: int64(500 + i), Difficulty: 2,
			Players: []PlayerSetup{{CivKey: tcv(i)}, {CivKey: tcv(i + 3), Color: 1}, {CivKey: tca(i), Color: 2}}})
		for g.Time < 360 && !g.Over {
			g.Update(0.05)
		}
		fmt.Printf("CLASSICHASH mode=%s t=%.0f %s\n", m.Key, g.Time, sum(g))
	}
	for ci := 0; ci < len(campData); ci += 5 {
		g := NewGame(buildMission(ci, 0).Settings(1))
		for i := 0; i < 20*90; i++ {
			g.Update(0.05)
		}
		fmt.Printf("CLASSICHASH campaign=%d t=%.0f %s\n", ci, g.Time, sum(g))
	}
}
