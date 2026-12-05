# Independent review of `go/constant.mul`

**Verdict: FAITHFUL**

Reviewed author commit `da4817d` against pinned Go 1.27.0. The signed minimum product remains compact, and an integral mixed product preserves its rational tag. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 961 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Eight independent literal fixtures reject thirteen incorrect observations. The model covers normalized exact results for the registered canonical integer, bounded rational and Unknown inputs. Go's native and big-integer arithmetic paths are compared through their returned value and representation.

Run the [reviewer control](../../../../difftest/go/constant/exact-arithmetic/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/exact-arithmetic/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ExactArithmetic.lean) · [Comparison](../../../../difftest/go/constant/exact-arithmetic/check.go)

Evidence SHA-256: `34b823d9e64844d4cbf3eeb300aebc772834bc6a010c1d30ebfef9e6f667d64e`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `8bb77f8f9f2c521649eceac8af74f7c3dda763f89f7d4774fbac17ad13ff2dea`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `55230c002b5e6220037b30fceb7ba18a2332a769a0b4927459edd33ba47fd213`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `b6c6104537ee43c9003fd3deb5fea6315690d3b9a766580bad9ca810492d1d14`.

The wrapper selects BinaryOp MUL. Go’s compact path applies only when both operands are signed 32-bit, so its product agrees with the model’s exact product. The remaining integer and bounded rational paths preserve the exact result.

The current replay passed 961 boundary rows and 60,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. The controls reject overflow, sign and rational normalization mutations.

Previous fingerprint `57a46e19efc7c2bc08c02a925a188f07ce5f71817f5f14969b166e8d2a669bb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cd421bd01695a972f9ca3b90204046f7ca93cdd37aa0eb6ab4629ea2a1537f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43ca05b34c016417b0aeb71fadb90f44a27fd01c17cc94d0ce6f404d833218ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a54e71a32df0f63db303635dba158a3d2f8f42106933a053d527ea25f1fe7d9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34068c91d995b12cbfa50f94050a7eab1ad722370d9d7713bea442b98ba0bf3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `240d987a7a93d6a8472c8f0675a40294af6fc4247809d7a4383a308be1f126c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78bdc5553910510f88078fd3597e1c9e1dfcc4bead2fbe770fe10e4ccf8502f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6e1087f71be1ca52e885aa82aca52b73c043fa8b6018ea68ed6e54906380d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67a0797cc8de7d72cbb27bf8812373367edf07783c1c7a92d32cf30af21ab799`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0f352a2bce6fb6eb7624f3590041ca3d1ecd10ba35246f5f47f0f258aad710e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6b3e4643f00c8cf138f819101479208bd3c8468daab9faec601f68b02f558cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5cf00ae689292abd61fdc0be1294e2d3defceccfd79980210a3e8b214d75686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b581dcb4aa6798517ed28ef9310bde601dc67dd8b1a131f6380d98de6e81c3f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab8c40fcd2631842e04303fe36d41cd13ff0d21eebf98b524d26b227182b9dce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f788faa9dae5c0a8b55131555a65dfc0277d5315d8acf9babd37e3f9faa12da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22e20839b12956965ebae14df82ee698e5275e7bdc3b830d57847e9a2605bfcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31b7fa5fda36db42ce3022b1595cb46304ec09fab42a7a7aad59aa0d11b0ce54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15e61c3a1a6c5cee7e19c7a6e8f054b992a04be81ac3978db4d9fd2e36bf3103`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
