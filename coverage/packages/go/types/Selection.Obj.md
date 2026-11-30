# Independent review of `go/types.Selection.Obj`

**Verdict: FAITHFUL**

Evidence SHA-256: `4f2c43987d0f890cc20f8f51defaf679f9d48d1b57135f4ca67755b5d283073f`

The native fixture compares object identity independently of the selection kind. Dropping a stored field object fails the fixed fixture. The nil receiver was checked for the pinned panic category.

The pinned darwin/arm64 Go 1.27.0 and Lean replay matched all 451 cases in the finite constructed metadata pool, plus four fixed controls. The controls rejected seven altered observations and a separate Go backing test rejected copying.
