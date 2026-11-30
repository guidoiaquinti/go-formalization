# Independent review of `go/types.Selection.Indirect`

**Verdict: FAITHFUL**

Evidence SHA-256: `887a4d8f44e5521f69193f8caf7f65367e8c892cda4c051d6b015196309096fa`

The result is the stored flag independently of the type and kind. Both a fixed true result and a fixed false result reject constant alternatives. The nil receiver was checked for the pinned panic category.

The pinned darwin/arm64 Go 1.27.0 and Lean replay matched all 451 cases in the finite constructed metadata pool, plus four fixed controls. The controls rejected seven altered observations and a separate Go backing test rejected copying.
