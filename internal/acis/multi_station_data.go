package acis

import (
	"context"
	"encoding/json"
)

type MultiStnDataRequest struct {
	// only send the dates and station filters we actually got
	SDate    string      `json:"sdate,omitempty"`
	EDate    string      `json:"edate,omitempty"`
	Date     string      `json:"date,omitempty"`
	Elements []Element   `json:"elems"`
	County   int         `json:"county,omitempty"`
	CLIMDIV  int         `json:"climdiv,omitempty"`
	CWA      string      `json:"cwa,omitempty"`
	Basin    int         `json:"basin,omitempty"`
	State    string      `json:"state,omitempty"`
	BBOX     []float64   `json:"bbox,omitempty"`
	SIDS     []string    `json:"sids,omitempty"`
	Meta     *[]string   `json:"meta,omitempty"`
	Output   *OutputType `json:"output,omitempty"`
}

type MultiStnDataResult struct {
	Meta *StationMeta       `json:"meta,omitempty"`
	Data MultiStnDataValues `json:"data,omitempty"`
	SMRY json.RawMessage    `json:"smry,omitempty"`
}

// MultiStnDataValues keeps undated observations in rows, even for one day.
type MultiStnDataValues [][]Value

func (data *MultiStnDataValues) UnmarshalJSON(raw []byte) error {
	var rows [][]Value
	if err := json.Unmarshal(raw, &rows); err == nil {
		*data = rows
		return nil
	}
	// ACIS sends a flat list for one day, so wrap it in a single row
	var values []Value
	if err := json.Unmarshal(raw, &values); err != nil {
		return err
	}
	*data = MultiStnDataValues{values}
	return nil
}

type MultiStnDataResponse struct {
	Data  []MultiStnDataResult `json:"data,omitempty"`
	Error string               `json:"error,omitempty"`
}

func (c *Client) GetMultiStnData(
	ctx context.Context,
	payload MultiStnDataRequest,
) (MultiStnDataResponse, error) {
	var result MultiStnDataResponse

	err := c.doJSON(ctx, "MultiStnData", payload, &result)
	if err != nil {
		return MultiStnDataResponse{}, err
	}
	return result, nil
}
