# Independent review of `cmd/compile/internal/abt.T.Insert`

**Verdict: FAITHFUL**

Pinned Insert creates a new entry or replaces the existing payload. The model reports the old identity and retains sorted contents. The fixtures reject ignoring the update on three rows.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the map oracle on 2,880 fixed and 60,000 generated rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures check empty trees, present and missing keys, replacement by a nil payload, reordered insertion, and repeated exhaustion. The model covers valid initialized trees through their normalized entries and opaque payload identities. Private AVL geometry and concurrent use are outside scope. The scoped kernel axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/abt/state/review
```

Evidence SHA-256: `4d00a5948b820909562f4f437e2617435092f88c235a508728e3c543cb9e421a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cc48dde4bc0d0c81cc42b21413b2c62143c81b92f7fca31230c2a283a8827e9c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `53cddd08986161c60f416c5fb67042e1f363b21bad036910289326549c15f0f2`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0c05aa99cfaf72252e097022537bcbd1c4456b7e797fc90ac3e52399bce04865`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fe888927877a7613f2c4409799825e451cbaabc0b8accc927bef8b7ffd32bd6a`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3506e82dbb0868684724bd4e76375269cd2846c1c1f47ed390ddbdbc783ca479`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `606fdace2613194e9bc1b3e995f4cf8d8807bf5885a9db59426b613d4c40e603`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `fd1bd44653b32abcb2e8366aaa22ec311d64286ebf7b070a392770f2547a538c`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d430b35c91095961c110b453ba7f43ba515bd60c38a75ce26cf48abea10b789c`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `f509e956778d6a574ff90e807c38e552ed0f777229921e5872992bd747dbcfd3`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `42495710d1d7af65242be61e981371f01b65323ff4bce9cac45648804bb97e74`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `4b84ec627510837faf766af50df371c28ff314d23e28b9782ae8d55e94a5f743`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `be7912699823c7461a43a2d3c8698b11c984e1d131c573bb970ad11316baa1de`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `74de5fd51bd17d9aeb518e494e89239bc1eb98f189517ff1a80c2309e174382f`.

The public method returns the replaced entry payload or nil, updates the key’s stored payload, and increments size for a new key. The model checks the resulting ordered contents, with balancing outside the claim.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 2,880 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed cases and rejected each of 8 mutants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `183f60b158b616005a13fe5b4de3dc6f7aae6e1cd6a7cffd8db07e8ffb797cc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce685484dcb40c88f5db11c6a246826b2814579e9c0f14ae54c20944f16a6fe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac8db0e12819b53878c403b3b5692c47953455c49fdfb54d45d61e9ee1df635e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c61cfe659550b143c8d4c00f041173d01b089c563d36dabe0caaf7d84929674`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddb97e0fd3eaf7b3375841f8964ac0740406f130aff0d2e5ec53dc3375894611`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c5f5bbe1919483314ab517d3295bede7b05b2f6e9e5f609ab525f4d7b52cbc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff605c53458eb4bb7f3839cbb48c263535d89c81d90ea542aa36ae2b235096de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32608c3dfaaf9fcd92be53e5ba4d3bc12fd02fd58b31679b8efd6defd1e585da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3cf8628fbe4066fcc2a9e139d48fa9fa8eeeef170026bee67a03b3075e3908a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75412b9d9aef689f2bce54774fe54c5d6298382691b03fad6c635b10142a92b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc930c51764a422cb8008090db75d49e185a85ec2d738d5ad53fb61be3981aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3fdb34e159bd52652c53cef36e8999084da609e0bba202f32dc4be948c0dd1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78783a83b95336d97ac361ba5f11a5d7fe465d40315362f5f97e1c1f32476330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daef8fe2e357c43670ce71ff66742975061bc70669a0c9575df51810177569ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d595ff9d10e1d019bf02f052ee35560e38fa4b607b77d6d92a30585988b8c3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fa5df8ad0fec4da4306159d22b6f2d4d80cf747da291644340d844d244c8525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b5d7839e58e551b115576fba8a01995736915b5cf9734486e066552a084ff1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05a093bc536dd74af24cfd682ad5f3b268415827a6e0001dd4788d23bea9a6f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0c0dfa6e98525f22ab45951bf3071bfbf734d75a4d6dfc835b4c69fba7cc1b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffaf848f2c5dba9d52d9c7af1e92f02a09a3b4d7eccd17535e274891a9f28113`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
