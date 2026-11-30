# Independent review of `encoding/json/jsontext.Pointer.Parent`

**Verdict: FAITHFUL**

Evidence SHA-256: `2af5a7ec6d7ddeb1ce26bf1a4b014284ddd0517f4f4af8679a2b9736c1e32df0`

Reviewed pinned Go 1.27.0 `src/encoding/json/jsontext/state.go:121–124`. Slices before the final slash. The literals preserve earlier adjacent or escaped separators and cover input with no slash.

On darwin/arm64, the focused Lean build and all 61,920 native and Lean rows passed using seeds 17, 2718 and 65537. Fourteen independent literal cases rejected fourteen alternatives. Three native-only sequence probes independently check retained cursor behavior across re-entry. [Independent control](../../../../../difftest/encoding/json/jsontext/pointer/review/main.go)
