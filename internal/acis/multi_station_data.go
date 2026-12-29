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
	Meta *StationMeta `json:"meta,omitempty"`
	// ACIS gives us a flat list for one day and nested lists for a date range
	Data json.RawMessage `json:"data,omitempty"`
	SMRY json.RawMessage `json:"smry,omitempty"`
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
