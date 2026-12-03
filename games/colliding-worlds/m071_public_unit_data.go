package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed assets/public-unit-specifications.json
var publicUnitRecordsJSON []byte

var publicUnitRecords = func() map[int]json.RawMessage {
	var rows map[int]json.RawMessage
	if err := json.Unmarshal(publicUnitRecordsJSON, &rows); err != nil {
		panic(err)
	}
	return rows
}()

func publicRegisterUnit(f *SFFaction, id int, key, line string) *SFUnit {
	var unit SFUnit
	row := publicUnitRecords[id]
	if len(row) == 0 {
		panic(fmt.Errorf("missing public unit %d", id))
	}
	if err := json.Unmarshal(row, &unit); err != nil {
		panic(err)
	}
	unit.Key, unit.Line, unit.Name = key, line, "부대"
	return f.U(unit)
}
