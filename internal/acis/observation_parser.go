package acis

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// UnmarshalJSON interprets ACIS observation values.
//
// ACIS uses special suffixes and values to represent observation states:
//
//   - Missing ("M"): ACIS has no usable observation for that date.
//     Number remains nil and Missing is set to true.
//
//   - Trace ("T"): An amount was observed, but it was smaller than
//     the reporting precision. Number remains nil and Trace is true.
//
//   - Accumulated ("1.25A"): The numeric amount represents an
//     accumulated observation rather than a clean observation for
//     only that period. The suffix is removed, the number is parsed,
//     and Accumulated is set to true.
func (value *Value) UnmarshalJSON(data []byte) error {
	raw := string(data)
	if len(data) > 0 && data[0] == '"' {
		if err := json.Unmarshal(data, &raw); err != nil {
			return err
		}
	}
	switch raw {
	case "M":
		*value = Value{Missing: true}
	case "T":
		*value = Value{Trace: true}
	default:
		raw, accumulated := strings.CutSuffix(raw, "A")
		number, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return err
		}
		*value = Value{Number: &number, Accumulated: accumulated}
	}
	return nil
}

func (row *DataRow) UnmarshalJSON(data []byte) error {
	// 0 index is always date in ACIS responses
	var items []json.RawMessage

	err := json.Unmarshal(data, &items)
	if err != nil {
		return err
	}

	if len(items) == 0 {
		return errors.New("observation row is missing its date")
	}

	var date string
	err = json.Unmarshal(items[0], &date)
	if err != nil {
		return err
	}
	row.Date = date

	// everything after the date is a returned value for the query to ACIS
	for _, rawVal := range items[1:] {
		var val Value
		if err := json.Unmarshal(rawVal, &val); err != nil {
			return err
		}

		row.Values = append(row.Values, val)
	}

	return nil
}
