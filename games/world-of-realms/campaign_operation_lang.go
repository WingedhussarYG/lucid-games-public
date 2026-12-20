package main

import "strings"

// Keep the added scenario strings separate from the generated base catalogues.
// Key, then the six translations in a fixed order. Older entries take priority
// for labels shared with units or other parts of the game.
func localiseOperations(code string, catalog map[string]string) {
	col := map[string]int{"en": 1, "es": 2, "ja": 3, "zh": 4, "fr": 5, "de": 6}[code]
	if col == 0 {
		return
	}
	data, err := langFS.ReadFile("assets/lang/operations.tsv")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) == 7 && fields[col] != "" && catalog[fields[0]] == "" {
			catalog[fields[0]] = fields[col]
		}
	}
}
