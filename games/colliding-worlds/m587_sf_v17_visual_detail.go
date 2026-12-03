package main

import "os"

func init() {
	if os.Getenv("V17_VISUAL_OLD") == "1" {
		return
	}

}
