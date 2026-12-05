# Independent review of `runtime.MemProfile`

**Verdict: FAITHFUL**

Evidence SHA-256: `78791234cced4dc7dd6a580934c127d9b5eb713129e21478992baa727565ae45`

The pinned uninstrumented declaration passes the destination slice length to `memProfileInternal` and copies each accepted record using `copyMemProfileRecord`. In the settled-bucket scope, the source counts and selects records using `inuseZero` before invoking the copier. The four registered theorems establish exact count and complete record selection for sufficient lengths and zero writes for short lengths, with each flag proved separately. The model's input records are already in public profile representation; the comparison exercises the real Go wrapper and does not model profile collection, fallback before the first GC, concurrent changes, or record order.

On Go 1.27.0 darwin/arm64, the author comparison passed twelve settled snapshots plus two nil count probes with no random seeds. It checks full record multisets at each sufficient length, including both byte counters, both object counters and all 32 raw stack slots. The Go fixture confirms the identities and exact counters of retained and reclaimed allocations and checks that every untouched destination slot retains its sentinel.

The earlier object-count-only comparison passed after flipping the low bit of `AllocBytes` for a non-designated record in the all-sites exact-fit capture. The repaired comparison rejected that same mutation and independently rejected flipping the low bit of stack slot 31 in that record. Each failed at the full profile record multiset comparison while leaving the two designated allocation sites alone.

The independent reviewer control adds a partially live allocation site with three allocations and two frees plus a fully reclaimed site. For both flags it uses offset subslices of a larger sentinel-filled array, requires that short lengths leave every slot untouched, and requires that exact-fit copies change only their intended interval. The partially live site must appear with exact byte and object counters in both results. The fully reclaimed site's presence must follow the flag.

Run `make diff TARGET=runtime PACKAGE=runtime SYMBOL=MemProfile` and `go run difftest/runtime/mem-profile/review/main.go`.
