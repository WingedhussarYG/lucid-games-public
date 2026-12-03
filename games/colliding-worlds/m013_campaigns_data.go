package main

type Camp struct {
	Cont, Name, Civ, Era, Desc string
	Ms                         []*Scn
}

const ancientCont = "고대 문명"

var continents = []string{"유럽", "아시아", "아프리카", "아메리카", ancientCont}

var campData []Camp
