package main

import (
	"fmt"
	"strings"
)

const g8PenCap = 15

func g8DescMore(f *SFFaction, k BKind, d string) string {
	switch {
	case k == BNursery && !strings.Contains(d, "최대"):
		return fmt.Sprintf("%s 가축을 최대 %d마리까지 넣을 수 있습니다.", d, g8PenCap)
	case k == BAirbase:
		return g8LevAirbaseDesc(f, d)
	case (k == BCastle || k == BTownCenter) && f.civ != nil && k == g8RelicStoreK(&Player{Civ: f.civ}) && !strings.Contains(d, "유물"):
		return d + " 사원이 없는 진영이라 이곳에 유물을 보관할 수 있습니다."
	}
	return d
}
