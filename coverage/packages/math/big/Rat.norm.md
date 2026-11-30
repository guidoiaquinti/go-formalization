# Independent review of `math/big.Rat.norm`

**Verdict: FAITHFUL**

Zero normalizes its numerator sign and sets the denominator magnitude to one. A zero numerator or empty original denominator retains the stored denominator sign, whereas reduction of two nonzero magnitudes clears it. Always clearing the denominator sign changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 4,096 fixed plus 60,000 sampled cases using seeds 17, 2718 and 65537. All four registered theorem pairs passed the scoped Lean kernel audit. Five independent literal fixtures passed against pinned Go and Lean. Native exercised disjoint destination and destination aliasing either operand on both multiplication helpers. The restored executable passed after the fault checks.

Scope is normalized magnitude storage and independently supplied sign fields, including unreduced rational values and empty magnitudes. Distinct objects whose raw slices overlap and allocation behavior are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-internals/review
```
Evidence SHA-256: `b8cbb611b0caa43750443c3d3abe502c5e4f2243588598e7dd0590d5878dae63`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `84c7522a272c0415403b66a8ce6c3c6850e688da2f0dffcc91fc8d2398c58d17`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `23656d14eb864cc9b35bd52f39d5dcecca08462ae256a8b9354741572e4c7732`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8c2f669c991ea73a1687eb97311c95fd4c81925750e87dfc21ee1ab2c8ae117c`.

I independently replayed 4,096 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `0e86772a3cf4a60667a5d5d4d1329c2c9c89ce699d485da2ce332b376ee834a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8e78264bc0347c781f57e72de9b5371b1030093e41d5c8df5cf9458dfb1cddb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fcb9717bc8faf037633482e11bf1cad2d70cfb9b0ad7251ab6a049704783efe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `267cec4bd0824df3ca840a9c4c3461812ee37f8cb5e9f7ab99c202f700ba37ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `590d7a4f9a0b9867b3199feadb200d8f7231bf943019f364783b5a5e1e4d7ade`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f83105f090b9e2c005a3e940e9ee265f50ea68176a79f58338a55d7130e3fcb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b46370b2a6c40c9c04e74c746f429175f92af71861c15a091711964cecc0336`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `613428a02b21ae453a169c448105b63322584e015f76605d0105955e8cc4e87e`.
