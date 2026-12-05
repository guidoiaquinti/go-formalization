# Independent review of `go/constant.makeInt`

**Verdict: FAITHFUL**

Reviewed author commit `56599df` against Go 1.27.0 `src/go/constant/value.go:285–290`. Uses the compact representation when signed 64-bit range permits. Larger positive and negative magnitudes remain arbitrary precision, and the native observer confirms retention of the original big.Int for large values.

Nine independent literal fixtures passed against the pinned native declarations and compiled Lean. Forcing the signed low word into compact storage changed three fixtures. The control runs all eight altered rules and checks the exact rejection counts. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer/review` from the repository root.

Author evidence passed 3,024 boundaries and 60,000 sampled rows at seeds 17, 2718, and 65537. Scope covers canonical integers, Unknown, and concrete Boolean wrong-kind checks. Inexact low-word results record the pinned implementation. Incidental allocation capacity and allocation failure remain outside scope.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Integer.lean) · [Comparison](../../../../difftest/go/constant/integer/check.go)

Evidence SHA-256: `1f625c447276d67d7e1a82e2541ad997526f086c3dbbf22dbdd8974ab894e5f7`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `ecccf0f653f20b8d66ed0f786d8a41459495cc62a91ba98538ef83eefb11087d`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `32e2be40c2b8063bda2a550571f214be2d0ebd08db6ce9c5cdb7aa0db4b9754e`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `42cbbb71f3ac33b14bb9ded8274b40904261a54953bf35d8b75d5ed1cee8c721`.

Go uses IsInt64 to choose the concrete representation. The Lean interval matches the signed-width bounds and retains the full mathematical value on promotion.

The current replay passed 3,024 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Forcing compact storage changed three controls.

Previous fingerprint `f975d183fd7fa3ab12a1a776b1bc3af15e1295f535133db092db9b29cc4faf9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `294db03428771a581f668d3a2d0bdd954e68890c1a0151686efb9cd4179b89aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87f461c5bdca18990ce60f25d2ba937b7e7c0883bd68345227cf8954a79d0512`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65bd5f9045a342eefabd24d334d7c2e8833762347535f0c8ed8711e1ad233cd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5995fecd87558f7bec4885e809b571cd4b65c987bd26c123e334b00dd2d1185f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e61a924449e44aa30dcd7a1e5def1e340d926522268e7b7ab3f4fc2c6010cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff435d132f1915afebc85f83d785fe0be49840640260f0f8978a5fa2f4392573`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `953808720b00c57019d92ee7cd417ec4df0067e50337e888066d7480d2fdc481`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bbbcc0e0ea349a1b838a4c38dec3533616a38f8d11cd1a509ea7f31f55c7cba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `252873f49a3b4180747477ade174e6dd28158c015927a7a9f132116ebdd770c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `138bf3e7e2bc3f22694de68bb74ab61646bfb71ff34d391f4f38094868777a0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99acd3e3b3f30e4655ecfd5d288364f3c5fc73d47e9889bc24d4432d87af7167`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af94e3c2358e4b1de787e39d2f95347c699833cf5cb11e22ff1d3becd388de1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce0e8c62b067208f476a56918f0a1c08a6a0744df20bbe9306243ec5cb47acd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58df02a084aedcf2e82e83058f27df4fe6055d13e0da9dfdc52066352ea4e05f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5a12acd1554a758d2e839dea58c69e48dcd581297b597a96393e6d91ff9ca8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28ece112056843fdfda0e3a7c1210292314f2157ce300ca86d3271fd2f335870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a77936ff8b479d3305008aae0cb9fcc422cf3115d4070d2bdc96f72db3e7801d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b584a6a1bd650ba6d0a970c8f29171e2c68d1b7466bca1534e9d111f3126bcac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02777d7a0802f1c34bb65084171a07aebaa9765707811469fc8e75c3ba6dc7db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d0c12a0fb3f42ff8c913c5d0cd1167088f2dfb7bf751f0c0a9af47fcfbcd85b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e9eda94cd9fead5457d5b6fd248a6ab7a114e3b7ae12fb34ee5c3cc10e0d2a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07fe3e331cd698afeaa1ecb80c919d5b21e2dceb8d2082e55291ce89830f3e5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb80fa7880ce38d75443bc1b37cef3a426220334497e47954c0b244e22d3ec68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56e7e5d2665b589fdfbac57834be3829c6c67fbb54d2ceea43faac502ff7fea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03f68d2e43dfb4aede971e84068c8078034fca2343991732bf062e1d8d5cfd76`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
