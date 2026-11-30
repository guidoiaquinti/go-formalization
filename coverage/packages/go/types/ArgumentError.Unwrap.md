# Independent review of `go/types.ArgumentError.Unwrap`

**Verdict: FAITHFUL**

Evidence SHA-256: `af6db7538d13217cf7ceafff027d18f329b9e352ff2181b2666c6242b002c05c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `376f21ed6a7a4e32e7c543bf172cc9e2bcc5f0c677f0a9766e4368e188bbca56`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a40dab68fe6086cad3cb735ea979105d38a6917b6c9d3c0158476a31292354da`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2d7a6c85997f7f4c102c077b1f1649938a68132af1eb8f0d199fd385c367d101`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0772e89939cd2a7600b4dede2188ea2abd79a4e096141c06245919055cd22e52`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b90239db82e94faeab8975cd85373d663fd7248c3877199f8b13ddc602b1f818`.

The source returns the original contained error interface without calling its methods. Independent fixtures check typed nil identity, a contained error whose Error method panics, an empty interface and a nil receiver.

I independently replayed 128 fixed and 60,000 sampled argument cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0. The family control passed seven fixed fixtures and distinguished seven altered outcomes.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/error-views/review/main.go`.
