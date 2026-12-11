//go:build !(js && wasm)

package main

// 데스크톱: 창 안인지는 좌표로만 가린다(cursorInside). 커서 자리는 Ebiten 이 준 그대로 쓴다.
func platformPointerIn() bool { return true }

func platformScreenFill() bool { return false }

// 데스크톱 창에는 게임 위에 다른 막대가 없다: 위쪽 띠는 화면 맨 위 끝뿐이다.
func platformTopRowBand() bool { return false }

func platformEdgeOut(band float64) (dx, dy int) { return 0, 0 }

func platformCursor(x, y, w, h int) (float64, float64) { return float64(x), float64(y) }
