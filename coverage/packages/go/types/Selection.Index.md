# Independent review of `go/types.Selection.Index`

**Verdict: FAITHFUL**

Evidence SHA-256: `9a2e8e1e619343aee006c5074a0bfc5006ed497e20367b352957706fb8594fdf`

The path order, repeated indexes and signed elements survive projection. The fixed controls reject sorting and collapsing nonnil empty to nil. The native mutation test rejects copying the returned slice. The nil receiver was checked for the pinned panic category.

The pinned darwin/arm64 Go 1.27.0 and Lean replay matched all 451 cases in the finite constructed metadata pool, plus four fixed controls. The controls rejected seven altered observations and a separate Go backing test rejected copying.
