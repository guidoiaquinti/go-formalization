# Independent review of `encoding/json/jsontext.unescapePointerToken`

**Verdict: FAITHFUL**

Evidence SHA-256: `82e87ac80ae8f62591bf6ae88e1f35e4e309cba4f54327f867998548cad99686`

Reviewed pinned Go 1.27.0 `src/encoding/json/jsontext/state.go:155–163`. Unescapes tilde-one before tilde-zero without cascading a decoded tilde into a new escape. The literal cases verify tilde-zero-one, an unsupported escape, and unchanged malformed UTF-8.

On darwin/arm64, the focused Lean build and all 61,920 native and Lean rows passed using seeds 17, 2718 and 65537. Fourteen independent literal cases rejected fourteen alternatives. Three native-only sequence probes independently check retained cursor behavior across re-entry. [Independent control](../../../../../difftest/encoding/json/jsontext/pointer/review/main.go)
