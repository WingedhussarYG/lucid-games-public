package main

import (
	"fmt"
	"math"
)

// 동부 전선 작전. 같은 전투라도 지휘관이 맡은 역할과 결산이 다르다.
// 장 번호는 표시 순서다. 시나리오 이름은 저장 파일과 언어에 따라 바뀔 수 있다.
func configureEast(ci, ch int, s *Scn) {
	objective := func(id, text string) {
		for _, p := range s.Objs {
			if p.ID == id {
				p.Kind, p.Text, p.Args = "event", text, nil
				return
			}
		}
	}
	guide := func(goal string, tips ...string) {
		if len(s.Brief) > 1 {
			s.Brief = s.Brief[:1]
		}
		s.Brief = append(s.Brief, goal)
		s.Guide = append([]string{goal}, tips...)
	}
	remove := func(kind string, arg0 string) {
		keep := s.Evs[:0]
		for _, ev := range s.Evs {
			if ev.Trig != kind || arg(ev.Args, 0) != arg0 {
				keep = append(keep, ev)
			}
		}
		s.Evs = keep
	}
	switch ci*100 + ch {
	case 2804:
		s.Tip("표시된 돌격로를 가로질러 울타리를 세우세요. 양쪽을 막고 틈을 남기면 코끼리가 몰립니다. 중앙까지 막으면 서쪽으로 돌아갑니다.")
	case 2903:
		s.Opt("well", "퇴각로가 될 우물에 병력 2기를 8초간 배치", "event").Tip("동쪽 우물에는 두 기만 남겨도 됩니다. 우물 위치를 기록해 두면 다음 해의 피란길이 짧아집니다.")
	case 2904:
		s.Objs[1].Text = "12분 방어 후 찬드 바르다이를 아지메르 또는 확보한 우물로 호송"
		s.Tip("남쪽 길은 언제나 열려 있습니다. 지난 전투에서 우물을 확보했다면 동쪽 길도 쓸 수 있습니다.")
	case 3001:
		remove("obj", "o1")
		s.On("o1", Say("가자 마다", "폐하, 이곳에 머무십시오. 마을의 창병들에게 뜻을 묻겠습니다."))
		s.Obj("guard", "바단데르의 창병들에게 임무 내리기", "event").Then("o1")
		guide("왕을 피신시키고 마을 창병의 임무를 정한 뒤 라 쿠티를 쓰러뜨려라.", "왕이 숨은 뒤 45초가 지나면 추격대가 마을로 향합니다. 마을에 남은 창병은 주민들의 도움으로 부상을 치료합니다.")
	case 3103:
		remove("obj", "o1")
		s.Obj("pact", "남쪽 항구에서 촐라 원군의 편성 결정", "event").Then("o1")
		s.Objs[1].Text = "탐브랄링가의 중심 회당 파괴 또는 촐라 함대로 보급선 봉쇄"
		s.Objs[1].After = "pact"
		guide("촐라 사절단을 항구로 보낸 뒤 육군으로 중심 회당을 치거나 바닷길을 끊어 항복을 받아라.", "육군을 선택하면 금 600과 보병이 합류합니다. 해군을 선택하면 금을 받지 않는 대신 전선을 빌립니다.", "해상 보급로에 아군 함선 2척을 45초 동안 유지하세요. 함대를 잃어도 지상 공격으로 이길 수 있습니다.")
	case 3205:
		s.Tip("15분부터 낮은 여울이 잠깁니다. 사석포를 미리 보내세요. 후속 부대는 임시 선착장에서 나룻배로 건넙니다.")
	case 3301:
		s.Tip("표시된 두 봉화대 중 한 곳에 1기를 보내세요. 4분 전에 불을 올리면 추격대가 갈리고, 그 뒤에는 한쪽으로 오래 몰립니다.")
	case 3404:
		s.Tip("수레 방벽 양쪽의 목책을 먼저 세우세요. 중앙을 열어 두면 기병이 출격하고, 닫으면 후방 포수가 보호됩니다.")
	case 3502:
		s.Objs[1].Text = "팔라의 성을 무너뜨리거나 갠지스의 물을 싣고 귀환하기"
		guide("칼링가를 통과해 팔라의 성을 점령하거나 갠지스의 물을 실은 배를 되돌려 보내라.", "취수선이 물을 길을 때는 8초간 강가에 정박하세요. 배가 침몰해도 공성전으로 승리할 수 있습니다.")
	case 3602:
		s.Tip("표시한 마을 반경 9칸에 수도원을 세우면 각각 의무병, 통역의 정보, 식량을 얻습니다. 지원은 제국의 정점까지 이어집니다.")
	case 3604:
		s.Tip("날란다에서 후원한 마을이 의무병을 파견하거나 식량과 적진 정보를 보냅니다.")
	case 3702:
		remove("obj", "o1")
		s.Objs[0].Text = "유리의 항복을 받거나 전투에서 제압"
		s.Objs[1].Text = "유리를 국경으로 호송하거나 반란군 중심 회당 점령"
		guide("다친 유리의 항복을 받아 추방하거나 반란군의 본거지를 무너뜨려라.", "항복을 받으면 유리를 호위병 2기와 함께 국경으로 보내세요. 반란군이 중립으로 돌아서며 성읍을 보존합니다.")
	case 3803:
		s.Opt("sortie", "출격해 충차를 파괴하고 수비대 복귀", "event").Tip("공성대가 접근할 때만 성문을 열 수 있습니다. 출격한 병사 2기를 후속 공격 전에 돌려보내세요.")
	case 3901:
		for i, t := range []string{"샤믈루 후미에서 2기로 18초간 엄호", "갇힌 우스타질루 척후를 구해 부족에 인도", "루믈루 집결지에 3기를 두고 30초 수비"} {
			objective(eastID(i), t)
		}
		remove("obj", "o3")
		s.On("o3", Join("루믈루 부족"))
		s.Ending = "에르진잔에 세 부족의 깃발이 나란히 섰다."
		guide("세 부족이 청한 일을 해내고 에르진잔에서 합류하라.", "어느 부족부터 도와도 됩니다. 후위와 집결지에는 적보다 많은 병력을 두세요. 부족을 도우면 그 부족의 병력을 직접 지휘합니다.", "척후가 쓰러지면 생존자를 다시 찾을 수 있습니다. 척후가 이동하는 동안 우스타질루까지 호위하세요.")
	case 3904:
		remove("obj", "o1")
		s.On("o1", Attack("샤이바니의 우즈베크군"))
		s.Tip("다리까지 적 기병을 유인하되 척후와는 거리를 벌리세요. 적에게 들켰다면 다리에서 병력 3기로 20초 동안 버티세요.")
	case 4001:
		s.Obj("vol", "탁현에 한 사람을 남기고 다른 두 사람으로 의병 모집", "event")
		s.Tip("표시한 향리로 세 의형제 중 두 명을 보내고 한 명은 본진을 지키세요. 지체하면 황건적이 성문에 몰려옵니다.")
	case 4003:
		objective("o1", "나룻배로 유비를 강하에 보내기")
		objective("o2", "조운을 나룻배 또는 여울로 보내 아두 구출")
		guide("한 척의 나룻배로 가솔을 구하라. 다리를 끊으면 조운은 얕은 여울을 찾아야 한다.", "먼저 나루에 도착한 사람부터 배를 탑니다. 한 번 쓴 배가 돌아오기까지 20초가 걸립니다.", "다리를 끊으면 추격이 더뎌지지만 조운은 동쪽 여울을 거쳐야 합니다.")
	case 4004:
		s.Evs = nil
		s.Objs = nil
		s.UnitsS = "uu:10 spear:6 transport:3 galley:6"
		s.Obj("rescue", "북안에서 피란민 세 무리를 배에 태워 남안에 인도", "event").
			Obj("chase", "화용도에 아군 4기를 모아 조조의 퇴로 차단", "event").
			At(150, Say("제갈량", "동남풍이 불어옵니다. 오군이 불을 놓는 동안 백성을 구하십시오."))
		guide("오군이 불을 놓는 동안 피란민을 건네고 화용도의 길목을 차지하라.", "수송선 한 척에 피란민 한 무리가 탑니다. 북안과 남안을 왕복하세요. 병력이 탄 배는 피란민을 태우지 못합니다.", "남안에서 배를 보충할 수 있습니다. 남은 수송선으로 병력을 건너보내 화용도를 지키세요.")
	case 4101:
		s.Tip("살아남은 황보숭의 관군은 다음 전투에서 헌제의 길을 정찰합니다.")
	case 4102:
		s.Tip("정찰대가 허창의 길을 밝힙니다. 앞서 지켜 낸 관군이 많을수록 정찰대도 늘어납니다.")
	case 4103:
		remove("obj", "o1")
		s.Obj("food", "오소의 군량을 소각하거나 수레로 반출", "event").Then("o1")
		s.Tip("소각하면 원소의 다음 출격이 늦어집니다. 군량 수레를 본진까지 지키면 식량을 얻지만 수레가 적에게 넘어가면 남은 곡식으로 적이 기병을 더 보냅니다.")
	case 4104:
		s.Tip("마구간 세 곳에 병력을 보내 교대마를 확보하면 다음 장에서 추격을 늦출 수 있습니다.")
	case 4105:
		s.Tip("조운과 장비의 매복에서 교대마를 쓸 수 있습니다. 말이 없으면 후위를 남기거나 장비를 버리세요.")
	case 4201:
		s.Obj("records", "우물과 문서고를 동시에 지켜 화재 진압 후 옥새 공개", "event")
		s.Tip("우물과 문서고에 각각 1기를 두고 20초간 불을 끄세요. 옥새를 먼저 보여 준 사람에 따라 귀환길의 원군이 달라집니다.")
	case 4202:
		s.Evs = nil
		s.Objs = nil
		s.Obj("tax", "강동의 조세 창고와 수운을 함께 90초간 유지", "event")
		guide("유요·왕랑 중 한쪽과 휴전하거나 엄백호의 산길을 막고 조세와 수운을 유지하라.", "휴전하면 상대가 수운을 지켜 줍니다. 독자 노선에서는 산길에 2기를 배치한 뒤 나루에도 2기를 남기세요.", "조세 창고에는 적보다 많은 병사 2기 이상이 필요합니다. 길을 빼앗기면 다시 지켜야 합니다.")
	case 4204:
		remove("time", "240")
		s.Objs[0].Text = "황개의 연쇄 화공 성공 또는 조조의 선착장 파괴"
		guide("황개의 항복선을 들키지 않고 접근시켜 동남풍에 불을 놓거나 조조의 선착장을 무너뜨려라.", "항복선이 적 선단에 닿을 때 호위선 1척 이상과 6~14칸을 띄우세요. 동남풍은 90초마다 마지막 30초간 붑니다.", "들키면 갈고리로 적선을 나포하세요. 가까이 붙은 아군 함선 2척이 필요합니다.")
	case 4307:
		objective("o3", "두 장수를 설득한 뒤 도하 준비를 마치고 이성계를 의주로 보내기")
		s.Tip("조민수를 먼저 설득하면 나룻배가 많고 배극렴을 먼저 설득하면 후위가 강합니다. 도하 준비가 끝나면 의주로 가세요.")
	case 4403:
		objective("o1", "썰물에 닛타 요시사다를 이나무라가사키 샛길로 보내기")
		s.Tip("120초마다 40초 동안 물이 빠집니다. 그 전에 적을 유인하거나 충차를 보충하세요.")
	case 4504:
		s.Tip("감합선을 호위해 영파항에 도착하면 금 1,800을 받습니다. 시장 근처에 병력 2기를 남기면 15초마다 금 90을 얻습니다.")
	case 4607:
		objective("o2", "이완이 함선을 규합해 북 신호를 120초간 유지")
		guide("시마즈의 선착장을 파괴한 뒤 이완이 대장의 북을 이어받아라.", "이완 가까이에 다른 배 2척을 모으세요. 대열이 깨지면 처음 북을 울린 자리로 돌아가 신호를 이으세요. 신호가 이어지면 명 수군이 퇴로를 차단합니다.")
	case 4705:
		s.Opt("scout", "전령과 함께 정찰병을 서쪽 끝으로 호송", "event")
		s.Tip("혼노지 정찰병을 전령과 함께 탈출시키면 다음 전투에서 덴노잔 샛길이 드러납니다.")
	case 4706:
		s.Tip("전령과 함께 정찰병이 탈출했다면 덴노잔으로 오르는 샛길을 먼저 확인할 수 있습니다.")
	case 4803:
		s.Tip("공격 사이에 소형선으로 적 누선을 표시된 얕은 수역으로 끌어들이세요. 선체를 돌리기 어려워진 누선의 옆으로 빠질 수 있습니다.")
	}
}

func eastID(index int) string { return "o" + itoa(index+1) }
func eastNear(e *Ent, p fpt, r float64) bool {
	return e != nil && e.Alive() && e.In == 0 && math.Hypot(e.CX()-p.X, e.CY()-p.Y) <= r
}
func eastMine(g *Game, e *Ent) bool {
	return e.Owner == g.Human && e.T == EUnit && e.Alive() && e.In == 0
}
func eastPos(o *operation, p fpt) string {
	return fmt.Sprintf("%.6f,%.6f", p.X/float64(o.g.Map.W), p.Y/float64(o.g.Map.H))
}
func eastLand(o *operation, key, at string) string {
	if o.v[key+"X"] == 0 {
		p := o.at(at)
		x, y, ok := o.g.landNear(int(p.X), int(p.Y), o.g.Map.W)
		if !ok {
			return at
		}
		o.v[key+"X"], o.v[key+"Y"] = float64(x)+.5, float64(y)+.5
	}
	return eastPos(o, fpt{o.v[key+"X"], o.v[key+"Y"]})
}

// Pick two different, navigable berths on the same open body of water.
// A port is an interaction radius, not the footprint of the nearby dock.
func eastPorts(o *operation, a, b string) (string, string) {
	v, m := o.v, o.g.Map
	if v["seaAX"] == 0 {
		x, y := o.at(a), o.at(b)
		comps, sizes := o.g.waterComps()
		home := int32(0)
		for _, e := range o.g.Ents {
			if eastMine(o.g, e) && e.IsShip() && m.In(int(e.X), int(e.Y)) {
				id := comps[m.I(int(e.X), int(e.Y))]
				if sizes[id] > sizes[home] {
					home = id
				}
			}
		}
		if home == 0 {
			for i, s := range sizes {
				if s > sizes[home] {
					home = int32(i)
				}
			}
		}
		if home == 0 {
			return "", ""
		}
		pick := func(p fpt, avoid *fpt) fpt {
			best := math.Inf(1)
			out := fpt{}
			for i, id := range comps {
				if id != home {
					continue
				}
				tx, ty := i%m.W, i/m.W
				if !m.Passable(tx, ty, true) {
					continue
				}
				pos := fpt{float64(tx) + .5, float64(ty) + .5}
				d := math.Hypot(pos.X-p.X, pos.Y-p.Y)
				if avoid != nil {
					d += math.Max(0, 22-math.Hypot(pos.X-avoid.X, pos.Y-avoid.Y)) * 8
				}
				if d < best {
					best, out = d, pos
				}
			}
			return out
		}
		p := pick(x, nil)
		q := pick(y, &p)
		if p.X == 0 || math.Hypot(p.X-q.X, p.Y-q.Y) < 15 {
			return "", ""
		}
		v["seaAX"], v["seaAY"], v["seaBX"], v["seaBY"] = p.X, p.Y, q.X, q.Y
	}
	return eastPos(o, fpt{v["seaAX"], v["seaAY"]}), eastPos(o, fpt{v["seaBX"], v["seaBY"]})
}
func eastShip(o *operation, key, at, label string) *Ent {
	if at == "" {
		return nil
	}
	p := o.at(at)
	x, y, ok := o.g.Map.FreeNear(int(p.X), int(p.Y), true)
	if !ok {
		return nil
	}
	e := o.g.SpawnUnit(o.g.Human, unitKeys[key], float64(x)+.5, float64(y)+.5)
	if e != nil {
		e.Label = label
	}
	return e
}
func eastShips(o *operation, at string, r float64) int {
	p := o.at(at)
	n := 0
	for _, e := range o.g.Ents {
		if eastMine(o.g, e) && e.IsShip() && eastNear(e, p, r) {
			n++
		}
	}
	return n
}
func eastMove(g *Game, e *Ent, p fpt) {
	if e == nil || e.Dead || e.In != 0 || e.IsShip() {
		return
	}
	if x, y, ok := g.landNear(int(p.X), int(p.Y), 24); ok {
		e.X, e.Y = float64(x)+.5, float64(y)+.5
		e.Path, e.Ord, e.Tgt, e.Moving = nil, OIdle, 0, false
	}
}
func eastDirect(o *operation, fac string, at string, maxN int, move bool) int {
	p := o.at(at)
	pid := o.m.facPID(fac)
	n := 0
	for _, e := range o.g.Ents {
		if e.Owner != pid || e.Dead || !e.IsMilitary() || e.In != 0 || e.Hero {
			continue
		}
		if move {
			o.g.CmdMove(e, p.X, p.Y)
		} else {
			o.g.CmdAttackMove(e, p.X, p.Y)
		}
		n++
		if n >= maxN {
			break
		}
	}
	return n
}
func eastLock(o *operation, key string, ok bool, seconds float64) bool {
	if !ok {
		delete(o.v, key)
		return false
	}
	if _, started := o.v[key]; !started {
		o.v[key] = o.t
	}
	return o.t-o.v[key] >= seconds
}
func eastWeak(o *operation, pid int, secs float64) {
	for _, e := range o.g.Ents {
		if !e.Dead && e.Owner == pid && e.IsMilitary() {
			e.ScenarioSlowUntil = math.Max(e.ScenarioSlowUntil, o.t+secs)
		}
	}
}

// Frontage is measured across the advance axis. A disconnected fence at
// the rear never counts as a block or a firing gap at the front.
func eastFront(o *operation, enemy string) (string, string, string) {
	p, b := o.at("home"), o.at(enemy)
	dx, dy := b.X-p.X, b.Y-p.Y
	d := math.Max(1, math.Hypot(dx, dy))
	dx, dy = dx/d, dy/d
	pos := func(cross float64) string {
		a := math.Min(11, d*.48)
		return eastPos(o, fpt{p.X + a*dx - cross*dy, p.Y + a*dy + cross*dx})
	}
	return pos(-5), pos(0), pos(5)
}
func eastBarrage(o *operation) {
	g := o.g
	name := "투글루크 군대"
	if o.ci == 34 {
		name = "로디 왕조의 대군"
	}
	a, b, c := eastFront(o, name)
	var blocks [3]int
	for i, at := range []string{a, b, c} {
		p := o.at(at)
		for _, e := range g.Ents {
			if e.Owner == g.Human && e.T == EBuilding && e.Built && isWallK(e.BK) && eastNear(e, p, 3) {
				blocks[i]++
			}
		}
	}
	closed := blocks[1] >= 3
	wings := blocks[0] >= 2 && blocks[2] >= 2
	if !wings || !closed {
		for i, loc := range []string{a, b, c} {
			if blocks[i] < 2 || i == 1 && blocks[i] < 3 {
				o.mark("wall"+itoa(i), loc, []string{"좌익 목책", "돌격로", "우익 목책"}[i])
			}
		}
	}
	o.status(Tf("목책 배치　좌 %d/2　중앙 %d/3　우 %d/2", blocks[0], blocks[1], blocks[2]))
	if !wings {
		return
	}
	if o.ci == 34 {
		if closed {
			for _, e := range g.Ents {
				if !eastMine(g, e) || !eastNear(e, o.at("home"), 20) || !(e.U.ID == 5 || e.U.ID == 36 || e.U.ID == 280) {
					continue
				}
				e.HP = math.Min(e.St.HP, e.HP+1)
				e.RallyUntil57 = o.t + 2
			}
			if o.once("cover") {
				o.say("방벽이 지켜 주는 포수들이 전열을 고칩니다.")
			}
		} else if g.countKind(g.Human, BPalisade)+g.countKind(g.Human, BWall) >= 12 && o.once("counter") {
			p := o.at(b)
			target := o.at(name)
			for _, e := range g.spawnGroup(g.Human, unitID(g.P[g.Human].Civ, "knight"), 6, int(p.X), int(p.Y)) {
				g.CmdAttackMove(e, target.X, target.Y)
			}
			o.say("수레 사이로 예비 기병이 출격합니다.")
		}
		return
	}
	if o.t < 300 || !o.once("charge") {
		return
	}
	p := o.at(b)
	if closed {
		p = o.at(a)
		p.X = math.Max(2, p.X-17)
		o.say("투글루크의 코끼리가 서쪽으로 돌아갑니다. 적진이 비었습니다.")
	} else {
		o.say("좁은 통로에 코끼리가 몰립니다. 궁수에게 집중 사격을 명했습니다.")
		for _, e := range g.Ents {
			if eastMine(g, e) && e.U.Rng > 2 {
				e.RallyUntil57 = o.t + 65
			}
		}
	}
	for _, e := range g.Ents {
		if e.Owner == o.m.facPID(name) && e.IsMilitary() && !e.Dead && e.In == 0 && e.U.ID == unitID(g.P[e.Owner].Civ, "elephant") {
			if closed {
				g.CmdMove(e, p.X, p.Y)
			} else {
				g.CmdAttackMove(e, p.X, p.Y)
				e.ScenarioSlowUntil = o.t + 25
			}
		}
	}
}
func eastChola(o *operation) {
	if !o.done("o1") || o.done("o2") {
		return
	}
	if !o.done("pact") {
		switch o.choice("aid", "촐라 왕이 두 가지 군사 원조를 제안했습니다.", "금 600과 보병", "보급선 봉쇄 함대") {
		case 1:
			o.act(Gift(0, 0, 600, 0), Reinforce("pike:6 xbow:5", "0.45,0.66"))
			o.complete("pact")
		case 2:
			a, _ := eastPorts(o, "남쪽 항구", "탐브랄링가")
			if a == "" {
				o.say("항로가 막혀 함대를 돌려보내고 육군을 받습니다.")
				o.act(Gift(0, 0, 600, 0), Reinforce("pike:6 xbow:5", "0.45,0.66"))
			} else {
				o.v["fleet"] = 1
				for i := 1; i <= 7; i++ {
					eastShip(o, "waroar", a, "촐라 전선 "+itoa(i))
				}
				o.say("촐라 수군이 합류했습니다. 보급로에 두 척을 남기십시오.")
			}
			o.complete("pact")
		}
	}
	if o.v["fleet"] != 1 {
		return
	}
	_, b := eastPorts(o, "남쪽 항구", "탐브랄링가")
	o.mark("strait", b, "해상 보급로")
	n := eastShips(o, b, 7)
	if eastLock(o, "naval", n >= 2, 45) {
		o.act(CutSupply("탐브랄링가"), MakeAlly("탐브랄링가"))
		o.say("군량이 끊긴 탐브랄링가가 무기를 내려놓았습니다.")
		o.complete("o2")
		return
	}
	held := 0
	if n >= 2 {
		held = int(o.t - o.v["naval"])
	}
	o.status(Tf("함선 %d/2척　봉쇄 %d/45초", n, held))
	if held >= 12 && o.once("breakout") {
		o.act(Wave("탐브랄링가", "galley:3", b))
	}
}
func eastMonsoon(o *operation) {
	g := o.g
	p, q := o.at("home"), o.at("아유타야")
	dx, dy := q.X-p.X, q.Y-p.Y
	d := math.Max(1, math.Hypot(dx, dy))
	dx /= d
	dy /= d
	route := func(along float64) string { return eastPos(o, fpt{p.X + dx*along, p.Y + dy*along}) }
	at := route(d * .5)
	if o.t < 900 {
		o.mark("ford", at, "잠길 여울")
		return
	}
	if o.once("flood") {
		mid := o.at(at)
		// Clear any caught units onto the bank they came closest to. Existing
		// buildings remain on dry ground and vessels stay afloat.
		for x := int(mid.X) - 12; x <= int(mid.X)+12; x++ {
			for y := int(mid.Y) - 12; y <= int(mid.Y)+12; y++ {
				if !g.Map.In(x, y) {
					continue
				}
				i := g.Map.I(x, y)
				a, b := float64(x)+.5-mid.X, float64(y)+.5-mid.Y
				if g.Map.Occ[i] == 0 && math.Abs(a*dx+b*dy) < 1.6 && math.Abs(a*dy-b*dx) < 11 {
					g.Map.T[i] = TWater
				}
			}
		}
		for _, e := range g.Ents {
			if e.Dead || e.T != EUnit || e.In != 0 || e.IsShip() {
				continue
			}
			if g.Map.At(int(e.X), int(e.Y)) == TWater {
				eastMove(g, e, fpt{e.X, e.Y})
			}
		}
		o.say("여울이 잠겼습니다. 임시 선착장에 모이면 15초마다 5기씩 건넙니다.")
	}
	a := eastLand(o, "pier", route(d*.5-6))
	b := eastLand(o, "landing", route(d*.5+6))
	o.mark("pier", a, "임시 선착장")
	o.mark("landing", b, "강 건너")
	if o.t < o.v["ferry"] {
		return
	}
	n := 0
	for _, e := range g.Ents {
		if eastMine(g, e) && !e.IsShip() && eastNear(e, o.at(a), 4) && !e.IsVillager() {
			eastMove(g, e, o.at(b))
			n++
			if n == 5 {
				break
			}
		}
	}
	if n > 0 {
		o.v["ferry"] = o.t + 15
	}
}
func eastTribes(o *operation) {
	g, v := o.g, o.v
	for i, part := range []struct {
		tag, at, name string
		need          int
		dur           float64
	}{
		{"o1", "샤믈루 부족", "후위 엄호", 2, 18},
		{"o2", "0.40,0.57", "척후 구출", 1, 0},
		{"o3", "루믈루 부족", "집결지 사수", 3, 30},
	} {
		if o.done(part.tag) {
			continue
		}
		loc := part.at
		if i == 1 {
			loc = eastLand(o, "lost", loc)
			if v["rescued"] != 0 {
				e := g.byLabel("우스타질루 척후")
				if e == nil || e.Owner != g.Human {
					v["rescued"] = 0
					o.say("남은 척후를 다시 찾으십시오.")
					continue
				}
				o.mark("esc", "우스타질루 부족", "척후 귀환")
				o.mark("scout", "우스타질루 척후", "구출한 척후")
				if eastNear(e, o.at("우스타질루 부족"), 8) {
					o.complete(part.tag)
				}
				continue
			}
		}
		n := o.count(loc, 8)
		ok := n >= part.need && n > o.foes(loc, 8)
		if n > 0 && i != 1 && o.once("chase"+part.tag) {
			spot := o.at(loc)
			pid := o.m.facPID("악코윤루 순찰대")
			wave := g.spawnGroup(pid, unitID(g.P[pid].Civ, "archer"), i+2, int(spot.X)+10, int(spot.Y)-9)
			for _, e := range wave {
				g.CmdAttackMove(e, spot.X, spot.Y)
			}
		}
		if eastLock(o, "guard"+part.tag, ok, part.dur) {
			if i == 1 {
				if e := o.unit("scout", loc, "우스타질루 척후"); e != nil {
					v["rescued"] = 1
					dest := o.at("우스타질루 부족")
					g.CmdMove(e, dest.X, dest.Y)
					o.say("정찰병이 살아 있습니다. 본대로 돌아갈 때까지 호위해 주십시오.")
				}
			} else {
				o.complete(part.tag)
				// An allied patrol may already have been wiped out before arrival.
				if g.count(g.Human, func(e *Ent) bool { return e.ScenarioOrigin == i+1 && e.IsMilitary() }) == 0 {
					o.act(Reinforce([]string{"knight:4", "mountedbow:4", "archer:4"}[i], o.m.facs[i].At))
				}
			}
			continue
		}
		msg := part.name
		if ok {
			msg += " " + itoa(int(math.Ceil(part.dur-(o.t-v["guard"+part.tag])))) + "초"
		}
		o.mark(part.tag, loc, msg)
	}
}
func tickEast(o *operation) {
	g, v, t := o.g, o.v, o.t
	switch o.ci*100 + o.ch {
	case 2804, 3404:
		eastBarrage(o)
	case 2903:
		a := eastLand(o, "well", "0.65,0.3")
		if !o.done("well") {
			o.mark("well", a, "동쪽 우물")
			if o.hold("secure", a, 6, 2, 8) {
				o.complete("well")
				o.remember("well", 1)
			}
		}
	case 2904:
		o.mark("south", "0.4,0.4", "아지메르")
		if o.past("well") > 0 {
			a := eastLand(o, "well", "0.65,0.3")
			o.mark("well", a, "우물 퇴각로")
			if o.done("o1") && eastNear(g.byLabel("찬드 바르다이"), o.at(a), 8) {
				o.complete("o2")
			}
		}
	case 3001:
		if !o.done("o1") {
			return
		}
		if o.once("hide") {
			v["hunt"] = t + 45
		}
		if !o.done("guard") {
			switch o.choice("spear", "바단데르의 창병에게 무슨 임무를 맡길까요?", "반격 부대 편입", "왕의 은신처 수비") {
			case 1:
				o.act(Join("바단데르 마을"))
				o.complete("guard")
			case 2:
				v["guarded"] = 1
				o.act(Spawn("바단데르 마을", "spear:4", "0.3,0.3"))
				o.complete("guard")
			}
		}
		if t >= v["hunt"] && o.once("chase") {
			eastDirect(o, "라 쿠티의 반란군", "바단데르 마을", 6, false)
			o.say("반군이 왕의 은신처를 알아냈습니다!")
		}
		if v["guarded"] > 0 {
			for _, e := range g.Ents {
				if e.Owner == 2 && e.T == EUnit && eastNear(e, o.at("바단데르 마을"), 10) {
					e.HP = math.Min(e.St.HP, e.HP+1)
				}
			}
		}
	case 3103:
		eastChola(o)
	case 3205:
		eastMonsoon(o)
	case 3301:
		if v["decoy"] == 0 && t < 360 {
			for i, a := range []string{"0.49,0.07", "0.66,0.28"} {
				at := eastLand(o, "fire"+itoa(i), a)
				o.mark("fire"+itoa(i), at, []string{"북쪽 봉화", "남쪽 봉화"}[i])
				if o.count(at, 5) > 0 {
					v["decoy"] = float64(i + 1)
					v["bait"] = t + 60
					if t >= 240 {
						v["bait"] = t + 165
					}
					o.say("봉화가 올랐습니다. 추격대가 길을 바꿉니다.")
					break
				}
			}
		}
		if t < v["bait"] && t >= v["divert"] {
			idx := int(v["decoy"]) - 1
			n := 6
			if v["bait"] >= 405 {
				n = 100
			}
			eastDirect(o, "명 토벌군", eastLand(o, "fire"+itoa(idx), "C"), n, true)
			v["divert"] = t + 8
		}
	case 3502:
		if !o.done("o1") || o.done("o2") {
			return
		}
		a, b := eastPorts(o, "home", "팔라 왕국")
		if a == "" {
			return
		}
		if o.once("water") {
			eastShip(o, "transport", a, "갠지스 취수선")
		}
		e := g.byLabel("갠지스 취수선")
		if e == nil || e.Owner != g.Human {
			return
		}
		o.mark("water", "갠지스 취수선", "취수선")
		if v["filled"] == 0 {
			o.mark("spring", b, "취수지")
			if eastLock(o, "fill", eastNear(e, o.at(b), 6), 8) {
				v["filled"] = 1
				o.say("갠지스의 물을 실었습니다. 출발한 나루로 돌아가십시오.")
			}
		} else {
			o.mark("ret", a, "귀환 나루")
			if eastNear(e, o.at(a), 6) {
				o.complete("o2")
			}
		}
	case 3602, 3604:
		for i, a := range []string{"0.53,0.19", "0.78,0.22", "0.55,0.42"} {
			key := "village" + itoa(i)
			if v[key] != 0 {
				continue
			}
			if o.ch == 2 {
				l := eastLand(o, key, a)
				o.mark(key, l, []string{"의무 지원", "통역", "식량 비축"}[i])
				if g.count(g.Human, func(e *Ent) bool { return e.T == EBuilding && e.Built && e.BK == BMonastery && eastNear(e, o.at(l), 9) }) == 0 {
					continue
				}
				o.remember(key, 1)
			} else if o.past(key) == 0 {
				continue
			}
			v[key] = 1
			switch i {
			case 0:
				o.act(Reinforce("monk:2", o.m.scn.AtS))
			case 1:
				for _, f := range o.m.facs {
					o.act(Reveal(f.At))
				}
				o.say("통역관이 적진의 위치를 알려 왔습니다.")
			case 2:
				o.act(Gift(600, 0, 0, 0))
			}
		}
	case 3702:
		e := g.byLabel("유리")
		if e == nil {
			return
		}
		// The rebel leader must stay on the field to parley. Otherwise the
		// generic regicide AI hides him in the very hall we want to save.
		e.King = false
		if v["exile"] == 0 && v["talk"] >= 0 && (e.HP < e.St.HP || v["talk"] > 0) {
			if o.once("parley") {
				v["talk"] = t + 25
				g.setStance(g.Human, 1, 2)
				o.say("반란군이 25초간 휴전을 요청했습니다.")
			}
			if v["talk"] < t {
				if o.once("expired") {
					g.setStance(g.Human, 1, 0)
					o.say("휴전이 끝났습니다.")
				}
				return
			}
			o.status(Tf("교섭 시간 %.0f초", math.Ceil(v["talk"]-t)))
			switch o.choice("pardon", "부상당한 유리가 항복을 청합니다.", "호위하여 추방", "공격 계속") {
			case 1:
				g.setStance(g.Human, 1, 0)
				g.convertOwner(e, g.Human)
				e.HP = e.St.HP
				v["exile"] = 1
				o.complete("o1")
				o.say("유리를 호위병 둘과 함께 국경으로 보내십시오.")
			case 2:
				g.setStance(g.Human, 1, 0)
				v["talk"] = -1
			}
		}
		if v["exile"] != 0 {
			a := eastLand(o, "border", "0.14,0.32")
			o.mark("border", a, "유리 추방")
			if eastNear(e, o.at(a), 8) && o.count(a, 8) >= 3 {
				g.setStance(0, 1, 2)
				o.complete("o2")
				o.say("귀족들이 창을 내려놓았습니다.")
			}
		}
	case 3803:
		if t >= 85 && t < 125 && v["gate"] == 0 {
			switch o.choice("sortie", "충차가 다가옵니다. 성문을 여시겠습니까?", "기병 출격", "성문 사수") {
			case 1:
				v["gate"] = 1
				for i := 0; i < 4; i++ {
					o.unit("knight", "home", "출격대 "+itoa(i+1))
				}
				o.say("충차를 부수고 3분 전에 돌아오십시오.")
			case 2:
				v["gate"] = 2
			}
		}
		if t >= 90 && o.once("ram") {
			p := o.at("안드로니코스의 군대")
			to := o.at("home")
			for _, e := range g.spawnGroup(1, unitID(g.P[1].Civ, "ram"), 2, int(p.X), int(p.Y)) {
				e.Label = "마미스트라 충차"
				g.CmdAttackMove(e, to.X, to.Y)
			}
		}
		if t >= 90 && t < 180 && v["gate"] == 1 {
			if e := g.byLabel("마미스트라 충차"); e != nil {
				o.mark("ram", e.Label, "공성대")
				for i := 0; i < 4; i++ {
					if eastNear(g.byLabel("출격대 "+itoa(i+1)), fpt{e.X, e.Y}, 7) {
						v["sortie"+itoa(i)] = 1
					}
				}
			} else if !o.done("sortie") {
				n := 0
				for i := 0; i < 4; i++ {
					if v["sortie"+itoa(i)] > 0 && eastNear(g.byLabel("출격대 "+itoa(i+1)), o.at("home"), 9) {
						n++
					}
				}
				o.mark("sortie", "home", "수비대 복귀")
				o.status(Tf("출격대 복귀 %d/2명 · %.0f초 남음", n, 180-t))
				if n < 2 {
					return
				}
				o.complete("sortie")
				o.act(CutSupply("안드로니코스의 군대"))
			}
		}
		if t >= 180 && v["gate"] == 1 && !o.done("sortie") && o.once("breach") {
			o.act(Wave("안드로니코스의 군대", "knight:4", "0.91,0.55"))
		}
	case 3901:
		eastTribes(o)
	case 3904:
		if o.once("scouts") {
			p := o.at("이스마일")
			for _, e := range g.spawnGroup(1, unitID(g.P[1].Civ, "scout"), 2, int(.61*float64(g.Map.W)), int(.78*float64(g.Map.H))) {
				e.Label = "우즈베크 척후"
				if hero := g.byLabel("이스마일"); hero != nil {
					g.CmdAttack(e, hero)
				}
			}
			n := 0
			for _, e := range g.Ents {
				if e.Owner == 1 && e.T == EUnit && e.Label == "" && !e.Dead && e.In == 0 && (e.U.Cat == "cavalry" || e.U.ID == unitID(g.P[1].Civ, "mountedbow")) {
					g.CmdAttackMove(e, p.X, p.Y)
					n++
					if n == 6 {
						break
					}
				}
			}
		}
		if !o.done("o1") {
			o.mark("bridge", "0.7,0.65", "북쪽 다리")
			if g.byLabel("우즈베크 척후") != nil {
				o.mark("scout", "우즈베크 척후", "적 척후")
			}
			return
		}
		if o.once("spring") {
			found, seen := false, false
			for _, e := range g.Ents {
				if e.Owner == 1 && e.T == EUnit && eastNear(e, o.at("0.7,0.65"), 13) {
					if e.Label == "우즈베크 척후" {
						seen = true
					} else if e.U.Cat == "cavalry" || e.U.ID == unitID(g.P[1].Civ, "mountedbow") {
						found = true
					}
				}
			}
			if found && !seen {
				v["ambush"] = 1
				o.act(Reinforce("knight:9", "0.6,0.66"))
				eastWeak(o, 1, 35)
				o.say("적 척후가 뒤처졌습니다. 매복대를 내보냈습니다.")
			}
		}
		if v["ambush"] == 0 {
			o.mark("hold", "0.7,0.65", "교두보 방어")
			if o.hold("hold", "0.7,0.65", 8, 3, 20) {
				v["ambush"] = 1
				o.act(Reinforce("knight:5", "0.6,0.66"))
			}
		}
	default:
		tickEastRiver(o)
	}
}

func eastChangban(o *operation) {
	g, v, t := o.g, o.v, o.t
	bank := eastLand(o, "dock", "0.47,0.51")
	ford := eastLand(o, "ford", "0.64,0.45")
	if o.once("start") {
		eastMove(g, g.byLabel("조운"), o.at(eastLand(o, "split", "0.57,0.36")))
		// This boat belongs to the crossing. The ferryman returns for the second party.
		if a, _ := eastPorts(o, bank, "강하의 유기"); a != "" {
			eastShip(o, "transport", a, "장판 나룻배")
		}
	}
	cut := o.choice("bridge", "장비가 다리를 지키고 있습니다.", "다리를 끊는다", "나루를 함께 쓴다")
	if cut == 1 && o.once("washed") {
		eastWeak(o, 1, 90)
		o.act(CutSupply("조조의 호표기"))
		o.say("강물에 다리가 쓸려갔습니다. 조운은 여울로 돌아가야 합니다.")
	}
	o.mark("ferry", bank, "강하행 나루")
	if cut == 0 {
		return
	}
	if v["return"] > 0 && t >= v["return"] {
		if boat := g.byLabel("장판 나룻배"); boat != nil {
			a, _ := eastPorts(o, bank, "강하의 유기")
			p := o.at(a)
			g.CmdMove(boat, p.X, p.Y)
		}
		delete(v, "return")
	}
	if t < v["ready"] {
		o.status(Tf("나룻배 회항 중　%d초", int(math.Ceil(v["ready"]-t))))
	}
	for i, name := range []string{"유비", "조운"} {
		id := eastID(i)
		if o.done(id) {
			continue
		}
		e := g.byLabel(name)
		byFord := i == 1 && cut == 1
		if byFord {
			o.mark("ford", ford, "조운의 여울")
			if !eastNear(e, o.at(ford), 7) {
				continue
			}
		} else {
			if !eastNear(e, o.at(bank), 7) || t < v["ready"] {
				continue
			}
			a, b := eastPorts(o, bank, "강하의 유기")
			if a != "" {
				ferry := g.byLabel("장판 나룻배")
				if ferry == nil {
					if v["repair"] == 0 {
						v["repair"] = t + 25
						o.say("나룻배가 침몰했습니다. 25초 뒤 새 배가 도착합니다.")
					}
					if t < v["repair"] {
						continue
					}
					ferry = eastShip(o, "transport", a, "장판 나룻배")
					delete(v, "repair")
				}
				if ferry != nil {
					p := o.at(b)
					g.CmdMove(ferry, p.X, p.Y)
				}
			}
			v["ready"], v["return"] = t+20, t+10
		}
		eastMove(g, e, o.at("강하의 유기"))
		o.complete(id)
	}
}
func eastRescue(o *operation) {
	g, t, v := o.g, o.t, o.v
	a, b := eastPorts(o, "home", "조조의 육군 진지")
	if t >= 150 && o.once("fire") {
		eastDirect(o, "손권의 오", "조조의 수군", 10, false)
		o.act(CutSupply("조조의 수군"))
	}
	if !o.done("rescue") {
		o.mark("a", a, "남안 포구")
		o.mark("b", b, "북안 피란민")
		n := 0
		for _, e := range g.Ents {
			if !eastMine(g, e) || e.U.ID != unitKeys["transport"] {
				continue
			}
			n++
			key := "passengers" + itoa(e.ID)
			if v[key] == 0 && eastNear(e, o.at(b), 7) && len(e.Inside) == 0 {
				v[key] = 1
				e.Label = "피란민 수송선"
				o.say("피란민이 탔습니다. 남안 포구로 돌아오십시오.")
			} else if v[key] > 0 && eastNear(e, o.at(a), 7) && len(e.Inside) == 0 {
				delete(v, key)
				e.Label = ""
				v["saved"]++
				o.act(Reinforce("spear:2", o.m.scn.AtS))
				if v["saved"] >= 3 {
					o.complete("rescue")
					break
				}
			}
		}
		o.status(Tf("남안에 도착한 피란민 %d/3", int(v["saved"])))
		if n == 0 && t >= v["refit"] {
			eastShip(o, "transport", a, "구조선")
			v["refit"] = t + 45
		}
	}
	if !o.done("chase") {
		p := eastLand(o, "chase", "0.34,0.32")
		o.mark("chase", p, "화용도 길목")
		if o.hold("chase", p, 9, 4, 12) {
			o.complete("chase")
		}
	}
}
func eastGuandu(o *operation) {
	if !o.done("o1") {
		return
	}
	g, v, t := o.g, o.v, o.t
	if !o.done("food") && v["cargo"] == 0 {
		switch o.choice("sacks", "오소의 군량을 어떻게 할까요?", "불태워 출격 지연", "수레로 본진에 반출") {
		case 1:
			if ai := g.P[1].AI; ai != nil {
				ai.Passive = math.Max(ai.Passive, t) + 120
			}
			// Keep original event indexes. Skip only the next scheduled sortie.
			for i, ev := range o.m.scn.Evs {
				if ev.Trig == "time" && ev.Every == 160 {
					o.m.fired[i]++
				}
			}
			eastWeak(o, 1, 30)
			o.complete("food")
			o.say("원소의 다음 기병 출격이 취소됐습니다.")
		case 2:
			if e := o.unit("tradecart", "오소 식량 창고", "오소 군량 수레"); e != nil {
				v["cargo"] = 1
				home := o.at("home")
				g.CmdMove(e, home.X, home.Y)
				o.say("군량 수레를 호위하십시오.")
			} else {
				o.complete("food")
			}
		}
	}
	if v["cargo"] == 0 {
		return
	}
	e := g.byLabel("오소 군량 수레")
	left := math.Max(1, math.Ceil(4*v["cargo"]))
	if e == nil || e.Owner != g.Human || eastLock(o, "capture", o.foes("오소 군량 수레", 4) > o.count("오소 군량 수레", 4), 5) {
		if e != nil && e.Owner == g.Human {
			g.convertOwner(e, 1)
		}
		o.act(Wave("원소의 대군", "knight:"+itoa(int(left)), "0.55,0.22"))
		v["cargo"] = 0
		o.complete("food")
		o.say("수레를 빼앗겼습니다. 기병이 출격합니다.")
		return
	}
	v["cargo"] = math.Min(v["cargo"], math.Max(.05, e.HP/e.St.HP))
	o.mark("cart", "오소 군량 수레", "군량 수레")
	o.mark("base", "home", "반입 창고")
	if eastNear(e, o.at("home"), 8) {
		o.act(Gift(math.Floor(v["cargo"]*900), 0, 0, 0))
		v["cargo"] = 0
		o.complete("food")
	}
}
func eastJiangdong(o *operation) {
	g, t, v := o.g, o.t, o.v
	dock := eastLand(o, "haven", "0.87,0.53")
	tax := eastLand(o, "tax", "0.66,0.47")
	pass := eastLand(o, "slope", "0.61,0.72")
	if v["course"] == 0 {
		switch o.choice("truce", "강동의 수운을 맡길 세력이 있습니까?", "휴전 상대 선정", "독자적으로 산길 차단") {
		case 1:
			side := o.choice("trader", "누구와 휴전합니까?", "유요", "왕랑")
			if side == 0 {
				return
			}
			g.setStance(0, side, 2)
			if g.P[side].AI != nil {
				g.P[side].AI.Passive = 1e9
			}
			v["course"] = float64(side)
		case 2:
			v["course"] = 3
		}
		if v["course"] == 0 {
			return
		}
	}
	if v["course"] == 3 && v["sealed"] == 0 {
		o.mark("pass", pass, "산길 봉쇄")
		if o.hold("seal", pass, 7, 2, 12) {
			v["sealed"] = 1
			eastWeak(o, 3, 100)
			o.say("산길을 끊었습니다. 수운과 조세 창고에 병력을 나누십시오.")
		}
		return
	}
	allied := v["course"] < 3
	o.mark("tax", tax, "조세 창고")
	o.mark("dock", dock, "수운")
	if t >= v["raid"] {
		o.act(Wave("엄백호", "knight:2 archer:2", pass))
		eastDirect(o, "엄백호", tax, 4, false)
		if !allied {
			eastDirect(o, "왕랑", dock, 3, false)
		}
		v["raid"] = t + 45
	}
	n := o.count(tax, 7)
	boats := o.count(dock, 7)
	if allied {
		boats += 4
	}
	ok := n >= 2 && n > o.foes(tax, 7) && boats >= 2 && boats > o.foes(dock, 7)
	if eastLock(o, "collection", ok, 90) {
		o.complete("tax")
		return
	}
	held := 0
	if ok {
		held = int(t - v["collection"])
	}
	o.status(Tf("창고 %d기　수운 %d기　징수 %d/90초", n, boats, held))
}
func eastFire(o *operation) {
	g, v, t := o.g, o.v, o.t
	a, b := eastPorts(o, "home", "조조 대함대")
	if a == "" {
		return
	}
	if o.once("dispatch") {
		eastShip(o, "flameship", a, "황개의 항복선")
	}
	e := g.byLabel("황개의 항복선")
	if e == nil || e.Owner != g.Human {
		v["alarm"] = 1
	}
	if v["alarm"] == 0 {
		o.mark("signal", b, "화공 수역")
		o.mark("boat", "황개의 항복선", "항복선")
		wind := int(t) % 90
		gap := math.Inf(1)
		for _, ally := range g.Ents {
			if eastMine(g, ally) && ally.IsShip() && ally != e {
				gap = math.Min(gap, math.Hypot(ally.X-e.X, ally.Y-e.Y))
			}
		}
		o.status(Tf("호위 간격 %.1f칸 (6~14칸)", math.Min(99, gap)))
		if wind < 60 {
			o.status(Tf("동남풍까지 %d초", 60-wind))
		} else {
			o.status(Tf("동남풍　남은 시간 %d초", 90-wind))
		}
		if !eastNear(e, o.at(b), 8) {
			return
		}
		if gap < 6 || gap > 14 {
			v["alarm"] = 1
		} else if wind >= 60 {
			// Follow the chain from the lead ships to their neighbours.
			area := []fpt{o.at(b)}
			hit := map[int]bool{}
			for i := 0; i < len(area); i++ {
				for _, ship := range g.Ents {
					if ship.Owner == 2 && ship.IsShip() && !hit[ship.ID] && eastNear(ship, area[i], 10) {
						hit[ship.ID] = true
						area = append(area, fpt{ship.X, ship.Y})
						ship.BurnT, ship.BurnDPS, ship.BurnBy = 12, 20, g.Human
					}
				}
			}
			if len(hit) < 2 {
				eastDirect(o, "조조 대함대", b, 6, false)
				if o.once("wait") {
					o.say("적선이 흩어졌습니다. 선단의 집결을 기다리거나 선착장을 공격하십시오.")
				}
				return
			}
			o.say(Tf("사슬을 타고 적선 %d척에 불길이 번집니다.", len(hit)))
			o.complete("o1")
			return
		}
	}
	if v["alarm"] > 0 {
		if o.once("betrayed") {
			o.act(Attack("조조 대함대"))
			o.say("위장 항복이 들켰습니다. 전선 두 척으로 적선을 에워싸십시오.")
		}
		o.status(Tf("갈고리로 나포한 적선 %d/3척", int(v["captures"])))
		if v["captures"] >= 3 {
			return
		}
		for _, enemy := range g.Ents {
			if !enemy.Dead && enemy.Owner == 2 && enemy.IsShip() && !enemy.Hero && enemy.In == 0 {
				loc := eastPos(o, fpt{enemy.X, enemy.Y})
				if eastLock(o, "hook"+itoa(enemy.ID), eastShips(o, loc, 4) >= 2, 4) {
					g.convertOwner(enemy, g.Human)
					v["captures"]++
					break
				}
			}
		}
	}
}
func eastNoryang(o *operation) {
	if !o.done("o1") || o.done("o2") {
		return
	}
	g, v, t := o.g, o.v, o.t
	e := g.byLabel("이완")
	if e == nil {
		return
	}
	if o.once("drums") {
		v["drumX"], v["drumY"] = e.X, e.Y
		v["signalT"] = t
	}
	drum := eastPos(o, fpt{v["drumX"], v["drumY"]})
	dt := math.Max(0, math.Min(1, t-v["signalT"]))
	v["signalT"] = t
	escorts := eastShips(o, "이완", 11) - 1
	if escorts < 2 && v["broken"] == 0 {
		v["broken"] = 1
		o.say("신호가 끊겼습니다. 북을 울린 자리로 돌아오십시오.")
	}
	if v["broken"] != 0 {
		o.mark("drum", drum, "북의 위치")
		if eastNear(e, o.at(drum), 6) {
			if escorts < 2 && t >= v["relief"] {
				// No economic base remains. Survivors of the broken formation can
				// regroup even if all original escort vessels sank.
				for i := 0; i < 2-escorts; i++ {
					eastShip(o, "galley", drum, "재집결한 호위선")
				}
				v["relief"] = t + 35
			}
			if escorts >= 2 {
				v["broken"] = 0
				o.say("이완이 다시 북을 울립니다.")
			}
		}
	} else {
		v["beats"] += dt
		if o.once("ming") {
			eastDirect(o, "진린의 명 수군", "시마즈 요시히로의 선단", 14, false)
			o.say("명 수군이 퇴로를 막습니다.")
		}
		if v["beats"] >= 120 {
			o.complete("o2")
		}
	}
	o.status(Tf("이완의 신호 %.0f/120초　호위 %d척", math.Floor(v["beats"]), max(0, escorts)))
}
func tickEastRiver(o *operation) {
	g, v, t := o.g, o.v, o.t
	switch o.ci*100 + o.ch {
	case 4001:
		if o.done("vol") {
			return
		}
		at := eastLand(o, "village", "0.81,0.29")
		o.mark("town", "home", "탁현 성문")
		o.mark("vol", at, "의병 집결")
		n, k := 0, 0
		for _, name := range []string{"유비", "관우", "장비"} {
			e := g.byLabel(name)
			if eastNear(e, o.at("home"), 12) {
				n++
			} else if eastNear(e, o.at(at), 8) {
				k++
			}
		}
		o.status(Tf("탁현 %d/1명　향리 %d/2명", n, k))
		if n >= 1 && k == 2 {
			o.act(Reinforce("spear:7 archer:6", at))
			o.complete("vol")
		} else if t > 120 && t > v["wave"] {
			o.act(Wave("황건적", "levy:4", "0.58,0.18"))
			v["wave"] = t + 90
		}
	case 4003:
		eastChangban(o)
	case 4004:
		eastRescue(o)
	case 4101:
		n := g.count(1, func(e *Ent) bool { return e.IsMilitary() })
		if int(v["men"]) != n {
			v["men"] = float64(n)
			o.remember("men", float64(n))
		}
	case 4102:
		if o.once("scouts") {
			n := 2 + int(o.past("men"))/2
			o.act(Reinforce("scout:"+itoa(n), "0.62,0.36"), Reveal("0.62,0.36"))
			if n > 2 {
				o.act(Reveal("이각·곽사 잔당"))
			}
		}
	case 4103:
		eastGuandu(o)
	case 4104:
		for i, pos := range []string{"0.65,0.35", "0.52,0.56", "0.33,0.4"} {
			key := "horse" + itoa(i)
			if v[key] > 0 {
				continue
			}
			a := eastLand(o, key, pos)
			o.mark(key, a, "교대마")
			if o.count(a, 5) > 0 {
				v[key] = 1
				v["horses"]++
				o.remember("horses", v["horses"])
				o.say("교대마를 확보했습니다.")
			}
		}
	case 4105:
		if o.once("mount") {
			v["horses"] = o.past("horses")
		}
		o.status(Tf("남은 교대마 %d필", int(v["horses"])))
		for i, name := range []string{"조운의 매복", "장비의 매복"} {
			key := "pursuit" + itoa(i)
			if v[key] != 0 || !eastNear(g.byLabel("조조"), o.at(name), 15) {
				continue
			}
			if v["horses"] > 0 {
				v["horses"]--
				eastWeak(o, i+1, 35)
				v[key] = 1
				o.say("교대마로 추격을 따돌립니다.")
				continue
			}
			c := o.choice(key, "진흙에 발이 묶였습니다.", "후위를 남긴다", "장비를 버린다")
			if c == 0 {
				break
			}
			v[key] = 1
			if c == 1 {
				n := 0
				p := o.at(name)
				for _, e := range g.Ents {
					if eastMine(g, e) && !e.Hero && n < 3 {
						g.CmdAttackMove(e, p.X, p.Y)
						e.Stand = true
						n++
					}
				}
				eastWeak(o, i+1, float64(n)*10)
			} else {
				for _, e := range g.Ents {
					if eastMine(g, e) && !e.Hero {
						e.FearUntil57 = t + 65
					}
				}
				eastWeak(o, i+1, 20)
			}
		}
	case 4201:
		if o.done("records") {
			return
		}
		a := eastLand(o, "well", "0.55,0.56")
		b := eastLand(o, "archive", "0.70,0.42")
		if v["saved"] == 0 {
			o.mark("well", a, "우물")
			o.mark("archive", b, "문서고")
			if t >= v["flames"] {
				for _, site := range []string{a, b} {
					p := o.at(site)
					if o.count(site, 6) < 1 {
						g.FX = append(g.FX, &FX{X: p.X, Y: p.Y, Dur: 1.5, Kind: 0})
					}
				}
				v["flames"] = t + 4
			}
			if eastLock(o, "water", o.count(a, 6) > 0 && o.count(b, 6) > 0, 20) {
				v["saved"] = 1
				o.say("우물에서 길어 올린 물로 문서고의 불을 껐습니다.")
			} else {
				return
			}
		}
		if !o.done("o2") {
			return
		}
		switch o.choice("seal", "옥새를 누구에게 먼저 보이겠습니까?", "문서고 관리", "성문의 무관") {
		case 1:
			o.act(Reinforce("monk:2 xbow:4", b))
			o.complete("records")
		case 2:
			o.act(Reinforce("knight:5", a))
			o.complete("records")
		}
	case 4202:
		eastJiangdong(o)
	case 4204:
		eastFire(o)
	case 4307:
		if o.done("o3") {
			return
		}
		if v["boats"] == 0 {
			if o.done("o1") {
				v["boats"], v["guard"] = 4, 4
			} else if o.done("o2") {
				v["boats"], v["guard"] = 2, 8
			} else {
				return
			}
			p := o.at("home")
			g.spawnGroup(g.Human, unitID(g.P[g.Human].Civ, "spear"), int(v["guard"]), int(p.X), int(p.Y))
			for i := 1; i <= int(v["boats"]); i++ {
				o.unit("transport", "home", "압록강 나룻배 "+itoa(i))
			}
		}
		dur := 120 / v["boats"]
		if o.done("o1") && o.done("o2") && o.once("prep") {
			v["finish"] = t + dur
		}
		if v["finish"] > 0 {
			dur = math.Max(0, v["finish"]-t)
		}
		o.status(Tf("후위 %d명　배 %d척　준비 %.0f초", int(v["guard"]), int(v["boats"]), math.Ceil(dur)))
		o.mark("cross", "0.31,0.19", "의주")
		if dur == 0 && eastNear(g.byLabel("이성계"), o.at("0.31,0.19"), 7) {
			o.complete("o3")
		}
	case 4403:
		if o.done("o1") {
			return
		}
		if int(t)%120 < 80 {
			o.status(Tf("썰물까지 %d초", 80-int(t)%120))
			if v["prep"] == 0 {
				if c := o.choice("tide", "물이 빠지기를 기다리는 동안", "고개로 적 유인", "충차 두 대 보충"); c != 0 {
					v["prep"] = float64(c)
					if c == 1 {
						eastDirect(o, "가마쿠라", "고쿠라쿠지 고개", 10, true)
					} else {
						o.act(Reinforce("ram:2", "W"))
					}
				}
			}
		} else {
			a := eastLand(o, "shore", "0.62,0.6")
			o.mark("shore", a, "해안 샛길")
			o.status(Tf("샛길이 잠길 때까지 %d초", 120-int(t)%120))
			if eastNear(g.byLabel("닛타 요시사다"), o.at(a), 8) {
				o.complete("o1")
			}
		}
	case 4504:
		if o.done("o1") {
			return
		}
		a, b := eastPorts(o, "home", "명나라 영파항")
		if o.once("trade") {
			eastShip(o, "transport", a, "감합 상선")
		}
		if e := g.byLabel("감합 상선"); e != nil && e.Owner == g.Human && v["paid"] == 0 {
			o.mark("trade", "감합 상선", "감합 상선")
			o.mark("port", b, "영파항")
			d := math.Hypot(e.X-o.at(b).X, e.Y-o.at(b).Y)
			o.status(Tf("해상 호위　예상 %.0f초 · 금 1800", math.Ceil(d/math.Max(.1, g.unitSpeed(e)))))
			if d <= 7 && eastShips(o, "감합 상선", 8) >= 2 {
				o.act(Gift(0, 0, 1800, 0))
				v["paid"] = 1
			}
		}
		missing := math.Max(0, 2500-g.P[g.Human].Res[2])
		o.status(Tf("시장 수비　예상 %.0f초 · 15초당 금 90", 15*math.Ceil(missing/90)))
		for _, e := range g.Ents {
			if e.Owner == g.Human && e.T == EBuilding && e.BK == BMarket && !e.Dead && e.Built {
				loc := eastPos(o, fpt{e.CX(), e.CY()})
				o.mark("market", loc, "육상 시장")
				if eastLock(o, "guardMarket", o.count(loc, 8) >= 2 && o.foes(loc, 8) == 0, 15) {
					g.P[g.Human].Res[2] += 90
					v["guardMarket"] = t
				}
				return
			}
		}
		delete(v, "guardMarket")
	case 4607:
		eastNoryang(o)
	case 4705:
		if o.once("escort") {
			o.unit("scout", "home", "혼노지 정찰병")
		}
		if !o.done("scout") {
			e := g.byLabel("혼노지 정찰병")
			if e != nil {
				o.mark("scout", "혼노지 정찰병", "정찰병")
				if eastNear(e, o.at("0.05,0.5"), 8) && eastNear(g.byLabel("혼노지의 전령"), o.at("0.05,0.5"), 8) {
					o.complete("scout")
					o.remember("shortcut", 1)
				}
			}
		}
	case 4706:
		if o.past("shortcut") > 0 && !o.done("o1") {
			a := eastLand(o, "track", "0.35,0.67")
			o.mark("track", a, "덴노잔 샛길")
			if o.once("track") {
				o.act(Reveal(a), Reveal("C"))
			}
			if eastNear(g.byLabel("하시바 히데요시"), o.at(a), 5) && o.once("cross") {
				eastMove(g, g.byLabel("하시바 히데요시"), o.at("C"))
				o.say("정찰병이 덴노잔으로 안내했습니다.")
			}
		}
	case 4803:
		_, a := eastPorts(o, "home", "C")
		if a == "" || int(t)%80 >= 55 {
			return
		}
		if o.once("shallow") {
			p := o.at(a)
			for i, kind := range g.Map.T {
				if kind == TWater && math.Hypot(float64(i%g.Map.W)-p.X, float64(i/g.Map.W)-p.Y) < 8 {
					g.Map.T[i] = TShallow
				}
			}
		}
		o.mark("shoal", a, "얕은 수역")
		if eastShips(o, a, 10) == 0 {
			return
		}
		for _, e := range g.Ents {
			if e.Owner == 2 && e.IsShip() && (e.U.ID == unitID(g.P[2].Civ, "uu2") || e.U.ID == unitKeys["waroar"]) && eastNear(e, o.at(a), 10) {
				// Only ships actively turning in the shoal lose headway.
				key := "bearing" + itoa(e.ID)
				prev, tracking := v[key]
				v[key] = e.Dir
				if !tracking || math.Cos(prev-e.Dir) > .995 {
					continue
				}
				e.ScenarioSlowUntil = t + 12
				if o.once("silt") {
					o.say("누선이 모래톱에서 속도를 잃었습니다!")
				}
			}
		}
	}
}
