package main

func skirmishMainland251(m *Map) []bool {
	labels := make([]int, len(m.T))
	best, bestSize, next := 0, 0, 0
	queue := make([]int, 0, len(m.T))
	for start := range m.T {
		if labels[start] != 0 || m.Occ[start] != 0 || !isLandT(m.T[start]) {
			continue
		}
		next++
		labels[start] = next
		queue = append(queue[:0], start)
		for i := 0; i < len(queue); i++ {
			cell := queue[i]
			for _, delta := range dirs8[:4] {
				x, y := cell%m.W+delta[0], cell/m.W+delta[1]
				if !m.In(x, y) {
					continue
				}
				n := m.I(x, y)
				if labels[n] == 0 && m.Occ[n] == 0 && isLandT(m.T[n]) {
					labels[n] = next
					queue = append(queue, n)
				}
			}
		}
		if len(queue) > bestSize {
			best, bestSize = next, len(queue)
		}
	}
	mainland := make([]bool, len(m.T))
	for i, label := range labels {
		mainland[i] = best != 0 && label == best
	}
	return mainland
}
