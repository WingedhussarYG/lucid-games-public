package main

import "math"

type zraV17DapinaAim struct{ IDs []int }

var zraV17DapinaAims = map[*HUD]*zraV17DapinaAim{}

func zraV17BeginSuper(h *HUD) { delete(zraV17DapinaAims, h) }

func zraV17SuperClick(h *HUD, x, y float64) (handled, done bool) {
	if h.supKey != "sofi_pukuzok" {
		return false, false
	}
	g := h.g
	p := g.P[g.Human]
	var sp *SFSuper
	for i, s := range sfSupers(p) {
		if s.Key == h.supKey {
			sp = &sfSupers(p)[i]
			break
		}
	}
	if sp == nil {
		return true, true
	}
	aim := zraV17DapinaAims[h]
	if aim == nil {
		if ok, _, _ := g.SuperState(p, sp); !ok {
			g.msg("지금은 쓸 수 없습니다.", hexc(0xff9070))
			return true, true
		}
		aim = &zraV17DapinaAim{}
		for _, e := range g.Kuli {
			if e.T == EUnit && !e.Dead && e.Owner == p.ID && e.In == 0 && !e.Flies() && !e.IsShip() && abMech(e) && math.Hypot(e.X-x, e.Y-y) <= sp.Radius {
				aim.IDs = append(aim.IDs, e.ID)
			}
		}
		if len(aim.IDs) == 0 {
			g.msg("출발 범위에 옮길 차량이 없습니다.", hexc(0xff9070))
			return true, false
		}
		if len(aim.IDs) > 9 {
			aim.IDs = aim.IDs[:9]
		}
		zraV17DapinaAims[h] = aim
		g.msg("도착 지점을 클릭하세요.", sofiColDapina)
		return true, false
	}
	if !g.Map.In(int(x), int(y)) || !g.Map.Passable(int(x), int(y), false) {
		g.msg("차량이 도착할 빈 땅을 고르세요.", hexc(0xff9070))
		return true, false
	}
	sofiState(g).dapinaSource[p.ID] = append([]int(nil), aim.IDs...)
	if !g.FireSuper(p, h.supKey, x, y) {
		delete(sofiState(g).dapinaSource, p.ID)
		g.msg("지금은 쓸 수 없습니다.", hexc(0xff9070))
		return true, false
	}
	delete(zraV17DapinaAims, h)
	return true, true
}
func zraV17SuperPrompt(h *HUD, s SFSuper) string {
	if s.Key == "sofi_pukuzok" {
		if zraV17DapinaAims[h] == nil {
			return "위상 전송기: 출발 지역을 클릭하세요 (오른쪽 클릭: 취소)"
		}
		return "위상 전송기: 도착 지역을 클릭하세요 (오른쪽 클릭: 취소)"
	}
	return s.Name + ": 목표 지점을 클릭하세요 (오른쪽 클릭: 취소)"
}
