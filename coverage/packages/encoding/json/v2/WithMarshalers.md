# Independent review of `encoding/json/v2.WithMarshalers`

**Verdict: FAITHFUL**

Evidence SHA-256: `74994430ce6225d6f7402144dc0244d631edd3f33193519e5781a9a718503696`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/options.go:251–253`. The dedicated dynamic option type retains the marshalers pointer, including an explicit typed nil. The independent control also invokes the retained callback through Marshal.

On pinned darwin/arm64, all 800 direct Go and Lean matrix rows passed. The independent native control passed the exact hook, flag and callback witnesses, and six Lean literal comparisons rejected six alternate receipts. [Independent control](../../../../../difftest/encoding/json/v2/typed-options/review/main.go)
