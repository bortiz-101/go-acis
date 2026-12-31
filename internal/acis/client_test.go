package acis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/bortiz-101/go-acis/internal/config"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (fn transportFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	// The client wraps its in-memory request body in io.NopCloser.
	defer func() { _ = r.Body.Close() }()
	return fn(r)
}

func TestGrid2(t *testing.T) {
	client := NewClient(&config.Config{ACISBaseURL: "https://unused.invalid", ACISTimeout: time.Second})
	client.httpClient.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != "POST" || r.URL.String() != "https://grid2.rcc-acis.org/GridData" {
			t.Errorf("unexpected destination: %s %s", r.Method, r.URL)
		}
		var body map[string]any
		want := map[string]any{"grid": 3.0, "county": 37183.0, "date": "2024-01-01", "elems": []any{map[string]any{"name": "maxt"}}}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !reflect.DeepEqual(body, want) {
			t.Errorf("request: %v, err %v; want %v", body, err, want)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"meta":{"id":1},"data":[[2]],"smry":[3]}`))}, nil
	})
	got, err := client.GetGrid2Data(t.Context(), Grid2Request{Grid: 3, County: 37183, Date: "2024-01-01", Elements: []Element{{Name: new("maxt")}}})
	if err != nil || string(got.Meta) != `{"id":1}` || string(got.Data) != "[[2]]" || string(got.SMRY) != "[3]" {
		t.Fatalf("Grid2: %+v, err %v", got, err)
	}
}

func TestClientErrors(t *testing.T) {
	client := NewClient(&config.Config{ACISBaseURL: "https://unused.invalid", ACISTimeout: time.Second})
	fault := errors.New("connection lost")
	client.httpClient.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		if err := r.Context().Err(); err != nil {
			return nil, err
		}
		return nil, fault
	})
	_, err := client.GetGrid2Data(t.Context(), Grid2Request{})
	if !errors.Is(err, fault) {
		t.Errorf("transport: %v", err)
	}

	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	expired, stop := context.WithDeadline(t.Context(), time.Unix(1, 0))
	defer stop()
	for _, ctx := range []context.Context{canceled, expired} {
		if _, err := client.GetStnData(ctx, StnDataRequest{}); !errors.Is(err, ctx.Err()) {
			t.Errorf("got %v, want %v", err, ctx.Err())
		}
	}

	for _, tc := range []struct {
		name   string
		status int
		body   io.Reader
		cause  error
	}{
		{"empty", 200, strings.NewReader(""), io.EOF},
		{"truncated", 200, strings.NewReader("{"), io.ErrUnexpectedEOF},
		{"unreadable", 503, iotest.ErrReader(fault), fault},
		{"unavailable", 503, strings.NewReader("maintenance"), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client.httpClient.Transport = transportFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: tc.status, Status: fmt.Sprintf("%d %s", tc.status, http.StatusText(tc.status)), Body: io.NopCloser(tc.body)}, nil
			})
			_, err := client.GetStnMeta(t.Context(), StnMetaRequest{})
			if tc.cause != nil {
				if !errors.Is(err, tc.cause) {
					t.Fatalf("got %v, want %v", err, tc.cause)
				}
				return
			}
			var upstream *Error
			if !errors.As(err, &upstream) || upstream.Code != "ACIS_ERROR" || upstream.Error() != "ACIS returned 503 Service Unavailable: maintenance" || upstream.Timeout() || upstream.Temporary() {
				t.Errorf("unexpected upstream error: %#v", err)
			}
		})
	}
}

func TestRequestConstruction(t *testing.T) {
	client := NewClient(&config.Config{ACISBaseURL: ":bad"})
	err := client.doJSON(t.Context(), "test", make(chan int), nil)
	var unsupported *json.UnsupportedTypeError
	if !errors.As(err, &unsupported) {
		t.Errorf("encoding: %v", err)
	}
	_, err = client.GetGridData(t.Context(), GridRequest{})
	var invalid *url.Error
	if !errors.As(err, &invalid) {
		t.Errorf("invalid URL: %v", err)
	}
}

func TestUnsupportedArea(t *testing.T) {
	client := NewClient(&config.Config{ACISBaseURL: "https://unused.invalid"})
	client.httpClient.Transport = transportFunc(func(*http.Request) (*http.Response, error) {
		t.Error("unsupported area reached transport")
		return nil, errors.New("unexpected request")
	})
	if _, err := client.GetGeneralData(t.Context(), GeneralRequest{Area: "city"}); err == nil {
		t.Error("accepted city")
	}
}
