# Independent review of `archive/zip.Reader.decompressor`

**Verdict: FAITHFUL**

Evidence SHA-256: `92423fd472fdbdd4bcdd8618fc659f4ef87da08f9402169de740f3aeda1feb23`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ca61f36353a7d433b61211f5256046dbd476f6b241fa3195afa6222c8a7f86ec`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f02c9d797f5b15e09578e2528801e04c899b3f8511f6d4057c3627cb016afdd1`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `428d55ae5cd24781f079327186276fb076287aaf50fb4b120bf7c545d855db5c`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `25cf23501a36a519088e04662623b1cae5fb3118ca89fcf631abd00d5ae3924c`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fbb842b2f37b2821207c9521486a1fe216e392313ef1ab1607c87ee0e886630a`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e023878ebe049efba08ae85b4d8276463beb040e77b7ed9c1e275ab88b6c9dd4`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `cfbe80805959d9fef5eef813d9deec54484e5c24ad1c07ac9067e68d4c76a196`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `889ae3de4728aa14f08f916fe95fe0a3a27dbde8a6459afce5d82bc7a4c35d6a`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `3e6a9177f32afbb7c8bd2139693902dd201b8d53304561e50d8d3a005545cedf`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c145b16debb26d3c5f2477ad595b3e912d73e488451a8ec1ad367ee0631f2813`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `011b7bdcae6d92d2488e96e38d90c2f77d3024d7b5e4e1e933459b2dd5cdf20e`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `1318b53faadd0f01d647b9ec9fcf654637f494c234100cff6d4e140defebb4f2`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `638f4035edbc5f352b3099f777834a091faf9f00da67c137d67559a1bae55b7f`.

The pinned method reads the local map at the requested method ID. It calls the global lookup only when that result is nil. The Lean model collapses a missing key and a stored nil before making the same choice. The three theorems distinguish a nonnil override, a nil value at the requested key and a missing key. Registry storage and decompressor execution are outside the modeled claim.

The Go overlay and compiled Lean agreed across all 65,536 method IDs in each of four registry profiles on Go 1.27.0 darwin/arm64. No random seeds apply. The reviewer control used one local override and one stored nil value. Pinned Go passed both fixtures. Always selecting the global callback and always selecting the local map entry each failed exactly one.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/reader-decompressor/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
