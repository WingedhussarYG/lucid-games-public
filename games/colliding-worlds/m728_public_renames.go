package main

// Keys renamed in 2.5.2-public.10.
//
// Unit, line, ability, mode and civilisation keys that came from other works
// were given neutral names. Saves of earlier public releases (and private
// saves converted by m077) still hold the old keys, so every key read from a
// save goes through pubRenameKey. The old keys are never named in source:
// pubRenameKeys and pubRenameWords (m729) are keyed by sfKeyHash of the old
// value. Unit IDs and look seeds stay those of the old keys (m569, m729), so
// codenames, looks and saved unit numbers do not change.

import (
	"crypto/sha256"
	"encoding/binary"
	"strings"
)

// sfKeyHash is the first 8 bytes of sha256(prefix + s).
func sfKeyHash(prefix, s string) uint64 {
	h := sha256.Sum256([]byte(prefix + s))
	return binary.BigEndian.Uint64(h[:8])
}

func keyFNV(key string) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(key); i++ {
		h ^= uint32(key[i])
		h *= 16777619
	}
	return h
}

// pubKeySeed is the FNV-1a hash a unit key had before it was renamed (or of
// the key itself), so the look variant and the new-unit ID stay as they were.
func pubKeySeed(key string) uint32 {
	if v, ok := pubKeySeeds[sfKeyHash("cw/key-seed/", key)]; ok {
		return v
	}
	return keyFNV(key)
}

// pubRenameKey returns the current name of a key read from an older save.
func pubRenameKey(k string) (string, bool) {
	if k == "" {
		return k, false
	}
	if v, ok := pubRenameKeys[sfKeyHash("cw/rename/", k)]; ok {
		return v, true
	}
	if !strings.Contains(k, "_") {
		return k, false
	}
	// keys put together at run time: rewrite the renamed word runs
	words := strings.Split(k, "_")
	var out []string
	changed := false
	for i := 0; i < len(words); {
		hit := false
		for n := min(4, len(words)-i); n >= 1; n-- {
			if words[i] == "" {
				break
			}
			if v, ok := pubRenameWords[sfKeyHash("cw/rename-seq/", strings.Join(words[i:i+n], "_"))]; ok {
				out = append(out, v)
				i += n
				hit, changed = true, true
				break
			}
		}
		if !hit {
			out = append(out, words[i])
			i++
		}
	}
	if !changed {
		return k, false
	}
	return strings.Join(out, "_"), true
}

func pubRename(s *string) bool {
	if n, ok := pubRenameKey(*s); ok {
		*s = n
		return true
	}
	return false
}

func pubRenameMap[V any](m map[string]V) map[string]V {
	if m == nil {
		return nil
	}
	var moved map[string]V
	for k, v := range m {
		if n, ok := pubRenameKey(k); ok {
			if moved == nil {
				moved = map[string]V{}
			}
			moved[n] = v
			delete(m, k)
		}
	}
	for k, v := range moved {
		m[k] = v
	}
	return m
}

// pubRenameSave converts the renamed keys of a decoded save. It returns the
// number of keys it changed.
func pubRenameSave(meta *SaveMeta, sg *SaveGame) int {
	n := 0
	mods := modSaveKeys(sg) // ids of user mods are never old keys (m734_mods.go)
	c := func(s *string) {
		if modKeyProtected(mods, *s) {
			return
		}
		if pubRename(s) {
			n++
		}
	}
	c(&meta.Mode)
	c(&sg.S.Mode)
	for i := range sg.S.Players {
		c(&sg.S.Players[i].CivKey)
	}
	for i := range sg.Players {
		p := &sg.Players[i]
		c(&p.CivKey)
		if p.Tier != nil {
			t := map[string]int{}
			for k, v := range p.Tier {
				c(&k)
				if v > t[k] {
					t[k] = v
				}
			}
			p.Tier = t
		}
	}
	for _, f := range sg.AbilityFields {
		if f != nil {
			c(&f.Key)
		}
	}
	for i := range sg.ModCivs {
		c(&sg.ModCivs[i].Base) // the stock faction a mod's faction falls back to
	}
	for i := range sg.Kuli {
		e := &sg.Kuli[i].E
		for j := range e.BQueue {
			c(&e.BQueue[j].Line)
		}
		c(&e.CheatUnit)
		if e.Ab != nil {
			c(&e.Ab.PKey)
			for k := range e.Ab.Cool {
				if _, ok := pubRenameKey(k); ok {
					n++
				}
			}
			e.Ab.Cool = pubRenameMap(e.Ab.Cool)
		}
	}
	return n
}
