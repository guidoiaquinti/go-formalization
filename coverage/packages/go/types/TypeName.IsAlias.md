# Independent review of `go/types.TypeName.IsAlias`

**Verdict: FAITHFUL**

Evidence SHA-256: `2d8e8875f3e297480920ad41501788fe9d335cd7402fe23d6388ad141b72012a`

Pinned Go compares the package pointer with the canonical Unsafe package and distinguishes universe byte and rune from ordinary Basic names. Named types and type parameters compare owning declaration identity. The original review probe exposed an unmodeled typed-nil Named panic. The revised model and native driver cover the typed-nil Named and TypeParam panics, typed-nil Basic short-circuiting, the default typed-nil Alias path, and nil receivers.

All 477 constructed pinned Go and Lean comparisons passed on darwin/arm64. Fourteen independent literal controls rejected fourteen altered observations.
