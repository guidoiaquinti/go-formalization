# Independent review of `archive/zip.decompressor`

**Verdict: FAITHFUL**

Evidence SHA-256: `ccb6af38cf83db9b2408809d6b48324f26e5a614312d8f6c28e01f407c9e4451`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e9f389e3d9fb23a36654eb5fa51cc32c3e8ca8ec14e0fe55c45839eb11c9d475`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d268ceab14b3d2376837a3f5d98266279b67342c411b68fffc79d179af5a3eac`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4a511a25111c00a7f5419db63e50cd4e15cc941837fd77a4fa856869fa10d998`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d8c53bea0f4a3593b035a4aa45c98e9e36afd8c1c08aa86b02f42c8aebf5c9b6`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c955c7fc895a50ca8d0b91efdeaa28e35a999376a4e8e861d47e3cb8c64d940c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b3ec19446c11e3619ad9f51c681fe0208d11ef14a2dee70894172cb8597f1326`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3a766067ae5ee6127e41bf63188707f1bd544ff5fbf2ce2581ba9efc7f3ce605`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `61bf4daf618209166733ed8dad1418583eee1c4eefe88d5e55e56d07f9e38e10`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `a98ca0971ed1a19d0b6aa88881cdb4ba5fc5a2b1cb3fe91a5bb4b6a606a9b5be`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `4b8e3b8de91468e022a2306f4ca5b451fdfcb52f671b3daf67dd40a8cce51aa7`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `63228d540dae2f1bd73760da055ff651a02dec5ccf70d9ae1fdd4fda81a609ad`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `0d24f657d60af6eb5107f1de2b54b092215281577f64396db690a7123cf1759b`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `3139781379f462092a321a70adfd6413051632f516a27595b4750c0e6454a1cd`.

Pinned Go loads the exact method key and returns nil when the key is absent. A present entry is asserted to the registered function type and returned, including a typed nil. The two Lean theorems expose the missing and registered branches over the modeled registry snapshot. Registration side effects and callback execution are outside scope.

Direct pinned Go and Lean agreed on all 65,536 method IDs in the fixed registry on Go 1.27.0 darwin/arm64. No seeds apply. The reviewer control used built-in, custom, typed-nil and missing keys. Go passed all four results and the next-key mutant failed two. The shared reader-mode differential and override/fallback controls also passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/reader-decompressor/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
