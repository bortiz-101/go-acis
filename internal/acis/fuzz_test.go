package acis

import (
	"encoding/json"
	"testing"
)

func checkObservations(t *testing.T, values []Value) {
	t.Helper()
	for i, v := range values {
		if v.Missing && v.Trace || (v.Missing || v.Trace) != (v.Number == nil) || v.Accumulated && v.Number == nil {
			t.Fatalf("inconsistent observation %d: %+v", i, v)
		}
	}
}

func FuzzValueUnmarshalJSON(f *testing.F) {
	for _, s := range []string{"0", `"M"`, `"T"`, `"1.25A"`, "null", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var v Value
		if json.Unmarshal([]byte(s), &v) == nil {
			checkObservations(t, []Value{v})
		}
	})
}

func FuzzDataRowUnmarshalJSON(f *testing.F) {
	for _, s := range []string{`["2024-01-01",0,"T","M","1A"]`, `["date"]`, "[]", "null", "["} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var row DataRow
		if json.Unmarshal([]byte(s), &row) == nil {
			checkObservations(t, row.Values)
		}
	})
}

func FuzzMultiStnDataValuesUnmarshalJSON(f *testing.F) {
	for _, s := range []string{`[0,"M"]`, `[["T"],["2A",3]]`, "[]", "null", "[["} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var rows MultiStnDataValues
		if json.Unmarshal([]byte(s), &rows) == nil {
			for _, row := range rows {
				checkObservations(t, row)
			}
		}
	})
}
