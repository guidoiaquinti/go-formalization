# Independent review of `go/constant.quo`

**Verdict: FAITHFUL**

Reviewed author commit `da4817d` against pinned Go 1.27.0. The fixtures cover an integral integer quotient with a rational result, a negative quotient with positive normalized denominator, and the exact zero-denominator panic. A left Unknown bypasses division by zero. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 961 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Eight independent literal fixtures reject thirteen incorrect observations. The model covers normalized exact results for the registered canonical integer, bounded rational and Unknown inputs. Go's native and big-integer arithmetic paths are compared through their returned value and representation.

Run the [reviewer control](../../../../difftest/go/constant/exact-arithmetic/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/exact-arithmetic/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ExactArithmetic.lean) · [Comparison](../../../../difftest/go/constant/exact-arithmetic/check.go)

Evidence SHA-256: `7183c72805f3978b28c5cf0844d0b49ce11f39052debc280f4fd91a3f5a1193d`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `0ec7c890b42aa5c10af638dfc677739995877b0d920a9d557c029caca973b85a`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `4246cf1c5444245b92996fc5ad11564c330c9bc6ab97e8383c71297062a96803`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `725bd1b7a55c170b967ab2d9e2c6da23b9d5a0cfd5d655b508c2df1b42711723`.

The wrapper selects QUO, which returns a rational even when the mathematical quotient is an integer. Lean normalizes the sign and denominator and models zero-divisor failure. Native checks the panic payload and Unknown precedence.

The current replay passed 961 boundary rows and 60,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. The controls reject integer division, incorrect normalization and both missing and spurious zero-divisor panics.

Previous fingerprint `6b578e4bbde0805a55f6a21075cf52624cb21f24ba47b1ca0fae00f63765bc9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `580882fc3665f50cefb1111cb464ccf2a5c97fba7786377460de90b429b2f673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6af452dd05dea53a7ea310bbf736544bc8f25fb3523e25b61b7e8143c53b627`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab4b552e991b202babeb0c9a5b137771a121ea162607cc76dc5bc1309f1d008c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `928daea0380a71c6b80c9c35305d04ab84616509df0264c27e9d8e57b6168a93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7103e1d105ded02ffdd291081e0138da3abe74088998d6114e571bafe7f65efe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7b072f5dec2b28c5ad84e30869ca2c6f90d64c58474400f955fee80e556e75f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bec70f70cb620ff40988e2680aa799fc38e74ad3a742b958216186ed53f2f565`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da572c9fea45ab599361eadf8f7419b96716731f140018f31c11ed5d846e6b5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfca6ab403a9046e85775d781e5c93cb3a74aab16f940be29de0f835374ed2c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `489499a6e75397e3da48593aca2c000b663093f1d07fd21310f794f387a6236f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `436ec09b239daf59fb6dd3b131e2da1c894c76d2cd91b30830a103d7249efbfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a24d1f4fdcef410bcf7db7253aa5ec5cab1b8207ae182135002c87acc15c22e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2b3791a86fa0b8afe12946ed926da5c5a7728280327918758a06e1313943bdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3179f7e240bdbc5a1a522a407d83f1f8446e5bf722c5b807d63e62a1f2e509d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `745642c53f19aab874402ef75c86980f6cbebdaa9ff1970ed910f0383703f5f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73c3e34858c4d06d4ad9367eb4cb5f62b2077d0357f1bd03df5a50f34265243c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f0026a9674c16807b066853dc07acd70ecc25efbb2bc922e4c24b17af89cab`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
