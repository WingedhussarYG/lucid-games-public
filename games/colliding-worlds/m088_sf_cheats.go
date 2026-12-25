package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

var sfResCheats = map[string]int{"supply food": 0, "supply fiber": 1, "supply aether": 2, "supply ore": 3}

var sfCheatFac = &SFFaction{Key: "cheat", Name: "진영", Franchise: "stp", ProjCol: hexc(0x60ff60),
	Pal: SFPal{Main: hexc(0xc8ccd0), Sec: hexc(0x50545a), Acc: hexc(0xe04030), Metal: hexc(0x8a8e94), Glow: hexc(0x90d8ff), Dark: hexc(0x202226)}}

var sfCheatUnits = map[string]*SFUnit{}

var sfCheatSpawns = map[string]string{}

func init() {
	for i := range publicSummons {
		def := &publicSummons[i]

		sfCheatUnits[def.unit.Key] = &def.unit
		if def.code == "" {
			continue // kept for older saves only
		}
		sfCheatSpawns[strings.ToLower(def.code)] = def.unit.Key
		desc := def.desc
		if desc == "" {
			desc = fmt.Sprintf(cheatSummonDesc, def.unit.Name)
		}
		sfCheatHelp = append(sfCheatHelp, struct{ Code, Desc string }{def.code, desc})
	}
}

func addSFCheatUnits() {

	keys := []string{"daybreak", "silverwing", "boundless", "starkingcit", "siriuscit", "firstlight", "azuredragon"}
	var more []string
	for k := range sfCheatUnits {
		if !strings.Contains(" daybreak silverwing boundless starkingcit siriuscit firstlight azuredragon ", " "+k+" ") {
			more = append(more, k)
		}
	}
	sort.Strings(more)
	keys = append(keys, more...)
	for _, k := range keys {
		su := sfCheatUnits[k]
		su.f = sfCheatFac
		ud := sfMakeUnit(sfCheatFac, su)
		su.ID, su.U = ud.ID, ud
		GD.Units[ud.ID] = ud
		sfUnitByID[ud.ID] = su
	}
}

func (g *Game) sfCheat(pid int, t string) (string, bool) {
	p := g.P[pid]
	if r, ok := sfResCheats[t]; ok {
		p.Res[r] += 10000
		return resNames[r] + " +10000", true
	}
	spawn := func(key string, water bool) string {
		su := sfCheatUnits[key]
		if su == nil || su.U == nil {
			return ""
		}
		x, y := g.cheatSpot(pid)
		if water {

			if wx, wy, ok := g.Map.FreeNear(int(x), int(y), true); ok {
				x, y = float64(wx)+0.5, float64(wy)+0.5
			}
		}
		e := g.SpawnUnit(pid, su.ID, x, y)
		if e == nil {
			return ""
		}
		g.FX = append(g.FX, &FX{X: x, Y: y, Dur: 1, Kind: 1})
		return su.Name + " 등장!"
	}
	flag := func(k string) bool {
		if p.Cheats == nil {
			p.Cheats = map[string]bool{}
		}
		p.Cheats[k] = !p.Cheats[k]
		return p.Cheats[k]
	}
	switch t {
	case "instant ops":
		p.Eco.Instant = !p.Eco.Instant
		return onOff("즉시 건설·훈련·연구", p.Eco.Instant), true
	case "scan sector":
		p.RevealAll = !p.RevealAll
		if !p.RevealAll && p.Explored != nil {
			for i := range p.Explored {
				p.Explored[i] = false
			}
		}
		return onOff("지도 탐색", p.RevealAll), true
	case "clear fog":
		p.NoFog = !p.NoFog
		return onOff("전장의 안개 제거", p.NoFog), true
	case "claim victory":
		g.win(teamOf(p), "작전이 완료되었습니다.")
		return "승리!", true
	case "order surrender":
		for _, q := range g.P {
			if p.Enemy(q.ID) && !q.Defeated {
				g.defeat(q, "상대 사령부가 항복했습니다.")
			}
		}
		return "모든 적 파괴", true
	case "boost firepower":
		on := flag("boostfire")
		if on {
			p.mul(nil, "atk", 1.5)
		}
		g.refreshStats(p)
		return onOff("건물·포탑·유닛 공격력 강화", on), true
	case "extend command":
		flag("firolet")
		p.mod(selSFCaster, "rng", 4)
		p.mod(selSFCaster, "convres", 0)
		g.refreshStats(p)
		return "전술 지휘관의 전향 범위가 넓어졌습니다", true
	case "train duelists":
		flag("duelist")
		duelist := func(u *UnitData) bool {
			r, ok := sfRoleOf(u)
			return ok && (r == RDuelist || r == RCaster)
		}
		p.mul(duelist, "spd", 1.3)
		p.mul(duelist, "hp", 1.5)
		p.mod(duelist, "atk", 6)
		g.refreshStats(p)
		return "결투병을 강화했습니다", true
	case "focus forward batteries":
		on := flag("batteryfire")
		if on {
			p.mul(func(u *UnitData) bool { return !u.Fly && u.Cat != "ship" }, "atk", 1.2)
		}
		g.refreshStats(p)
		return onOff("포탑·요새·사령부와 지상 유닛 화력 강화", on), true
	case "free energy":
		return onOff("능력 에너지 소모 없음", flag(g8FreeEnergyKey)), true
	case "fast interceptors":
		flag("basadu")
		p.mul(selSFAir, "spd", 1.5)
		g.refreshStats(p)
		return "항공기 속도가 빨라졌습니다", true
	}
	if k, ok := sfCheatSpawns[t]; ok {
		return spawn(k, false), true
	}
	if strings.HasPrefix(t, "dismiss rival") {
		n, err := strconv.Atoi(strings.TrimSpace(t[len("dismiss rival"):]))
		if err == nil && n >= 1 && n <= len(g.P) && n-1 != pid {
			g.defeat(g.P[n-1], "작전을 중단했습니다.")
			return "플레이어 " + strconv.Itoa(n) + " 파괴", true
		}
	}
	return "", false
}

func sfCheatBldTweak(p *Player, k BKind, s *Stats) {
	if p.Cheats == nil || s.Atk <= 0 {
		return
	}
	f := 1.0
	if p.Cheats["boostfire"] {
		f *= 1.5
	}
	if p.Cheats["batteryfire"] && (sfBldShoots(k) || k == BTownCenter || k == BCastle || k == BTower) {
		f *= 1.5
	}
	if f != 1 {
		s.Atk *= f
		for c, v := range s.Attacks {
			s.Attacks[c] = v * f
		}
	}
}

// sfCheatHelp: 도움말·치트 목록(F7)에 싣는 모든 치트. 설명은 Cheat·sfCheat 처리기가 실제로 하는 일이다
// (처리기를 고치면 함께 고친다). 같은 일을 하는 코드는 한 줄에 묶는다. 소환 코드는 init에서 덧붙인다.
var sfCheatHelp = []struct{ Code, Desc string }{
	{"supply food / grant food", "식량 +10000"},
	{"supply fiber / grant wood", "섬유 +10000"},
	{"supply aether / grant gold", "에테르 +10000"},
	{"supply ore / grant stone", "광석 +10000"},
	{"grant all", "모든 자원 +100000"},
	{"instant ops / instant work", "건설·채집·훈련·연구가 거의 즉시 끝납니다(켜기/끄기)"},
	{"scan sector / reveal map", "지도 전체를 밝힙니다(다시 입력하면 끄고 탐색 기록도 지웁니다)"},
	{"clear fog / lift fog", "전장의 안개를 없앱니다(켜기/끄기)"},
	{"invincible / 무적", "내 유닛과 건물이 피해를 받지 않습니다(켜기/끄기)"},
	{"age up / 시대 발전", "다음 시대로 바로 넘어갑니다(전술 전투: 다음 기술 단계)"},
	{"claim victory / win now", "내 편이 즉시 승리합니다"},
	{"resign", "항복하여 패배합니다"},
	{"self destruct", "스스로 무너져 패배합니다(항복과 같음)"},
	{"order surrender / clear enemies", "모든 적 플레이어를 패배시킵니다"},
	{"dismiss rival N / remove player N", "N번 플레이어를 패배시킵니다(자신은 안 됨)"},
	{"boost firepower", "켤 때마다 모든 유닛 공격력 ×1.5(쌓임), 켜 둔 동안 공격 건물 공격력 ×1.5"},
	{"focus forward batteries", "켤 때마다 지상 유닛 공격력 ×1.2(쌓임), 켜 둔 동안 포탑·요새·사령부 공격력 ×1.5"},
	{"fast interceptors", "항공기 이동 속도 ×1.5(입력할 때마다 쌓임)"},
	{"extend command", "전술 지휘관 사거리 +4(입력할 때마다 쌓임)"},
	{"train duelists", "결투병·전술 지휘관 이동 속도 ×1.3, 체력 ×1.5, 공격력 +6(입력할 때마다 쌓임)"},
	{"free energy", "능력 기술이 에너지를 쓰지 않습니다(켜기/끄기, 재사용 대기는 그대로)"},
}

// cheatSummonDesc: 소환 치트 설명. %s 자리에 유닛 이름이 들어간다(번역은 서식 그대로 찾는다).
const cheatSummonDesc = "%s 1대를 내 기지 옆에 불러옵니다"

// sfCheatCode: 고른 언어에서 보일 코드. '무적'·'시대 발전'은 한국어로 입력하는 코드라 다른 언어에서는 영어 코드만 보인다.
func sfCheatCode(code string) string {
	if curLang != "ko" {
		code = strings.TrimSuffix(strings.TrimSuffix(code, " / 무적"), " / 시대 발전")
	}
	return code
}

// helpText: 도움말 화면의 모든 줄. 치트는 한 줄에 하나씩 '코드 — 설명'(설명은 고른 언어로).
func helpText() []string {
	out := append([]string(nil), helpLines...)
	for _, c := range sfCheatHelp {
		out = append(out, sfCheatCode(c.Code)+" — "+tr(c.Desc))
	}
	return out
}

func init() {
	helpLines = []string{
		"[조작] 왼쪽 클릭/끌기: 선택 · 두 번 클릭: 같은 유닛 모두 · 오른쪽 클릭: 이동/공격/채집/건설/집결지",
		"[카메라] 화살표·화면 가장자리·가운데 버튼 끌기: 이동 · 휠: 확대/축소 · 미니맵 클릭: 이동",
		"[명령 칸] Q W E R T / A S D F G / Z X C V B 가 명령 칸 위치와 같습니다. Shift+생산: 5개씩",
		"[단축키] H 사령부 · . 노는 일꾼 · , 노는 군사 · Ctrl+숫자 부대 지정 · 숫자 부대 선택(두 번: 이동) · Tab 진영 전환(샌드박스)",
		"Space 공격받는 곳으로 · Del 삭제 · F1 진영 정보 · F2 통계 · F3 일시 정지 · F4 목표 · F5 저장 · F6 외교 · F7 치트키 · F10/Esc 메뉴 · F11 전체 화면",
		"[자원] 식량(농장·동물농장·짐승·과일), 섬유(섬유 식물·나무), 에테르(에테르 수정), 광석(광석 광맥). 동물농장에 가축을 최대 15마리까지 넣으면 식량이 꾸준히 늡니다(우리 안에서 번식하지 않음).",
		"[공중 유닛] 지형을 무시하고 날며, 대공 능력이 있는 유닛·대공 포탑만 공격할 수 있습니다. 메딕 로봇은 다친 아군을 스스로 치료합니다.",
		"[방어 시설] 대인 포탑(보병), 대차량 포탑(차량·보행기), 대공 포탑(공중만). 연구 시설에서 강화합니다.",
		"[초병기·지원 호출] 일부 진영은 건물 명령 칸에서 궤도 폭격·광선·소환 같은 초병기를 씁니다. 단추를 누르고 지도를 찍으면 되고, 다시 쓰려면 충전을 기다립니다.",
		"[샌드박스] 일반 게임 설정에서 켜면 컴퓨터가 없고, 위쪽 '진영 전환' 단추나 Tab으로 모든 진영을 번갈아 조종합니다.",
		"[은하 전쟁] 성계도에서 행성을 고르고 표면 구역을 공격하면 그 행성 환경에서 전투가 벌어집니다. 모든 수도를 차지하거나 은하의 70%를 가지면 승리.",
		"[치트] Enter로 채팅창을 열고 입력합니다. 대소문자는 가리지 않습니다. 게임 중 F7로 목록을 봅니다.",
	}
}

// cheatScroll: F7 치트 목록의 스크롤 위치.
var cheatScroll float64

func (h *HUD) drawCheats(dst *ebiten.Image, u *UI) {
	r := h.centerPanel(dst, u, 1100, 700)
	u.textB(dst, "치트키 (Enter로 채팅창을 열고 입력)", r.X+24*u.Sc, r.Y+18*u.Sc, 20, colGold, alignLeft)
	// 한 줄에 하나: 코드(왼쪽)와 하는 일(오른쪽). 넘치면 마우스 휠로 스크롤한다.
	top, bottom := r.Y+62*u.Sc, r.Y+r.H-20*u.Sc
	lh, fs := 22*u.Sc, 13.0
	total := float64(len(sfCheatHelp)) * lh
	maxScroll := math.Max(0, total-(bottom-top))
	if wy := u.takeWheel(); wy != 0 {
		cheatScroll -= wy * 40 * u.Sc
	}
	cheatScroll = math.Max(0, math.Min(maxScroll, cheatScroll))
	codeW := (r.W - 48*u.Sc) * 0.34
	descW := (r.W - 48*u.Sc) - codeW - 12*u.Sc
	for i, c := range sfCheatHelp {
		y := top + float64(i)*lh - cheatScroll
		if y < top-1 || y+lh > bottom+1 {
			continue
		}
		u.textB(dst, u.clip(sfCheatCode(c.Code), codeW, fs, true), r.X+24*u.Sc, y, fs, colGold, alignLeft)
		u.text(dst, u.clip(c.Desc, descW, fs, false), r.X+24*u.Sc+codeW+12*u.Sc, y, fs, colText, alignLeft)
	}
	if maxScroll > 0 {
		u.text(dst, "마우스 휠로 스크롤", r.X+r.W-150*u.Sc, r.Y+24*u.Sc, 12, colTextDim, alignRight)
	}
	if u.button(dst, rect{r.X + r.W - 130*u.Sc, r.Y + 14*u.Sc, 110 * u.Sc, 34 * u.Sc}, "닫기", true) {
		h.cheatOn = false
	}
}
