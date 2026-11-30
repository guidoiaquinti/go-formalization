# Independent review of `go/types._TypeSet.IsAll`

**Verdict: FAITHFUL**

Evidence SHA-256: `0e84530efec585523dbf980a3a7276701fe344e26843f971a7d1d821a4dd725c`

An unrestricted term list with a method is a method set but not the all-types set.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 2,085 exhaustive finite fixture rows. Five fixed reviewer fixtures rejected nine altered observations. The model uses already-computed ordered type-set views and callback traces.
