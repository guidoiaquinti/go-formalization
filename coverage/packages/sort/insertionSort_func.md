# Independent review of `sort.insertionSort_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/LocalSorts.lean) · [Comparison](../../../difftest/sort/local-sorts/check.go)

Evidence SHA-256: `5c2ea3d753a200f362cdd72b8c93eb7d665beed2a85e364226aa2bf766076677`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2fdbfdc1eea61475f46da1296767a7ef00dd1e04036e1a336f9c73c19d635434`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `84f238e42ba5ce3bc7cc2e02550332d2cf0583e5e266bc4ee522b6e194061e10`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5ac8b61c8e403bea775c6e66bf6ea47d83c7e12149e918e629077a946474bcbb`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `11608e7742ae7e0eb65c21457a7848efdb850c93666ef1b7f565b7d0f2f6c697`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7b343ac2cee6fc34f22dc655c822dfcc58693992de5dee460628291573475e7f`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `14c82f9a3616f57070e7adba41ca0fbdbd6ce0a660247663a39c5c7d74abdefd`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9b8bed5a1e314aa5b3fe185b64b9824377bf07dc8625c60f04552827bcfa6e48`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ad62ed7bc5bcb035161dcc6489420c13626c92ecdac0fa8b2bd016b5c24f7feb`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `5cd058048e2a71d099f76514f63ca150c654993d2b2db904f9ec3ef43068b529`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `fe288c523f77b0a15c668cb877bf6a5a7583b4a63098bdd8fcfa06d21306a1cb`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `228ae16b47c6193dbbd0319c85bde34265c9e79dcb14a77ce6c59ceb4480e6bd`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `e14a996d24faca93ebcd40c4189018524498be03c68e7fe4af90d7dc26eb5f08`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `cc5897b9845f2c5e52964265db84a27b9fe610586ff4fc1797c79fbec459d961`.

The source advances the outer insertion index and swaps adjacent inversions to the left until reaching the start or an ordered pair. Lean records both the final range and the exact ordered Less and Swap calls. The shared control passed 12 fixed traces and rejected six variant-specific mutants.

Pinned Go 1.27.0 and Lean agreed on 6,653 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `111c95ac092cd254b828aff2a3ad947a6eaaaae8503c73fc3972b508a46d45b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `910556c593932a7200833a4e8a4b92b260705e768b57df44bfdeba6a6c98edcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44af389811ee5d50f334840fe3aaf3c3ba3a8d28098f538a17479ef180d78861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93c32a6205cc632326c053c838438a37818ce4c1d7dcfde12511faa39ed3c2ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c1019cf0b5e03483c78770d4bff351a53e5bfa6484ea7fa6b88cd2a0a572547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c6e2ab40127c6e7e4d85728413227c1eb15ebab2efb5abfbc4fafb72df5c1c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c79195f8db8e9d1339787f639fea091d799c1ac502c06f4363d1415f3953c53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `541694e668b07055f2f6b2f577eb3625afef6574d05ccbe4af1892151a264b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77cb3ad816e2d7683d746deec78c80fb441e2a9a9ba8f57d38be051c562e8fc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5340bc616a3724f1564cc67ca300c286b7ae8dc2a17522162ac2003add12a1cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1552b743ee624acf4a012032ad85bfdf0120fe87f5dfd0eed3cbd5a48640e0f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afc527a939a5491ce7507b83487bc8652e0738fd699e09a80f1a98f73b4964b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af601398b0b68c707b62735529889cc4181eaa72c88ccf583f2d5f7d26ee9445`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf686094963766830cbf8445c8e739df06b6c472ef36a1ed5cdc524190469026`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29b594c3deeb41008693f79b37195bb6ae103ef2f93947d0fa46d29fdb6b043f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18e9ae7e3b17c086b1c05122cd9284d9869b6b7b19dd9694e7199df01a8c7760`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `471fb131075140bd523aab39b94755b0d50e67a37ffce6f911539277fe0f2525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d1ce736009c6ade9c8194f8e5283fe20a9dad6292648c429970dfb25a4b9858`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f8b952127c912538e810455146d3eaa49a64440cd81f4bc0f483c3f45a6574b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e3a75f416ba09346f709a38dacb6c7e61805898e95c3be6ddf97abdb8bf951`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `136329021ce1eacf25e1d1e9c14d94032dec2dbfb953fdfc57afd518f8ff6e7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f980c6376ad43269d44dfa5d483a7944577fc453488fad9d8a1eb3fc4081ff7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1b40c55c0ec0ad69cf5d8a2f05cd40bc4dc461b125936b1e44d14e2b365e977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36f87e30422cf539a9d1e0825618b9eaa2819860720a5691b4eff017b22b808c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f9f64520390b33ec779987659cb0d27c99fc9118468c83bf62ed05ea01502ea`.

I checked the exact pinned Go 1.27.0 declaration, the Lean state model and the private native overlay. The loop compares adjacent values strictly and swaps backwards only while Less is true. Equal values leave the order and callback trace undisturbed. The sentinel fixture confines all swaps to the requested subrange. The overlay records every Less and Swap callback and checks the final array against its independent oracle.

I ran `go run ./difftest/sort/local-sorts/review` on darwin/arm64. Twelve independent literal traces matched native Go and compiled Lean and rejected six variant-specific mutant traces. The author comparison passed 6,653 boundary cases and 60,000 samples with seeds 17, 2718 and 65537 for this declaration. [Reviewer control](../../../difftest/sort/local-sorts/review/main.go)

The scope covers valid half-open ranges, representable index arithmetic and indexed callbacks that return normally.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
