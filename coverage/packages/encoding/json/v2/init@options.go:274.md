# Independent review of `encoding/json/v2.init@options.go:274`

**Verdict: FAITHFUL**

Evidence SHA-256: `f59963a34a22d67c55d904da34c390a216bc2ecf15f4747a284d38c8c333b203`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/options.go:274–305`. The installed hooks distinguish the flag presence bit from a populated field or value bit. Both join orders preserve unrelated fields and update only the selected typed entries and their exact flag bits. A typed nil clears the value while leaving it present.

On pinned darwin/arm64, all 800 direct Go and Lean matrix rows passed. The independent native control passed the exact hook, flag and callback witnesses, and six Lean literal comparisons rejected six alternate receipts. [Independent control](../../../../../difftest/encoding/json/v2/typed-options/review/main.go)
