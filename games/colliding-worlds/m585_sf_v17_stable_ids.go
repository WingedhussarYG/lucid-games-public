package main

import "fmt"

const sfNewUnitBase = 1000000

func sfStableUnitID(key string) int {
	if id, ok := sfLegacyIDs[key]; ok {
		return id
	}

	h := uint32(2166136261)
	for i := 0; i < len(key); i++ {
		h ^= uint32(key[i])
		h *= 16777619
	}
	id := sfNewUnitBase + int(h&0x3fffffff)

	if existing := sfUnitByID[id]; existing != nil && existing.Key != key {
		panic(fmt.Sprintf("SF unit ID collision: %q and %q (%d)", existing.Key, key, id))
	}
	return id
}
