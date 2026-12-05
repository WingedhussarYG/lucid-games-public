//go:build !(js && wasm)

package main

// 데스크톱: 창 안인지는 좌표로만 가린다(cursorInside).
func platformPointerIn() bool { return true }
