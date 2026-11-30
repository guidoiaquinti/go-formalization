# Independent review of `runtime.alignDown`

**Verdict: FAITHFUL**

Evidence SHA-256: `8a6ea61d7af640a108e545beb236f348ab99293e0a3b6b80e3883f7106fa47d8`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b6b952642f13d08124f6f7c2c4780c835748358b7b5d338bf54f9f083421b5af`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `528bd38ab6832f288e5d54b430d680b203b59aa5b0a286bdf7c952bbed00d607`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `15ef7cf0342f1c1789947a14872b1367ee4d5cd419c5be7b498e6a22d00d729a`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aea66584c14001d49951326a96b70b0360299ffcd345ff47b2d07e273d52ba82`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `dfb426fddfdda97ce4c988d0b424336e2d9d726d131962d8e831c7fc6b0f2416`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1a9dd12e8963e1ebf04a1a6e1a7f122cdf29a4d840c8f45aec988b5d49053532`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `bf48b5b1a8f96c408054c252509323ff3374adfef0e9ae0112d428400787f96f`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `2b8eaad2aea68d1d1f43e56ee1337a3e94d0cb90130a1c69115db3d2679907f3`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `f2e7478bce6a6d18eafadd2d48203d7b3be7c88215dfa6390164308e84590b63`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `7a7c17675381de98839a0a99b15a676f8ad735f64039284f000298c7039be91a`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `507753ea25a7419d13c4e1aef2dc40f79d2d183414047d24829659a5e5f04c7e`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `90c151b65b8e47d938ec9eb100360f155d435bcce61700e3cf568e494da98775`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `98a3171fcf59d12214e73c799982865b8e5c7869212c5f1f6e2a1245ffaa734f`.

Pinned Go subtracts one from the native-width alignment word and clears the resulting set bits in the input word. The Lean theorem characterizes every output bit. It covers raw zero and non-power-of-two values as well as the documented power-of-two condition for interpreting the result as mathematical alignment. The independent oracle scans all bits rather than relying on the source mask expression.

Pinned Go 1.27.0 on darwin/arm64 and Lean agreed on 400 boundary inputs and 60,000 samples using seeds 17, 2718 and 65537. Lean also passed 272 boundary inputs and 60,000 samples at width 32. The four fixed reviewer cases passed on native Go and both Lean widths. Arithmetic floor alignment and using the unadjusted mask failed two and three cases respectively.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/align-down/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
