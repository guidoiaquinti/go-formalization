# Independent review of `cmd/compile/internal/abt.T.Delete`

**Verdict: FAITHFUL**

Pinned Delete preserves the tree on a miss and updates its root and size on a hit. The model removes the matching pair and returns its recorded payload identity. The fixtures reject ignoring deletion on one row.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the map oracle on 2,880 fixed and 60,000 generated rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures check empty trees, present and missing keys, replacement by a nil payload, reordered insertion, and repeated exhaustion. The model covers valid initialized trees through their normalized entries and opaque payload identities. Private AVL geometry and concurrent use are outside scope. The scoped kernel axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/abt/state/review
```

Evidence SHA-256: `d212b1ebe22da58a3dff561d2f659bf13aae738fd1a369ea13ede40f8f83dad0`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `79c6ca3ee73f5da48b8e47d025ac5ae2b50598003734c3414f6d57ff762e720f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e4b5bfe8b8db55118b365fcf7e09d004f43afceeccd771b3d87effd2cdb06ccf`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `38d8746d1c57b214963fd7069ca51d29fbb3af143d59aeb9b07422660ed73376`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ada5d2e7031bf7beb5c593d84c055d84eaea82e2d98e2d60d481f6f189efa85e`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9b29208fe648ee3823795beb60461a8e062bdde466637299a8c8511f8b4fdb14`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4e5ffee2bdcb7b3208cb269d3e79749d99992a169109f8e591f3f9bfb141b071`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `dc732f54d6d44df318f448c1612ff21110431174e76616201438e2d780d52cbb`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `11380bd8fe5e45b3ad5dde7161a8706e713e7fd4d0ec4bb3ce94fea7048eafb1`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `e8effea85fcfd9f29e97366113675cfda72cbe2c3e0d6dab19b5667968e0c207`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `a2a374534021a91970c3c4ce07700c42751098e2993dbbb8f74c6b03b1de128b`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `92c6b7472c58f923cc7d220990932ee8435a038c7a333eedfecfa5a26efeaf1c`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `7e60c3c8936eadaa74c8abcad4cc0d89f120ecf6aafeacfcda96a4a2678f5993`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `f738b7b0cbba63c9452aca6d361141c1f2023f6faec2d2ea696a03db22811a12`.

The method changes root and size only after finding an entry to delete. The model preserves the ordered contents when the requested key is absent and reports the prior payload for a hit.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 2,880 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed cases and rejected each of 8 mutants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb76c56aa8d5331502a16199a0e25f14156f3151cb96e98a1f151f86fba2d296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bc81040da08a32be5bb290361d804af8f2a91776132b4e32e95f0bd6ee73a54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edf914bd61c37d154f0fa4906917f53392b4367db16a4fe80e35bb5f9fa4f4be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a88d76d284819b00ff4f0fd44c9db376126051bf7178f12eb04bbee9a991d17e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de613408a95ab88e3e199400eb3c87caa775fe3bd6849a220cfe76c94fd2c239`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f2916ad06d5312fe0141abfda7e100d9cc81aa4edb377c38cd30da76781f7cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `544574f178e42da28e621c94d7657b2beec32a496b2718b204e987dc91320b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32cd0ee6b94c31854e905389e351dedc93df38b8781f482963b4c96d214ef867`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `258a3ae177f77999b053d14b3b5073fa4550e94b2cac8eabce4074447115db59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4050c5430960f8d7c786743cd395786aa4ae05a28e98d9c2c7b3fd2733f94e75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd50eaf66fe5710ee550f8025a1b5abdc34e8667a3aad7d72f6eaaf5c6928d34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b2d6f89e467fecff84d7dad5b6814c562bbc73e692986e7f1e33c575d461865`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5497dbe4d69909adb7861855289ac020483b7dfda147f193603c20cee6da3d5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aeb57689873be14622f64ffa155a3dac56b535f2988bbc9bfccff25bc8cc5bce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc3c48adc5704e178f5a8c456e2735fef05b785e1e4e24f36809d909d8c99edd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26c6e8dcbd9ca8b132e59595333b7bcec40eab37b854762ffcebe2d647aa6382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdaa403c72f2326e0fa703f898eafb0ef6f266fdfc3b0d4df7e47781701b2ddc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d01e7214f92a434dad984fe3a98700c264d35a0bfaf93ef8dea3b2a39dc9c9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b10effbc19d78b933608f01c6c81bd0ba85f1c9f0bcd88b29049cc4b11e787b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50f532d635aa8cc6b157d5d34fcd4ba6fe2b5288cf9e759bf3ac780b8592aad4`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
