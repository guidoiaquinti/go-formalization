# Independent review of `cmd/compile/internal/types.Type.Fields`

**Verdict: FAITHFUL**

Evidence SHA-256: `4485f97e28b276c05e0d640d822926c8618b2ffcafce0186dbd6f708c3f496f8`

The current Go 1.27.0 darwin/arm64 replay passed 66,144 Go and Lean rows using seeds 17, 2718 and 65537. Two independent fixed Go and Lean controls passed with mutation counts [2, 2, 1, 1, 2, 2, 2, 2, 1, 2, 2, 2]. The direct comparison checks copied metadata and flags, the sum of width and offset, and distinct field and type pointers across the registered receiver shapes.

Previous fingerprint `5dbaf6b4431ce787e600b54992e526aa4ce7c7760ec46b117c582561a15aa14f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41720aeff348a90044ff2638f1aca1e5d961a86e519f670e0c515e99ec9bb48c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01a3120516b12662617eaa561cfa2b3a3cfe1511bd433098290fa0ed28a8f7a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d7c0e6288cda19d69c34ff56faf82f80a86849f27a5153c4edb23e29977a231`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `968ca464f25a62f74ef66e1823d867904a7247a878b16ae4108e50bfa8c9f1c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a397207b7960fe10db2f670142745b1c2af23f9f57a9214c21e7fe00fdf4e44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b7bc015dd58ac6f6b35b313bb36885a8d3edf8ec1802e79f0fbdb2fd2cd377e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40e96a3c0f99a5b48980ac49bd96dfea152ec669cd39d8d7f1323467ecd5b680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5db2899a5a951675af1fa7c2808f551bf63b017c59dd465b3fc77ddae5cc2088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `919bfb6f1f2770052af2664c13831ee0c201f19129f9a2846e1124e2bc420f23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd2f6abf44b5b94f9cf26442e53da629f5f5f3e5f3f979ad1eeab8cf24db2ff4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab6778fe2164631d3a08bb904d095531ead828b469178e60059e5216e02b57c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5010e2fea75e5f8d50e36aa76b9ca5f24c105b436adb03f21df65c4922d097a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a55b00257c52a9bd59eaf2278dc0d62ee0d3a9398db0a4f71a520d6567d5426`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e2ced4d67964a8c30997bc0e1f388423ebee117b3d6e8953cec30708e7b6ce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `340519276ebe1ac96dfda4c78ef7783e8c1a2abe3065c9887ad3767873816adf`.

Returns stored struct field order and capacity, with an empty list normalized to a nil slice. I checked field metadata and pointer preservation, the shallow fresh copy, field end from the stored width, and the two flags independently of other bits. Native checks exact retained slice backing and capacity for nonempty fields, nil for an empty list, and aggregate indexing by type, field, name and offset.

Pinned Go 1.27.0 and compiled Lean agree on 6,144 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise different field and type tokens, true and false flag writes, nonzero spare capacity, and empty structure and result lists. The reviewer checks reject a changed result for each declaration. The claim covers ordinary resolved metadata. Layout calculation and invalid accesses are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/field-metadata/review
```

Evidence SHA-256: `Evidence SHA-256: `194f08d3fdd393081bb4cef9f432ec6b23052c97e53c060d7163a7544997f97a``
