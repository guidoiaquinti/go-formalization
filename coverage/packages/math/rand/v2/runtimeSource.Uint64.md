# Independent review of `math/rand/v2.runtimeSource.Uint64`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/RuntimeSource.lean) · [Comparison](../../../../../difftest/math/rand/v2/runtime-source/check.go)

Evidence SHA-256: `53fb7217f1512706f7c58ba2f0c178f8410b593007e9a33a8c2bbcfca8e71f36`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `502906bf30a4ec62279dd09038c67da11fcfc8d2f1cf9365098e2f82b57f687b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `06d0e3680dd70b3f19b1263f91c4ea0fa913bea071bfb56e15ace636c1699ab4`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e5e49f59e7bacf5ca6a7822b841bf7abe2973e49b92913131d316898804a412e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7b09720f5c8af3286976a684d36819db1706a7c55b0d05299185b56c370676ec`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4ac2261f3c846892c4e764c259a72020661dfc09ae1f3e86c4d2d4843a0f126f`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9b253b78a764a1e2bff26d2f0ae9caaf9ea98221d46d4b516175a8717a867179`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `682bf016286928021423f78bca141276113e5778827f1ae0ec97ee59bebebf89`.

The pinned wrapper forwards the result of exactly one runtime_rand call. The Go overlay calls the wrapper itself from a separately initialized state and observes every returned word and serialized terminal state. Each of the 60,075 transcripts matched the scoped Lean model. The independent public ChaCha8 oracle, anchored by two literal words, agreed for 16 fixtures. It distinguished shifted words, a duplicated second output and unchanged terminal state in all 14 applicable fixtures.

The differential replay used 75 fixed and 60,000 sampled transcripts at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/rand/v2/runtime-source/review/main.go`.
