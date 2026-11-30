# Independent review of `encoding/json/jsontext.appendEscapePointerName`

**Verdict: FAITHFUL**

Evidence SHA-256: `cfc27498e96131e4f671acb7889d7db5fccb8050a60e7772a528694e2751f66f`

Reviewed pinned Go 1.27.0 `src/encoding/json/jsontext/state.go:205–219`. Preserves existing prefix bytes, escapes each slash and tilde, and re-encodes other runes. The literals include multiple malformed bytes, truncated UTF-8, and a valid multibyte character.

On darwin/arm64, the focused Lean build and all 61,920 native and Lean rows passed using seeds 17, 2718 and 65537. Fourteen independent literal cases rejected fourteen alternatives. Three native-only sequence probes independently check retained cursor behavior across re-entry. [Independent control](../../../../../difftest/encoding/json/jsontext/pointer/review/main.go)
