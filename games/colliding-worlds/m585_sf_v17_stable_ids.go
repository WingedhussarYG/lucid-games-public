package main

import "fmt"

const sfNewUnitBase = 1000000

func sfStableUnitID(key string) int {
	if id, ok := sfLegacyIDs[sfKeyHash("cw/unit-id/", key)]; ok {
		return int(id)
	}

	id := sfNewUnitBase + int(pubKeySeed(key)&0x3fffffff)

	if existing := sfUnitByID[id]; existing != nil && existing.Key != key {
		panic(fmt.Sprintf("SF unit ID collision: %q and %q (%d)", existing.Key, key, id))
	}
	return id
}
