# Independent review of `sort.rotate_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/RangeMoves.lean) · [Comparison](../../../difftest/sort/range-moves/check.go)

Evidence SHA-256: `566a31486fb17febc9d7aa2b8433ae9723477ac7c41927aa10c437582b8c00dd`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a22c67653d027e0ffec50a74ca97f62730710a371ca27327a7ece7b746bb4ddb`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5702ccec9250b697e703a283cdac2b9c525285719347590f3293fb55996af8b2`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cba900e17a466325f0b6ef875ba48cd0b3691c7ad64eca68a350d1abf9dabe84`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `450bfe55f43081154decf0e23cdd328155852353389cb26b812d5b2b63cbbc06`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d668e2f23a895477369c3d7fd03451e2a28a70e83e9fd1ad7e918f8fdf3afa0f`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `98a73ac3b4d3763899111a3675dbd0d877be4933b8696957fefe0c4de63d8e4a`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b544ea8a53df5ab8f093cdff1b614c9731c7c504dca60789c19e4bc4fc4b4c71`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d1a0bd1e93ba7e67f72b7221a71d59939e60ad5a6d4b9aaeb5897ed3b34724f7`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `31500f48e2bea09467555f3ebdbe2f3d797d88e0551cf4f8a83b85026dc28803`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `a6e658679dad95ee26603ba3cc7795016c8a580808ef1c44b908fa345476d400`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `3fd7bb9c06e51bfa0d99152f2626681233a5c42353b36fc70210904d9f47c3f8`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `cc3bd6c0b552d5946526ebf5047767affbc95ac370854c0c2d508eac2226f582`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `b280c124bea925a60567d93585e51752703ce8c291c5c499b52462c41e7c4dcd`.

The source repeatedly exchanges the shorter block and reduces the longer remainder, finishing with equal lengths. The Lean trace follows those steps and bounds the count. A single empty block is outside the recorded source precondition.

Pinned Go 1.27.0 and Lean matched on 1,092 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. Six mutations were rejected across 16 fixed trace observations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad0eb7f39077536232fb4b579c347d39783329e289dbd15cef45a0df2e8dbf91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fce809e862cfeb65842d486be4c4c772e1914a152ed04b6da2902e7ed98e4e1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4f99a32e65c9ea37060d82ce1e2b74c08629d46a1020ee744792fe71c45095b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8df65cdf1323fdadf474ef9ef0ec59a18998858e717c885f08668ca2626e338c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42e187dae72c5a523284541c1d8b7b14fddcaca5ae083c5b8e8dd859b92e9320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ade77292d30720ce4ad9336a620fe52f1b521fe2e5ce0dffdd250a634e26125e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9621b9fd4a4ddb77228c56e87fa27cc3215ba693d4e0089e328386ff75f3058`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8864a6c28b4da4dfa2f279411841956d233d20cb3cd42ec0ba54e011e2a2b99a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9da98c55518c49c5bf5872ba3f125ad5b0f7275fe60f1df3a04e703a4404f4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f597a151831b1bc6667e74b086aa30b107e6c2b3c024ae16fecaa241434d04c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6951e1232544e6b6d39e3df210828519e24f9c71f36836f6fda23e4f0e5e856f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc674923a1be5f4505a4a7024cb9d215fade6f4230c37bc8e730c3265cbe863a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f1a9548e119017619db1b493db7ead5939ecde5b2ca13cea58626bd78b1abab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19c0d02ab5d6a689bee5cdaac99c12a85bfc021c5a31057aee3d32f2ed601c2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bae994b68d4375b30894e0e7be43623ce697b8a1d0150796d6c37d0a51ed2a1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fcd0a8c91d009655f63a3e66c0910b1135f66499dfc9d9c6cb4dd333db2f2e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aea8c4de2ab8e8969bb42cb73501da5ca598b560b117753f533bdc2f4e9dd49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e0366b9c04621ef716c73fc46769a5518f1f7a20d1dbe19c882863fa19e6459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d186a5ae6125bf5f9f05a185ca71e6a8257cf5ee353a705f5d62b9a1216a4338`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dd3864f7d442970cacdc10cf8c2fca387984fb1ac45f4baa3d0da7c8e15e5a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22028b6a1736e4cbf13a1baa26916c6749a84fb1e5858093d2bbe83c1f020ae4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `630f59c6a499625e3d858f2e6a70f1d0353b6b62b3e0016a58182e2d66e906f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1dac914ec65207279aff86e0514453c89cdc13acf3db2467aa3f3a8ab7c9c08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f639b7362ea994b1af0188b043f1e378d7396a64b753e4e14a1bbfff4212c23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52acb704a07ccfb5fa40d224a14b1769aef304932209ac6e0a914474b262e96c`.

I checked the Go 1.27.0 private implementation against the Lean trace model and the independent permutation oracle. The block-swap sequence reduces the longer side, then swaps the two equal residual blocks. Both unequal orientations, equal blocks and the all-empty case are checked. Triple reversal yields the expected rotated data but fails the callback trace. The native overlay calls the exact declaration, records every Swap, and panics if Len or Less is called.

The author replay passed 1,092 exhaustive geometries through width 12 and 60,000 seeded cases (17, 2718 and 65537) for this declaration. I ran `go run ./difftest/sort/range-moves/review` on darwin/arm64. Sixteen independent literal traces matched native Go and Lean. All six variant-specific mutants were rejected. [Reviewer control](../../../difftest/sort/range-moves/review/main.go)

Scope is valid index geometry with nonpanicking callbacks. Rotation requires two nonempty blocks or the all-empty case. Exactly one empty block is outside the pinned caller domain.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
