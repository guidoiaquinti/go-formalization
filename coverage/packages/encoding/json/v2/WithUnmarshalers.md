# Independent review of `encoding/json/v2.WithUnmarshalers`

**Verdict: FAITHFUL**

Evidence SHA-256: `092c73b1ea4c69dae80be94e1656cfd30ebb638855ab63a959e7f49ef252af2a`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/options.go:260–262`. The dedicated dynamic option type retains the unmarshalers pointer, including an explicit typed nil. The independent control also invokes the retained callback through Unmarshal.

On pinned darwin/arm64, all 800 direct Go and Lean matrix rows passed. The independent native control passed the exact hook, flag and callback witnesses, and six Lean literal comparisons rejected six alternate receipts. [Independent control](../../../../../difftest/encoding/json/v2/typed-options/review/main.go)
