# Independent review of `go/types.TypeParam.is`

**Verdict: FAITHFUL**

Evidence SHA-256: `a2e215b4435a55eda7fb677ed39ae10830a9be0953f39075805125d974f8a6fc`

The cached constraint delegates a false result together with the ordered term pointer trace and visits no later term.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 2,085 exhaustive finite fixture rows. Five fixed reviewer fixtures rejected nine altered observations. The model uses already-computed ordered type-set views and callback traces.
