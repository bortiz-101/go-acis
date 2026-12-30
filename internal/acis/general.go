package acis

import (
	"context"
	"encoding/json"
	"fmt"
)

type GeneralRequest struct {
	Area  string    `json:"area,omitempty" binding:"omitempty,oneof=state county climdiv cwa basin"`
	State string    `json:"state,omitempty"`
	ID    string    `json:"id,omitempty"`
	BBOX  []float64 `json:"bbox,omitempty"`
	Meta  *[]string `json:"meta,omitempty"`
}

type GeneralMeta struct {
	ID      string          `json:"id,omitempty"`
	Name    string          `json:"name,omitempty"`
	BBOX    [4]float64      `json:"bbox,omitempty"`
	GeoJSON json.RawMessage `json:"geojson,omitempty"`
	State   string          `json:"state,omitempty"`
}

type GeneralResponse struct {
	Meta  []GeneralMeta `json:"meta,omitempty"`
	Error string        `json:"error,omitempty"`
}

func (c *Client) GetGeneralData(
	ctx context.Context,
	payload GeneralRequest,
) (GeneralResponse, error) {
	area := payload.Area
	switch area {
	case "":
		area = "state"
	case "state", "county", "climdiv", "cwa", "basin":
	default:
		return GeneralResponse{}, fmt.Errorf("unsupported General area %q", area)
	}

	// ACIS wants the area in the URL so drop it from the JSON we send
	payload.Area = ""
	var result GeneralResponse

	err := c.doJSON(ctx, "General/"+area, payload, &result)
	if err != nil {
		return GeneralResponse{}, err
	}

	return result, nil
}
