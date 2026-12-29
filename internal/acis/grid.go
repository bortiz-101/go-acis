package acis

import (
	"context"
	"encoding/json"
)

type GridRequest struct {
	Grid     int         `json:"grid"`
	SDate    *string     `json:"sdate,omitempty"`
	EDate    *string     `json:"edate,omitempty"`
	Date     *string     `json:"date,omitempty"`
	Elements []Element   `json:"elems"`
	LOC      string      `json:"loc,omitempty"` // longitude,latitude for a point query
	State    string      `json:"state,omitempty"`
	BBOX     []float64   `json:"bbox,omitempty"`
	Meta     *[]string   `json:"meta,omitempty"`
	Output   *OutputType `json:"output,omitempty"`
	Image    *ImageSpec  `json:"image,omitempty"`
}

type ImageSpec struct {
	InfoOnly *string        `json:"info_only,omitempty"`
	Proj     *Projection    `json:"proj,omitempty"`
	Overlays []string       `json:"overlays,omitempty"`
	Interp   *Interpolation `json:"interp,omitempty"`
	CMap     *string        `json:"cmap,omitempty"`
	Width    *int           `json:"width,omitempty"`
	Height   *int           `json:"height,omitempty"`
	Levels   []float64      `json:"levels,omitempty"`
}

type GridDataResponse struct {
	// ACIS sends numbers for one point and arrays for a whole area
	Meta     json.RawMessage `json:"meta,omitempty"`
	Data     json.RawMessage `json:"data,omitempty"`
	SMRY     json.RawMessage `json:"smry,omitempty"`
	Error    string          `json:"error,omitempty"`
	DataBBOX [2][2]float64   `json:"data_bbox,omitempty"`
	Levels   []float64       `json:"levels,omitempty"`
	CMap     []string        `json:"cmap,omitempty"`
	Range    [2]float64      `json:"range,omitempty"`
	Size     [2]int          `json:"size,omitempty"`
}

func (c *Client) GetGridData(
	ctx context.Context,
	payload GridRequest,
) (GridDataResponse, error) {
	var result GridDataResponse

	err := c.doJSON(ctx, "GridData", payload, &result)
	if err != nil {
		return GridDataResponse{}, err
	}

	return result, nil
}
