# Independent review of `math/big.mulAddVWW`

**Verdict: FAITHFUL**

The carry propagates through two maximal limbs, while an empty input returns the incoming word. Dropping that word changes all four fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the shift-and-add oracle on 3,430 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. All registered theorem pairs passed the scoped Lean kernel audit. Four independently derived literal cases checked the native and Lean entry points. The restored executable passed after the injected faults.

Scope is valid native words and equal-length word vectors in the recorded domain. Native checks exact alias modes, unchanged disjoint inputs and spare backing. Offset overlap and other native assembly profiles are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/word-multiply/review
```
Evidence SHA-256: `310a1ff4a940308eea01bffb082fa46c0a696ed0eecb5f03b39fe84bddb269b2`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d4d79a5948d79d276bf3e7bdacdc6232a83bb819240064acebed3617e13bf297`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `feb640e63d7a02c8495cb3ad0ca8264dfbb58c34ece182afd3c8354e4c2d7032`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `07607b2554f30ae82822ff45131785cc5d66b92307cb3bd63966f440c105256f`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6e3b252b3cf785eeae8a10414e0ec92c8f17a944d7849c44a88e3724088c9a1d`.

I independently replayed 3,430 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `285d333dc26c0adf684092b8a8451b3026308e659bb36cd4bf1b6e037ce7df2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39d9e3097e01ba15a77b1ab3a6038554efe25a3b486ff4d88c20fefe534eb7a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c6da1b0cd7b8ef841943abac09203d8ace12d98e82dc5e60db24768ca2b0744`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `429042850b4aa576b521ccd0c526ff75a7ead27cf57119bbd70428bf20a46750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e31b5496f78472dd7758b9450e3d3f1476aa32ec48d625c1da71928343a8b44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `956479a0b016a543ab80204fe9c33404e5fe3225a842c06eb200bdf0b706157f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18389833d786b09c74e5216aa56d07fa4546f71674d603560812abe757dec66e`.
