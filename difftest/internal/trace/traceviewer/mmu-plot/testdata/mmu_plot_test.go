package traceviewer

import (
	"encoding/json"
	"errors"
	"internal/trace"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
)

func TestGoLeanMMUPlot(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_MMU_PLOT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Fail, Mut, Zero, Full bool
		Span, Min, Max        int64
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		util := 0.5
		if tc.Zero {
			util = 0
		}
		data := [][]trace.MutatorUtil{{{Time: 0, Util: util}, {Time: tc.Span, Util: 0}}}
		m := &mmu{
			cache: make(map[trace.UtilFlags]*mmuCacheEntry),
			f: func(trace.UtilFlags) ([][]trace.MutatorUtil, error) {
				if tc.Fail {
					return nil, errors.New("test plot error")
				}
				return data, nil
			},
		}
		flags := "mutator"
		var wantedQuantiles []float64
		if tc.Mut {
			flags = "stw|mut|assist"
			wantedQuantiles = []float64{0, 0.001, 0.01, 0.05}
		}
		rec := httptest.NewRecorder()
		m.HandlePlot(rec, httptest.NewRequest(http.MethodGet, "/?flags="+flags, nil))
		if tc.Fail {
			if rec.Code != http.StatusInternalServerError || rec.Body.String() != "failed to produce MMU data: test plot error\n" {
				t.Fatalf("case %d: unexpected failure response %d %q", i, rec.Code, rec.Body.String())
			}
			continue
		}
		var plot struct {
			XMin, XMax int64
			Quantiles  []float64
			Curve      [][]float64
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &plot); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		if rec.Code != http.StatusOK || plot.XMin != tc.Min || plot.XMax != tc.Max || len(plot.Curve) != 100 ||
			!slices.Equal(plot.Quantiles, wantedQuantiles) || (plot.Quantiles == nil) != (wantedQuantiles == nil) {
			t.Fatalf("case %d: unexpected response status %d, bounds (%d,%d), quantiles %v and %d rows", i, rec.Code, plot.XMin, plot.XMax, plot.Quantiles, len(plot.Curve))
		}
		for j, row := range plot.Curve {
			width := 2
			if tc.Mut {
				width = 1 + len(wantedQuantiles)
			}
			if len(row) != width {
				t.Fatalf("case %d sample %d: got shape %d, want %d", i, j, len(row), width)
			}
			if tc.Full {
				lo, hi := math.Log(float64(tc.Min)), math.Log(float64(tc.Max))
				want := float64(int64(math.Exp(float64(j)/99*(hi-lo) + lo)))
				if row[0] != want {
					t.Fatalf("case %d sample %d: duration %g, want %g", i, j, row[0], want)
				}
			}
		}
	}
}
