# Independent review of `go/types.Unalias`

**Verdict: FAITHFUL**

Evidence SHA-256: `b1ace20b1b9305bb634e9962c7817dc669fd5eb7d5937b31c2ede7119afab7f4`

The public guard recognizes a typed nil Alias pointer as a pass-through. The control rejects converting the typed nil interface to a nil interface.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 1,000 exhaustive fixture rows. Seven fixed reviewer fixtures rejected seven altered observations. The chain and cache identity model is scoped to the finite acyclic fixture domain.
