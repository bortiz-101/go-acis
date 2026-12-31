package acis

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestValue(t *testing.T) {
	var got Value // Reuse the destination so each decode must clear old flags.
	for _, tc := range []struct {
		raw  string
		want Value
	}{
		{`"1.25A"`, Value{Number: new(1.25), Accumulated: true}},
		{`"M"`, Value{Missing: true}},
		{`"T"`, Value{Trace: true}},
		{"0", Value{Number: new(0.0)}},
		{`"0A"`, Value{Number: new(0.0), Accumulated: true}},
		{`"-15.5"`, Value{Number: new(-15.5)}},
		{"-15", Value{Number: new(-15.0)}},
		{"1.25", Value{Number: new(1.25)}},
	} {
		if err := json.Unmarshal([]byte(tc.raw), &got); err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v, err %v; want %+v", tc.raw, got, err, tc.want)
		}
	}
	for _, raw := range []string{`""`, `"ABC"`, `"A"`, `"1.2AA"`, "true", "{}", "[]", "null"} {
		if json.Unmarshal([]byte(raw), &got) == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}

func TestDataRow(t *testing.T) {
	var got DataRow
	if err := json.Unmarshal([]byte(`["2024-01-01",32,"M","T","1.25A"]`), &got); err != nil {
		t.Fatal(err)
	}
	want := DataRow{Date: "2024-01-01", Values: []Value{{Number: new(32.0)}, {Missing: true}, {Trace: true}, {Number: new(1.25), Accumulated: true}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	for _, raw := range []string{"[]", "null", "[42]", `["date","bad"]`} {
		if json.Unmarshal([]byte(raw), &got) == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}

func TestMultiStnDataValues(t *testing.T) {
	var got MultiStnDataValues
	for _, tc := range []struct {
		raw  string
		want MultiStnDataValues
	}{
		{`[[10,"M"],["T","0A"]]`, MultiStnDataValues{{{Number: new(10.0)}, {Missing: true}}, {{Trace: true}, {Number: new(0.0), Accumulated: true}}}},
		{`[10,"20","M"]`, MultiStnDataValues{{{Number: new(10.0)}, {Number: new(20.0)}, {Missing: true}}}},
		{"[]", MultiStnDataValues{}},
		{"null", nil},
	} {
		if err := json.Unmarshal([]byte(tc.raw), &got); err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v, err %v; want %+v", tc.raw, got, err, tc.want)
		}
	}
	for _, raw := range []string{`[[1],2]`, `[[[1]]]`, `[["bad"]]`} {
		if json.Unmarshal([]byte(raw), &got) == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}
