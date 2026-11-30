# Independent review of `cmd/compile/internal/bitvec.Bulk.Next`

**Verdict: FAITHFUL**

Reviewed author commit `7fdb093` against pinned Go 1.27.0. The fixture retains prefix capacities six and four across two steps. A separate native control reslices the earlier prefix within capacity and verifies that writes through either view are visible through the other. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree with the independent oracle on 901 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject seven incorrect observations. The scope covers feasible valid allocations and constructor-produced bulk states.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/bitvec/construct/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/bitvec/construct/review`.
Evidence SHA-256: `ae4f35260a0ae2e3738774676a06bd6f183c7dc81d91d9cd870d9b90d7501610`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `413199c9d3af8f62b1c359186ba7b1d720a494c110de3a9b0dc64bf4e799f9b7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `43fd42bac1c6e62ee91c6488fa1fe693c7056c6bbe3ee8b036f5c7f4e638394e`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8e34d73f2cc744b66ad25e8fa75a86087a8c78c8e52f3d85411cfff36ff671a9`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `910fae658cd16a7f9baef44c1db14144320bfd26588632309a009454d136ae35`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b79e2d06ee04fe0222a97e8452e3db496f5ff3f28ef7ec0b97dac267de1a4d31`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `96cb5353c6398f7fdaec55ddac2b5365c7cfa97cb2c86999711531e3986c02e0`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a2e7c84f159ad2f12ec3691e02b47487fd2e4195c10b708c150c0005aee5ea9d`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `fce4385cdf42933c76f0c6a994359a99da975413c14e77747433635efe58d5d5`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `2f000fcb7c6549c12535b0632c3676f12969f7df1902d7becd6a378d94bf5359`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `d32e151e93af6b1b8ea389e53bdbc532f3ec4ea95954ed47bb9cda9aeb8cc0f6`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0f6f1df625188dfb07fb98803651272ee3f59d856a6a9a94b5b754f14ca9fb2f`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `972ec9339ce45f5e8ee8432e539c2c2033ceed564b7ee9bc442390bf6215fe4c`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `68b158effc5dd6ceb0ebd6eff499ab2543af17ccbee68218121b4cfec6070a66`.

Pinned Go returns the prefix as a two-index slice and shortens the remaining view by the full stride. The model matches the prefix, remainder and inherited capacity for the scoped constructor state. The controls rejected shrinking capacity, consuming the wrong number of words and dropping zero-width steps. Native writes also verified both returned slices share the original backing.

The pinned Go 1.27.0 overlay, compiled Lean and the independent word-interval oracle matched 901 fixed cases and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. Four fixed reviewer fixtures passed and rejected seven incorrect observations across the three declarations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8467a61cdb8922b752fb4c9626da0d3b85fb8f0ecc26cc9998cd8da09b1dd838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb3690c57c30c65a6949ab143e4c015d5913e15395cc2d59d12b1349efdd2347`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e56228ff5a057664bb1a9c0bed22383638e401c6391c09108ac17618ed4439d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0677f6dc213fa25162fdbe13ec9fa386618d9eee015edafb35607f79a326bcb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71874e2d8ac88541fd72b87079002ebaf7bdc6b04f8458f939a2a5da76237789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6f7317fa4a629f9180483aff735470a5044cc54a622ac68af6cbfd3478383e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee571622ae505c1e40439778aecda4435344b302befd28234ad07362e1593a6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e280a0a4210ac05865d96090e72028b06b717b7d8dd0bd428464acf16932844c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87835974815367e84d424ae0def22815df6b6220937028bdc74dc8cff7f3769b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3775900716577f79c6e01861c3c07ab794e525615fe27d40e90f1c1035c6dd4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e711a3a6111589d75e026611c73e23645c224cdb1b8f9fa423771c85cb117062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f850d865e57256d7781219e72fd7380d62ddd6e5cdc5eb16c9f877b6e18240c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7e1b8d430e92d94347cfcf829f988cfdc9fa948f2b4f7d41f616114a437e5b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cafcf9d3e16e02e1779407d8114f98298aa08e53be2270234b6bb21119f60f25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25cdcd2169c4d5e4994fbb15b04299a5ad3d56b2beac7d41aa62fd493308eb29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe8ba6e742c88289d0fdf6ab02b9e41dfbbb68ca92d1a9ff545ff2cbaba4f7c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dc57b478514e11d9cc5840b921467b7fc974c7c94cdc30f6d2722ff7ab721f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e19a92d3982f773a42d6333f8eec6afdc24df92d3a84da00c379033a2205ee76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a54999ca564024ff30bd4109fd14bc3fe7313bd170895ff9831590dd169a0aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cefeb016c5eced653b10a9ba7234893a1cfce8d2bcd3598913be5e79fa07394f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0dc1ae33dd71c4791102170f4b07ecbb2284201bc6127ae0a42cd01fd55e73f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
