# Independent review of `bytes.ToUpperSpecial`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/SpecialCase.lean) · [Comparison](../../../difftest/bytes/special-case/check.go)

Evidence SHA-256: `e89aaca9f3f54535a79e7cc7122e0e8d48a4db5b583481961dcbb62c1359c361`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `325fa1fbf9c3747a54ff8f29ddc70f5d91a5ff79454ef3242fcad8491bc67b2a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `da2fcaf9b649b2ccea01de0bbf17bb9a6d35045116cc8ed1dd62ef819baa8092`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4aaec5e8de6aa43e63db897ac29847d24f2ff4a24e51fc79894d690ce09176d5`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ee44c49e5b9646a30871e6c2221ea424bf5987c574b96a4ad86a238e0597d3e6`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ca971aa962fbde8cd5b8f6a9acf5efe6da86d9124a2084dedf3c53ed30532f1a`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cbc2ca29b9bdaec6a5d7eeb2a2ad2fc9a47ff90fe2e6b42444bccc91780061aa`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `dbd9f569df3abb750459e9549de87a7c697b9572b87f8727c10f6aebd544ef61`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b470e1ee4f7f6f03952f3257b389a192f3a940eafceab46f9abdef168451ce10`.

I checked the pinned declaration and its scoped Lean model against the previously reviewed evidence and independently replayed the registered boundary, seeded and reviewer cases. Go 1.27.0 darwin/arm64 and Lean agreed within that scope. The control passed the distinguishing cases recorded below. Sample seeds were 17, 2718 and 65537. Previous digest `74809a107cfb1629c77c49853709bd3a2a4d1efc2234cc496108fa71b84b6646`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `777430e1346f0d809f0c90005cc57ff71cf4f3aafe63999d18244d442dc6265a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18181195eb9adf7f164268535b632ac256dacbee64c22ac31eae4bffbbc2ca01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ca4a57ace164ffeccbccfd9e5e903393acc95ce88429113563a9ec39fec0484`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `609a6bf655525422f55b44669b9aeb83c910637463d63fe0a927168549f70f47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b8b804be39356c5951f1618e718e94cd4573a1691fd8ceed92a16a5d12684cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecdc5eba0862534d53773a22ee6b2d66f231cd5c00191b7329278d9d9f2398ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `535700e0dcdc424e13215160e0c2344aa1699792ff61bfc99618939a0f29d5f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfacf74f5126901fe8aaa5dca68eaa3f67679cb669cc49e3ba589c4e109fc581`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4c33e164ad0b8e3108e313211a108afb1cc03f542d09469aef6233e6e168dde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9aa524f012a36f79800ac5bee564f60484bccc93c9f5e7a6cfd0e3ff8a26dee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3715cb0b55ac8690aef91e746d38f6cc881e041f29b5bdd6e444203398b901b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f32e0560e9807ea91c33030c08ac9abc7664e2b2ddc725d9b4f7d7da68b06a67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d8baa49bc7646935fc5db23acb8dde0702d233747e35831c3ae689bdc9b3566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53893c6465b3daf0a7273fb093b70132ee1e3df807a17f95db2da7eaeb467d87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3167699d12b31705689015957f3247046429e8bf168de4540eddada20c41a41a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be7f2026c36382bea598f7e4ecf7dd4946b2f33dd850c28c5d47d2ec63161ea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ec8f099ac12c80d253686454a310f6f9a3bd2f2ad21e3c137cf7cd7bd20dac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c958e70c42fe2c4e70b9c629f48fc82424c2fa2c713d8949a2ef34167845c33f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e977b9943c052eebc1c9caddbef03e1f52a9255b21b92ed7b91b74e21ab3999c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0367467d07a70bc360500ff335efc22e326a270b3edb62eed49dd73bda46eb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c55b2f9687b1b5e78ca36628613ae5f7466fc565536d8e9bb8467a6fedea6eb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2220a075db3cf8c14aaf247ca63be0de12dca1200f99e2708db1c0dc7b4502ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0286bdbbd0c71908cda7d0e8dadf9bc10fa8705318f30603b24ca02fa7350cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `783dbfc4928bf869781eb5cecd30b4bc9eba7b477f9e2644ff064c63e68e50c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4708f31ac855b9ab344c78a4a2c435ac3ee9854615b2e5cc02587fc061e85115`.

Reviewed author commit `6762eff` against Go 1.27.0 `src/bytes/bytes.go:743–745`, `bytes.Map`, and `src/unicode/letter.go` range search and conversion. Tests the signed upper delta, identity hits, default fallback, negative drops, and nonnegative out-of-range output encoded as RuneError. An overlapping range fixture selects the exact midpoint hit. A custom alternating range exercises signed range bounds and int32 intermediate wrap. Native instrumentation also checks nonnil results, input-sized capacity when the output fits, and backing isolation.

Ten independent fixtures passed on all three pinned native entries and the compiled Lean executable. Using unsigned range comparisons changed one fixture, encoding negative mappings as RuneError changed three, and selecting uppercase for titlecase changed four. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/bytes/special-case/review` from the repository root.

The author compared 1,276 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Allocation failure and exact allocator growth capacity remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
