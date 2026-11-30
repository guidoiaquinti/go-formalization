# Independent review of `go/types.IsInterface`

**Verdict: FAITHFUL**

Evidence SHA-256: `98483d2760054c946badcdf5047525896ee89e7d8bd13ed2a2d7cfb31cc248db`

Reports whether Underlying has the interface type tag, even for a typed nil interface pointer. The declaration-specific fixed fixture rejects a mutation that requires a direct interface dynamic type.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
