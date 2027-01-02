package apihttp

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bortiz-101/go-acis/internal/acis"
	"github.com/bortiz-101/go-acis/internal/config"
	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	m.Run()
}

func checkJSON(t *testing.T, got, want string) {
	t.Helper()
	var actual, expected any
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Error(err)
		return
	}
	if err := json.Unmarshal([]byte(got), &actual); err != nil || !reflect.DeepEqual(actual, expected) {
		t.Errorf("got %s (err %v), want %s", got, err, want)
	}
}

func request(t *testing.T, router http.Handler, method, path, body string, status int, want string) {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != status {
		t.Fatalf("%s %s: got %d %s, want %d", method, path, w.Code, w.Body, status)
	}
	if want != "" {
		if !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
			t.Errorf("unexpected content type: %s", w.Header().Get("Content-Type"))
		}
		checkJSON(t, w.Body.String(), want)
	}
}

func TestLocalRoutes(t *testing.T) {
	// No client: any accidental dispatch fails the test without contacting Grid2.
	router := CreateRouter(nil)
	request(t, router, "GET", "/health", "", 200, `{"status":"healthy"}`)
	request(t, router, "GET", "/unknown", "", 404, "")
	request(t, router, "GET", "/api/stn-data", "", 404, "")
	const invalid = `{"code":"INVALID_JSON","message":"Invalid JSON payload"}`
	for _, route := range []string{"stn-data", "stn-meta", "multi-stn-data", "grid-data", "grid2-data", "general-data"} {
		request(t, router, "POST", "/api/"+route, "{", 400, invalid)
	}
	request(t, router, "POST", "/api/general-data", `{"area":"city"}`, 400, invalid)
	request(t, router, "POST", "/api/grid-data", `{"grid":"bad"}`, 400, invalid)
}

func localRouter(t *testing.T, handler http.HandlerFunc) http.Handler {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return CreateRouter(acis.NewClient(&config.Config{ACISBaseURL: server.URL, ACISTimeout: 3 * time.Second}))
}

func checkFlow(t *testing.T, route, payload, path, forwarded, upstream, want string) {
	t.Helper()
	type call struct {
		method, path, body string
		header             http.Header
		err                error
	}
	calls := make(chan call, 1)
	router := localRouter(t, func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		select {
		case calls <- call{r.Method, r.RequestURI, string(body), r.Header.Clone(), err}:
		default:
			t.Error("duplicate ACIS request")
		}
		_, _ = io.WriteString(w, upstream)
	})
	request(t, router, "POST", "/api/"+route, payload, 200, want)
	select {
	case got := <-calls:
		if got.err != nil {
			t.Fatal(got.err)
		}
		if got.method != "POST" || got.path != path {
			t.Errorf("got %s %s, want POST %s", got.method, got.path, path)
		}
		for _, key := range []string{"Accept", "Content-Type"} {
			if got.header.Get(key) != "application/json" {
				t.Errorf("%s: %q", key, got.header.Get(key))
			}
		}
		checkJSON(t, got.body, forwarded)
	default:
		t.Fatal("no ACIS request")
	}
}

func TestEndpointFlow(t *testing.T) {
	const gridFields = `,"data_bbox":[[-79,35],[-78,36]],"range":[1,2],"size":[2,1]}`
	for _, tc := range []struct {
		name, route, path       string
		payload, upstream, want string
	}{
		{"station_range", "stn-data", "/StnData",
			`{"sid":"KRDU","sdate":"2024-01-01","edate":"2024-01-02","elems":[{"name":"pcpn"}],"meta":["name"]}`,
			`{"data":[["2024-01-01","M"],["2024-01-02","1.25A"]],"smry":["T"]}`,
			`{"data":[{"date":"2024-01-01","values":[{"missing":true}]},{"date":"2024-01-02","values":[{"number":1.25,"accumulated":true}]}],"smry":[{"trace":true}]}`},
		{"station_day_error", "stn-data", "/StnData",
			`{"sid":"bad","date":"2024-01-01","elems":[{"name":"maxt"}]}`,
			`{"error":"unknown station"}`, `{"error":"unknown station"}`},
		{"metadata", "stn-meta", "/StnMeta",
			`{"sids":["KRDU"],"state":"NC","county":37183,"bbox":[-79,35,-78,36],"elems":[1]}`,
			`{"meta":[{"name":"Raleigh","ll":[-78.8,35.9]}]}`,
			`{"meta":[{"name":"Raleigh","ll":[-78.8,35.9]}]}`},
		{"stations", "multi-stn-data", "/MultiStnData",
			`{"sids":["KRDU","KAVL"],"date":"2024-01-01","elems":[{"name":"maxt"}]}`,
			`{"data":[{"data":[0]},{"data":["M"]}]}`,
			`{"data":[{"data":[[{"number":0}]]},{"data":[[{"missing":true}]]}]}`},
		{"stations_range", "multi-stn-data", "/MultiStnData",
			`{"state":"NC","sdate":"2024-01-01","edate":"2024-01-02","elems":[{"name":"pcpn"}]}`,
			`{"data":[{"data":[["T"],[2]],"smry":[2]}]}`,
			`{"data":[{"data":[[{"trace":true}],[{"number":2}]],"smry":[2]}]}`},
		{"point", "grid-data", "/GridData",
			`{"grid":3,"loc":"-78,35","date":"2024-01-01","elems":[{"name":"maxt"}]}`,
			`{"data":32` + gridFields, `{"data":32` + gridFields},
		{"area", "grid-data", "/GridData",
			`{"grid":3,"bbox":[-79,35,-78,36],"image":{"width":300,"levels":[1,2]},"elems":[{"name":"pcpn"}]}`,
			`{"meta":{"units":"in"},"data":[[1,2]],"smry":[3]` + gridFields,
			`{"meta":{"units":"in"},"data":[[1,2]],"smry":[3]` + gridFields},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkFlow(t, tc.route, tc.payload, tc.path, tc.payload, tc.upstream, tc.want)
		})
	}
}

func TestGeneralAreas(t *testing.T) {
	const filters = `{"state":"NC","meta":["geojson"]}`
	const response = `{"meta":[{"id":"37","bbox":[-84,33,-75,37],"geojson":{"type":"Point","coordinates":[-78,35]}}]}`
	for _, area := range []string{"", "state", "county", "climdiv", "cwa", "basin"} {
		payload := filters
		if area != "" {
			payload = `{"area":"` + area + `",` + filters[1:]
		}
		path := "/General/" + area
		if area == "" {
			path = "/General/state"
		}
		checkFlow(t, "general-data", payload, path, filters, response, response)
	}
}

func TestBadGateway(t *testing.T) {
	router := localRouter(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(503)
		_, _ = io.WriteString(w, "offline")
	})
	for _, route := range []string{"stn-data", "stn-meta", "multi-stn-data", "grid-data", "general-data"} {
		request(t, router, "POST", "/api/"+route, "{}", 502, `{"code":"ACIS_ERROR","message":"ACIS returned 503 Service Unavailable: offline"}`)
	}
}

func TestInvalidUpstreamJSON(t *testing.T) {
	router := localRouter(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "{")
	})
	request(t, router, "POST", "/api/stn-meta", "{}", 502, `{"code":"ACIS_ERROR","message":"decoding error: unexpected EOF"}`)
}
