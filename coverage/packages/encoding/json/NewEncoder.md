# Independent review of `encoding/json.NewEncoder`

**Verdict: FAITHFUL**

Evidence SHA-256: `f51ec3e3ead1d768dea06acec6c8ef29cbdb3fc3c2f23375e3abc7784dddef2d`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2_stream.go:124–130`. Retains the supplied writer and starts with the V1 options. The direct stream case confirms default HTML escaping on the exact initially supplied output buffer.

On darwin/arm64, the focused Lean build and all 61,408 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked eleven literal native and Lean rows against eleven alternatives, plus three direct stream cases. [Independent control](../../../../difftest/encoding/json/stream-options/review/main.go)
