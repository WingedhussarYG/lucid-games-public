//go:build !(js && wasm)

package main

// 데스크톱: 창 안인지는 좌표로만 가린다(cursorInside).
func platformPointerIn() bool { return true }

// platformPointerExit: 데스크톱은 창 밖 커서로 스크롤하지 않는다.
func platformPointerExit() [2]int { return [2]int{} }
