package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// Preserve the exact objective, event and faction indexes for in-progress .16 and older saves.
var classicCamps []Camp
var chapterIndex = map[*Scn]int{}

func configureOperations() {
	classicCamps = append([]Camp(nil), campData...)
	for ci, c := range campData {
		clone, err := json.Marshal(c.Ms)
		if err != nil {
			panic(err)
		}
		var fresh []*Scn
		if err = json.Unmarshal(clone, &fresh); err != nil {
			panic(err)
		}
		campData[ci].Ms = fresh
		for j, mi := range missionOrder56(c) {
			ch, s := j+1, fresh[mi]
			chapterIndex[s] = ch
			switch {
			case ci < 10:
				configureWest(ci, ch, s)
			case ci < 21:
				configureNorth(ci, ch, s)
			case ci < 28:
				configureLevant(ci, ch, s)
			case ci < 49:
				configureEast(ci, ch, s)
			case ci < 62:
				configureOcean(ci, ch, s)
			case ci < 76:
				configureClassical(ci, ch, s)
			default:
				configureFrontier(ci, ch, s)
			}
			// Operation content is independent of title approval.
			s.Title = c.Ms[mi].Title
		}
	}
}
func operationLoad(s SaveGame) *Mission {
	if s.CI < 0 || s.CI >= len(campData) || s.MI < 0 {
		return nil
	}
	c := &campData[s.CI]
	if c.Name == goguryeoCampaign19 && !s.GoguryeoNine {
		return legacyGoguryeoMission19(s.CI, s.MI, s.OperationRevision == 0)
	}
	if s.MI >= len(c.Ms) {
		return nil
	}
	if s.OperationRevision > 0 {
		return loadCampaign57(s)
	}
	var m *Mission
	if s.CampaignLegacyLevant62 || s.CampaignLegacyYamato57 || s.CampaignLegacy56 || s.RulesRevision < 57 {
		m = loadCampaign57(s)
	}
	if m == nil || !(m.legacy56 || m.legacyYamato57 || m.legacyLevant62) {
		m = buildScnFrom(&classicCamps[s.CI], s.CI, s.MI)
	}
	m.classicOps = true
	return m
}

type opMark struct {
	key, text string
	pos       fpt
}
type opQuestion struct{ key, prompt, a, b string }
type operation struct {
	g         *Game
	m         *Mission
	ci, ch    int
	t, next   float64
	v         map[string]float64
	points    []opMark
	lines     []string
	question  opQuestion
	minimized bool
}

func (m *Mission) startOperation(g *Game, v map[string]float64) {
	ch := chapterIndex[m.scn]
	if m.legacyGoguryeo19 {
		ch = m.MI + 1
	}
	if ch == 0 || m.classicOps {
		return
	}
	loaded := v != nil
	if !loaded {
		v = map[string]float64{}
	}
	m.op = &operation{g: g, m: m, ci: m.CI, ch: ch, v: v, t: g.Time}
	if !loaded {
		m.op.update()
	}
}
func (o *operation) update() {
	o.t = o.g.Time
	o.next = o.t + 0.49999
	o.points = o.points[:0]
	o.lines = o.lines[:0]
	prev := o.question.key
	o.question = opQuestion{}
	switch {
	case o.ci < 10:
		tickWest(o)
	case o.ci < 21:
		tickNorth(o)
	case o.ci < 28:
		tickLevant(o)
	case o.ci < 49:
		tickEast(o)
	case o.ci < 62:
		tickOcean(o)
	case o.ci < 76:
		tickClassical(o)
	default:
		tickFrontier(o)
	}
	if o.question.key != "" && o.question.key != prev {
		o.minimized = false
	}
}
func (o *operation) done(id string) bool { i := o.m.objIndex(id); return i >= 0 && o.m.Obj[i].Done }
func (o *operation) complete(id string) {
	i := o.m.objIndex(id)
	if i < 0 || o.m.Obj[i].Done {
		return
	}
	o.m.show(o.g, i)
	o.m.complete(o.g, i)
	o.m.fireObj(o.g, id)
}
func (o *operation) once(key string) bool {
	k := "once:" + key
	if o.v[k] != 0 {
		return false
	}
	o.v[k] = 1
	return true
}
func (o *operation) say(t string)       { o.g.msg(t, hexc(0xffdf94)) }
func (o *operation) act(acts ...ScnAct) { o.m.run(o.g, acts) }
func (o *operation) at(at string) fpt {
	if at == "home" {
		return regionAt(o.g.Map.W, o.m.scn.AtS)
	}
	if o.m.facPID(at) < 0 && len(at) > 2 && !strings.Contains(at, ",") {
		if e := o.g.byLabel(at); e != nil {
			return fpt{e.CX(), e.CY()}
		}
	}
	return o.m.target(o.g, at)
}
func (o *operation) nearby(at string, r float64, hostile bool) int {
	p := o.at(at)
	n := 0
	g := o.g
	for _, e := range g.Ents {
		if e.Dead || e.In != 0 || e.T != EUnit || e.Owner < 0 || e.Owner >= len(g.P) {
			continue
		}
		if !hostile && e.Owner != g.Human || hostile && !g.P[g.Human].Enemy(e.Owner) {
			continue
		}
		if (e.X-p.X)*(e.X-p.X)+(e.Y-p.Y)*(e.Y-p.Y) <= r*r {
			n++
		}
	}
	return n
}
func (o *operation) count(at string, r float64) int { return o.nearby(at, r, false) }
func (o *operation) foes(at string, r float64) int  { return o.nearby(at, r, true) }
func (o *operation) hold(key, at string, r float64, minUnits int, seconds float64) bool {
	k := "hold:" + key
	if o.count(at, r) < minUnits {
		delete(o.v, k)
		return false
	}
	if _, ok := o.v[k]; !ok {
		o.v[k] = o.t
	}
	return o.t-o.v[k]+1e-6 >= seconds
}
func (o *operation) mark(key, at, text string) {
	p := opMark{key, text, o.at(at)}
	for i, prev := range o.points {
		if prev.key == key {
			o.points[i] = p
			return
		}
	}
	o.points = append(o.points, p)
}
func (o *operation) status(text string) {
	if text != "" {
		o.lines = append(o.lines, text)
	}
}
func (o *operation) choice(key, prompt, a, b string) int {
	if v := int(o.v["choice:"+key]); v == 1 || v == 2 {
		return v
	}
	if o.question.key == "" {
		o.question = opQuestion{key, prompt, a, b}
	}
	return 0
}
func (o *operation) choose(i int) {
	if (i == 1 || i == 2) && o.question.key != "" && !o.g.Over {
		o.v["choice:"+o.question.key] = float64(i)
		o.say(T("명령 전달") + " · " + T([]string{o.question.a, o.question.b}[i-1]))
		o.question = opQuestion{}
		o.next = o.g.Time
	}
}
func (o *operation) unit(key, at, label string) *Ent {
	p := o.at(at)
	g := o.g
	pid := g.Human
	a := g.spawnGroup(pid, unitID(g.P[pid].Civ, key), 1, int(p.X), int(p.Y))
	if len(a) == 0 {
		return nil
	}
	a[0].Label = label
	return a[0]
}

// The save carries the starting snapshot. Only a victory commits a new outcome.
func (o *operation) remember(key string, value float64) { o.v["carry:"+key] = value }
func (o *operation) past(key string) float64 {
	for i := o.ch - 1; i >= 1; i-- {
		if v, ok := o.g.S.Operations[fmt.Sprintf("%d/%d/%s", o.ci, i, key)]; ok {
			return v
		}
	}
	return 0
}
func operationHistory(src map[string]float64, m *Mission) map[string]float64 {
	if m == nil {
		return nil
	}
	result := map[string]float64{}
	prefix := fmt.Sprintf("%d/", m.CI)
	for k, v := range src {
		if strings.HasPrefix(k, prefix) {
			result[k] = v
		}
	}
	return result
}
func (c *Config) recordOperations(g *Game) {
	if g.S.Campaign == nil || g.S.Campaign.op == nil || !g.Over || g.Winner != teamOf(g.P[g.Human]) {
		return
	}
	o := g.S.Campaign.op
	if c.Operations == nil {
		c.Operations = map[string]float64{}
	}
	prefix := fmt.Sprintf("%d/%d/", o.ci, o.ch)
	for k := range c.Operations {
		if strings.HasPrefix(k, prefix) {
			delete(c.Operations, k)
		}
	}
	for k, v := range o.v {
		if strings.HasPrefix(k, "carry:") && !math.IsInf(v, 0) && !math.IsNaN(v) {
			c.Operations[prefix+strings.TrimPrefix(k, "carry:")] = v
		}
	}
}
