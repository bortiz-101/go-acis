package acis

import "context"

type StnMetaRequest struct {
	// omit unused station filters so we dont send ACIS empty values or a null bbox
	SIDS     []string    `json:"sids,omitempty"`
	County   int         `json:"county,omitempty"`
	CLIMDIV  int         `json:"climdiv,omitempty"`
	CWA      string      `json:"cwa,omitempty"`
	Basin    int         `json:"basin,omitempty"`
	State    string      `json:"state,omitempty"`
	BBOX     []float64   `json:"bbox,omitempty"`
	Meta     *[]string   `json:"meta,omitempty"`
	Elements *[]int      `json:"elems,omitempty"`
	SDate    *string     `json:"sdate,omitempty"`
	EDate    *string     `json:"edate,omitempty"`
	Date     *string     `json:"date,omitempty"`
	Output   *OutputType `json:"output,omitempty"`
}

type StnMetaResponse struct {
	Meta []StationMeta `json:"meta"`
}

func (c *Client) GetStnMeta(
	ctx context.Context,
	payload StnMetaRequest,
) (StnMetaResponse, error) {
	var result StnMetaResponse

	err := c.doJSON(ctx, "StnMeta", payload, &result)
	if err != nil {
		return StnMetaResponse{}, err
	}

	return result, nil
}
