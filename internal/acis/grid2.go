package acis

import (
	"context"
	"encoding/json"
)

// Grid2 uses a separate host until ACIS unifies the grid services.
const grid2URL = "https://grid2.rcc-acis.org/GridData"

type Grid2Request struct {
	Grid     int         `json:"grid"`
	SDate    *string     `json:"sdate,omitempty"`
	EDate    string      `json:"edate,omitempty"`
	Date     string      `json:"date,omitempty"`
	Elements []Element   `json:"elems"`
	LOC      string      `json:"loc,omitempty"` // leave this out for a bbox query
	State    string      `json:"state,omitempty"`
	BBOX     []float64   `json:"bbox,omitempty"`
	County   int         `json:"county,omitempty"`
	Meta     *[]string   `json:"meta,omitempty"`
	Output   *OutputType `json:"output,omitempty"`
}

type Grid2Response struct {
	Meta  json.RawMessage `json:"meta,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
	SMRY  json.RawMessage `json:"smry,omitempty"`
	Error string          `json:"error,omitempty"`
}

func (c *Client) GetGrid2Data(
	ctx context.Context,
	payload Grid2Request,
) (Grid2Response, error) {
	var result Grid2Response

	err := c.postJSON(ctx, grid2URL, payload, &result)
	if err != nil {
		return Grid2Response{}, err
	}

	return result, nil
}
