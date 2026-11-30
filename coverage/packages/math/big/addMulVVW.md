# Independent review of `math/big.addMulVVW`

**Verdict: FAITHFUL**

Accumulation uses the original destination as its addend, including exact input aliasing, with no initial carry. Zeroing the multiplier changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the shift-and-add oracle on 3,430 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. All registered theorem pairs passed the scoped Lean kernel audit. Four independently derived literal cases checked the native and Lean entry points. The restored executable passed after the injected faults.

Scope is valid native words and equal-length word vectors in the recorded domain. Native checks exact alias modes, unchanged disjoint inputs and spare backing. Offset overlap and other native assembly profiles are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/word-multiply/review
```
Evidence SHA-256: `2505819aa12df26c3e334c0130728aabeec00637d8b11d9dc0f85122db9c67df`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2dd1e7aa80220571865bd66b1bf4df86242990f448e3d6ad625ef56028682218`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c6653151c1acacf20f62086515ac35b0002755da0f74cb99896cf9bf63c09e18`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `566a8e13261895031b7707b92bf97a59d584f98313ca0e0ad1410edce8146939`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4200aa20246bd5ecee7a685d1b69914bf6a3bc05fb094314b1734a4c751beb2d`.

I independently replayed 3,430 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `32ce8aed0eec5e02fde611c853d048b0fd6a2e27170d4d2ef0a47abf435012fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9a84229272d2d8091658e5a15b2d8a9c9ad867f63fff8b8b47ac0c70756878f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86ae795caa4ebbbbfd74446be1ec89f7debf6532273c804a96d38645a33a333a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e06b2ff924bbafa0240866c4f22f5cf2b82dee38e23e1dd9ad340d63cb81f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `838c26e0f6adf4fe14c977d56d57815eee59bfe4e9f82c8e7eb6bdcfe60dde27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b7ef1adb64650e1ad131ad18a83b5af1fb4f4fb58fe2fcd2728e39c37d9647a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41ebbc0c253d4d515d2dd95cbeaecd275772821703996099990563e45d2ebb03`.
