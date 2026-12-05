# Independent review of `go/constant.Imag`

**Verdict: FAITHFUL**

The source produces compact integer zero for real scalars, passes Unknown through, or extracts the stored imaginary component. An independent literal fixture observes an entire nested imaginary complex component.

The author scope covers canonical value representations, finite acyclic complex values, Unknown, nil interfaces and typed-nil strings. Scalar payloads are abstract identity tokens and panic is modeled as a generic outcome. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 200 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Eight independent literal controls passed. Reversing kind-check order disagrees on the two nil and Unknown permutations. Swapping components disagrees on the nested projection and scalar promotion controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/complex-components/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ComplexComponents.lean) · [Comparison](../../../../difftest/go/constant/complex-components/check.go)

Evidence SHA-256: `209fe8565a01f70e1b78dc78f23b3f6ece33e8b5e2df386ceb5d6c8911df51e7`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `0d1ee85a1326f2ffd0c842ad2660c2e621aa3b83c8be3d56be430ab924d521fe`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `b678ed561f330db8200ba704a6be2a7c32c84b6464dd48b785d8e7cfae3f0857`.

Go returns compact zero for real numeric carriers, propagates Unknown, or extracts the stored imaginary component. Lean retains nested values as components without flattening.

The current replay passed 200 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. Extracting the real component failed the nested fixture.

Previous fingerprint `45fafd3483b62d3df79eda4e6805f531320073b5af9ef4392982c669129862a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `379604739c7ad65c362385564a6bfafb0d44f210267c5dadc26878b7a859504c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c78bbeed089f159a9630657feaf43946faeb0dd8299a31433204fef4e25f4ff5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8a2e91149359f4d033c7faa13c2c59bf8e401f9f749ac811cea41871b8d1e7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99c86d0e2f78e5cef8e6af09fc8965d3db09646096d602f2a16d7d1fc5f1b727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d8835f0ce28d4ffec94ecbb908fe62b08f443fe6fc8ed0b63cc52e70e93e506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79309d9161ea4c2f0cd1f789ea83ce4bbb433aa9355972f0c3d662eb79c97650`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c1ecc4620e1bf88a024c8eb4cdf273232197da718f30cdab8f7126e17c82ea0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78ac41ab7f08c0f9c63cbe99985f5c82a558db9b84640cca4f9521b6b826deba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bda59d0d5c58aae6397715f71a01af33632554ca35ec12cfc35424d3b38b634a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90ca1806279f81a02ffb0a1b3564e83a90973e939a2029e4103983c919da7971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19f5cd2549d6afdc04ff9f6d271ea6e1c95720491e9a524af75b45bad72c1d14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e097ab6a87979d0bab0449481cbb567ee9b61d8ab9e8c5c6e0a55b191b768f17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d6e24745efe96882b99828c482a79d6886d3150d6d6033b1e26d33c45fd094d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e1182e708236643e4668a068f507cc9f0ade376a2b3f1b9f64e23eabe9f50cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aa79ede056d881eb433d5faf9c92aa1b0a071eb2599d1eecf23f2c6b40988c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14c4b7457d518752b3b7c0cddbde0ac8b5e565484c48e0c878a342ea6a634b45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4441f649b909c582cb7ae29c42c32ffae59558639d676debfe6a49554756a0e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a00e2b36a40b8dc8d4c4bc19560ea29567c6d4072d50a10ba5016691674678d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b82190a04fa4cbb7cc0268dfe4d4dd00e10365bd8da6d81fba9cf32b855bae4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a15dcc5abc0f15f780811b35d718ada49b76ae402adec1c4e31450ddae1e991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a92fd5b35b4780c7ea61fba63de0a19263ff4af758305d7c7870d1ce650b8add`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ce3bf32f211c4eba8815ed487dd7c498049d277f78920ce7ad14bc1e4b3a0ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14eb89aa07226ea0418438250fd36b06bf2d10ce1e04850fbf6e320d051e938d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
