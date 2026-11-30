# Independent review of `go/types.Selection.Recv`

**Verdict: FAITHFUL**

Evidence SHA-256: `a7a96ee51ff448e84067548611bac08fbcbf66ee26f1bd4008838802b14ecf3e`

The native fixture compares interface identity. Moving from a stored pointer type to the primitive Type fails the fixed observation, and nil is preserved. The nil receiver was checked for the pinned panic category.

The pinned darwin/arm64 Go 1.27.0 and Lean replay matched all 451 cases in the finite constructed metadata pool, plus four fixed controls. The controls rejected seven altered observations and a separate Go backing test rejected copying.
