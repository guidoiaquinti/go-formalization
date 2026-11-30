# Independent review of `encoding/json/v2.unmarshalersOption.JSONOptions`

**Verdict: FAITHFUL**

Evidence SHA-256: `a9e765d587c8b53cfe92cc4d1bbdd2fe2a8a351735c501f21ffa2164fec3b0ff`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/options.go:271`. The marker permits nil and populated receivers. The native control checks that it neither calls the unmarshal function nor prevents its subsequent use.

On pinned darwin/arm64, all 800 direct Go and Lean matrix rows passed. The independent native control passed the exact hook, flag and callback witnesses, and six Lean literal comparisons rejected six alternate receipts. [Independent control](../../../../../difftest/encoding/json/v2/typed-options/review/main.go)
