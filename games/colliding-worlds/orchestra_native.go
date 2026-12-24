//go:build !(js && wasm)

package main

func orchScene(string) bool                                  { return false }
func orchSay(string, string, float64, float64, float64) bool { return false }
func orchVoices(string) bool                                 { return false }
func orchVolume(float64, float64)                            {}
