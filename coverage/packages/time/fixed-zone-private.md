# Independent review of `time.fixedZone`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FixedZone.lean) · [Comparison](../../../difftest/time/fixed-zone/check.go)

Evidence SHA-256: `0f31ba9848720c92a7d23bf222ed3e22b2f54e67091cdf71911ffda26dd9cf69`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcfdac37fc40cee6230454f1515db83dace6227efe2d2da42b61ecf56995fb93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `427c3a00f6b39d366399f114ac211ccfadbd43ff40243c7f99bc0bb36656c484`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e1dfef3719ea0f85a73c7ef8311c005782ddc8def703dc7e35b5f5bf950f15b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35914768cc7940cd48b65ccf967afe9c7a84be7c8037632a55feea0f5a2c8d31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c31db27931e26d6533e6f8216905239eb85ac078b372f62b377df733ab4682a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85acd9fe2d397412ed4a4975766699ecbac755f70721fc80354666dcb653c73f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d76f5a90e67b73060d9ac890a1eecc09c2561810326bdc07a94e005b65ddcd26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84470f0c69828b4f362104f302ec6e356b5f00e2cf7859b7a8f57ef46e7a7fee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fca5b7a6dad8692315eda5adc0a769e6be325a41f9236941c6b50bbbbeb90a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f99bfeba245e568d26f008ab44e22fc95f82f2182393f550e602ff1cb0a0806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38f47b48ee68adb6988b7b62edf4282f39c892e630da94ab2a3fdad24795c5be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30e696495e470a879dc53fb670216322b763d4cfc7b5f7e24c0402846e7d8e38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae8e4368b11070e48d836a8e3ed009730411fc920b0d20dee0cdb8cc46df77e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ee0a8a72ba57e5621eea5a401618d25d0d49431a69e857bdb5936e6a7f0634f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b32dd4d118cfb01d323b6407bcf705af30fe343cf4ac9cd5bfc3b82c7424aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5a9271c05a123b89cd13fcc51e3754a6d9d3aa345dce8dab0711b5401962ed0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `650ca44c76b5f1bbf467c18f0c49e0d7176ca2c664ed56a29479ce3a96f94725`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e873c5781e01acb9657709ccbdf46cd206adbd98574d00b160561e60be14536f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `131a5043e7699f138eacf09666b5d6e47a1beca921a58961e939440a5187f5cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d2da7a21ff47355584cd534526c931c0db9a6df477bfaa7b7c1589c79217666`.

Constructs a fresh location with its single zone, unbounded transition and cached reference. The pinned source reuses an unnamed location only at integral hour offsets from -12 to +14 inclusive. The private constructor allocates a location with one zone, a transition at the minimum signed timestamp, and a cache pointing to that zone. Native checks also observe lookup at both timestamp sentinels.

Pinned Go 1.27.0 and compiled Lean agree on 741 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise cache endpoints, fractional-hour misses, and a raw non-UTF-8 name with an embedded NUL. The reviewer checks reject a changed result for each declaration. The claim covers state and repeated-call identity through the native checks. Synchronization scheduling is outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/fixed-zone/review
```

Previous evidence digest: `f26573f52d435d9b19cf9f5f8a398ab5bf52c694d4ab505cc81b364010cded81`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The private constructor creates one fixed zone and one unbounded transition, with a cached pointer to the zone cell. Native identity checks distinguish fresh calls and the cache reference. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 741 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `9c207f607a8321cbe2f9a32cc21457402a1139c2f31cd7fb43d9ce546e6a9a50`.
