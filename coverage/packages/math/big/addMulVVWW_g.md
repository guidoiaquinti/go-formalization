# Independent review of `math/big.addMulVVWW_g`

**Verdict: FAITHFUL**

Each limb adds the original addend and entering carry, and the next limb receives the exact high word. Dropping the initial carry changes all four fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the shift-and-add oracle on 3,430 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. All registered theorem pairs passed the scoped Lean kernel audit. Four independently derived literal cases checked the native and Lean entry points. The restored executable passed after the injected faults.

Scope is valid native words and equal-length word vectors in the recorded domain. Native checks exact alias modes, unchanged disjoint inputs and spare backing. Offset overlap and other native assembly profiles are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/word-multiply/review
```
Evidence SHA-256: `1576c35fda861c2084a13bd4266a65edb56ec98671bac988febcb9de2ca4acdf`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `72cae42f502636907e66531ab60f2769939d75fd34ac262144847d8cb9efc3d6`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b0e682214c15458ef7917ceee51e3bb611707d7d17ef1b612e5693c0890e0444`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b75ea8be48f10c53b961d9fcbf0e762513f598855e6db71781784edd98ff53ae`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4c434558cdf8902622b0d5c231a16bcd4c55c5a8db9404f346ed0ec04e6db206`.

I independently replayed 3,430 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `8dd4262471e42e9c33b249827763bb34f8fe10238f417f6c7dcf87218fe83b72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f78da4eda306b66fee09a0c5a65ca83d4b49fb42267dafd20b49cef93ec42a0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e78804a164b324eb419f22e8119f0229069fc91081f21a453c5241c888493f16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1df3de6f3c4a0c560e993e64e22f7d04381caf8fbccd69381545226fa53a4b28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2589eaeabc2f27e37f2b460d57268a979c865ecf74515afc6242eb113a0bec09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aba6eedfc53e609aab242987de54e5d1a30ff1fc7eab780aa5f07838c77ff90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20660be389d244f7e77548f20d55ee2ca96daa21f806aa2577e5cbde57530d00`.
