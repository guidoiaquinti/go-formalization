package traceviewer

import (
	"encoding/json"
	"errors"
	"fmt"
	"internal/trace"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestGoLeanMMUDetails(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_MMU_DETAILS_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Window string
		Fail   bool
		Want   string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	makeMMU := func(fail bool) *mmu {
		return &mmu{
			cache:  make(map[trace.UtilFlags]*mmuCacheEntry),
			ranges: []Range{{Start: 3, End: 5, EndTime: 2000000}},
			f: func(trace.UtilFlags) ([][]trace.MutatorUtil, error) {
				if fail {
					return nil, errors.New("test curve error")
				}
				return [][]trace.MutatorUtil{{{Time: 1000000, Util: 0}, {Time: 2000000, Util: 0}}}, nil
			},
		}
	}
	success, failure := makeMMU(false), makeMMU(true)
	for i, tc := range cases {
		m := success
		if tc.Fail {
			m = failure
		}
		rec := httptest.NewRecorder()
		m.HandleDetails(rec, httptest.NewRequest(http.MethodGet, "/?window="+url.QueryEscape(tc.Window), nil))
		got := fmt.Sprint(rec.Code)
		switch rec.Code {
		case http.StatusOK:
			var links []linkedUtilWindow
			if err := json.Unmarshal(rec.Body.Bytes(), &links); err != nil {
				t.Fatal(err)
			}
			if links == nil {
				got += "|null"
			} else {
				for _, item := range links {
					got += fmt.Sprintf("|%d|%d|%s", item.Time, math.Float64bits(item.MutatorUtil), item.URL)
				}
			}
		case http.StatusInternalServerError:
			if rec.Body.String() != "failed to produce MMU data: test curve error\n" {
				t.Fatalf("case %d: unexpected data error %q", i, rec.Body.String())
			}
		case http.StatusBadRequest:
			if !strings.HasPrefix(rec.Body.String(), "failed to parse window parameter ") {
				t.Fatalf("case %d: unexpected parse error %q", i, rec.Body.String())
			}
		}
		if got != tc.Want {
			t.Fatalf("case %d window %q: got %q, want %q", i, tc.Window, got, tc.Want)
		}
	}
}
