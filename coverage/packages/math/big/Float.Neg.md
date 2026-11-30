# Independent review of `math/big.Float.Neg`

**Verdict: FAITHFUL**

Neg reverses the stored sign after rounding and retains the accuracy of the prior rounding step. Negative zero becomes positive zero. Omitting sign reversal fails five fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 4,536 fixed and 60,000 seeded cases using 17, 2718 and 65537. The scoped Lean audit confirmed all six registered properties mention their models and have only permitted axioms. The runnable reviewer control compares five independently derived literal outcomes against the pinned same-package overlay and compiled Lean. A separate temporary Lean driver build injected one plausible fault per operation; the restored driver passed all fixtures.

The registered scope covers ordinary initialized finite, zero and infinite states, all six supported modes, and observable receiver/source behavior. Exceptional exponent overflow, storage capacity and unsupported modes are outside this scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-state/review
```
Evidence SHA-256: `aab5de2f556acd085385317506b49fbee667bdd57e845f9be0092d9b37b71675`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0393afc892cb69c4f50fbd96d60b4ac320eabee688b477136899b133bf7d5a0b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f2b4f8095fb6c764dd3345dbfe25f3748303862898fcb8ececc32e3448a5a921`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2d0052812515b51bb1346cdaaa4d8c89f929d00919880b217244144057bba4da`.

I independently replayed 4,536 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `971be600e0bed2e273219a00c3b1e0f1eebd31236630ba729bbe4daa91030e78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eb19f6b0c76183f85214b001b341077c1bf58cd7a858b3db87d21c99e54284a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41a92e650731136be3d5d6e6ff9a5f006e2046c17a5009d4e1fb322b9a21a631`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8037e927660faf3787addc3912754cf7133d96acf1405bcb656973b96f54cb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f3e85c3d7b0fd63eed3e3c63dceda091c7c1ac8d0be7a5e1f15e6db2bcd23ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aa2d8b3e399397ee514950afb8e3235c5b4e8d800b87958943544c04a6399c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8221804bea3493763b78cf0882631a60834021bd185d95d7b85164e7a2cea983`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a625d39c61ab5b91432f5e71ad9e08a0f9905b243bd886aef3640e451deecd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80f9b4ac96cab323224b2434103b44a7edbb848d981b00d30df58dcadeca1a5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff29b13c016e88c3308a94a90f578729fa5e650076ea5830426bba3cbc71275e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6032dc0a79a8610791dd76f29e56a5e3869f3f1bb2b55774562fb073b5e61ee3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `049ac50356888de1d185e57ec2b240cebff864060671848f3813dd1876ecea15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d401fb4a299b73b9356848801f0af1d4ba5abcb4f9888ebf21a7bb1c876cecf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `150089c15b18bbc4f5ea749358af131c3a411c0e1108ae2ed07984e7d10c60a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7835c0b2c97abb56f23c70e46355b0f404107afd664dbca5de8553aaf27110c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d828b6beb0373afcc631b74972c1a115c2c4798e024bb9bde38f80a3dd328dec`.
