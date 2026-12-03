package main

func r24bBuildMenuFit(cmds []Cmd) []Cmd {
	if len(cmds) > 14 {
		return cmds
	}
	used := map[int]bool{}
	for _, c := range cmds {
		if c.Pos >= 0 && c.Pos <= 13 {
			used[c.Pos] = true
		}
	}
	next := 0
	for i := range cmds {
		if cmds[i].Pos >= 0 && cmds[i].Pos <= 13 {
			continue
		}
		for used[next] {
			next++
		}
		cmds[i].Pos, used[next] = next, true
	}
	return cmds
}
