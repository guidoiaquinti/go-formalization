# Independent review of `go/constant.reverse`

**Verdict: FAITHFUL**

Reviewed author commit `ee01fa5` against pinned Go 1.27.0. Pinned Go swaps opposite elements and returns the input slice. The ascending-order mutation fails the three-distinct-piece fixture. Native checks cover nil, spare capacity and pointer identity.

Pinned native Go and Lean matched 1,824 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures rejected six incorrect outcomes. The Lean scope takes delegated quote results and successful component renderings as inputs. The native overlay checks concrete quoting, lazy flattening and slice reuse within the registered scope.

Run the [reviewer control](../../../../difftest/go/constant/display/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/display/review`.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Display.lean) · [Comparison](../../../../difftest/go/constant/display/check.go)

Evidence SHA-256: `2890338651ebd6662e12f702efee76996d06dd1a7403c558c0ab685283a4081f`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `4f2bc1aab93956c473c16668eabd552f0eec062f9675c8ebb9f7bf002d15bd73`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `9667de02cc9fc66f9fe7fde66aa3ac5d803c9510fa46b4f2c06b7922f663b266`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `c09ab1c3f766ff5f085ce64b4a27b1ab03a36dda831bd2a577f5179a34922371`.

The source exchanges symmetric elements of the input slice and returns the same view. Lean models sequence reversal. The Go overlay checks the original backing array, capacity and untouched elements outside the view.

The current replay passed 1,824 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Keeping the elements in their original order failed the three-element control.

Previous fingerprint `ba4585c2b54002c14ad3f3d51eb407880af1b22e8a70e71490b43d650f50e94f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7772223c353d353946ca11efcc055baa67747a88d0e7f83b749ca67ce9f7333`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0987fac0080f41b908019717f9eb2bd01c6e70303690acd6209cae7ac994b2ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3be53de8f761f2b5f1614dbd5fcecad3bcc308d079eb199a22ab4ae3ed1d403`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `715c8d35b607d6934d0194b7d55de399b146b48aeafd56b53c1ee1b86bfcd2f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `760edce6a928ad236c9efcec4766a731c041cf364c576a46f4aba485298f0906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de2fcde50b9f9d44ce1bb60defb9aca9851b4782de8b84999d4c19bb00ce7d73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c2b2ce355b1ef6aa46c132e4f1da44934360ca433d57dedff52bfd39c07329d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `417893ad7e5490b028f7ec6d8b3ecb7886d8241cf402a4775177cb25dcadd85f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `698272c6149bd6b1037ac35835861d7532f653e64d86622c3f9f3eda9b8645fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a162ff6abe2765929f643697664ce239bc7b756c9722811f9a2b0b96d40e1863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4823c349bf7bbf1914589029f21699dd9a5d6099ab3361a4c4cb6a6259c28a08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f39c927f1f98e25d24b32bee5e14c24a560fb12c167038b78716e22ca0aa4f99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad6cb2539147b896d30729cce82502208319a5936d326c712f1eb7bc8b6661e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a55ed8986aeb0ae6e59729797e00abd56559ea87381deeee1befbfd11593084`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e68032da619917c99954f13c6908b8ef1a9a27dc1628ea6d4f8f23f032c598c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa89e4f822bd8aedb572c8cbf56f2bab237362ba19be4859ca6b8c8b4c956bea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `737b320dca62f57c675e862a75ba499b16a3b46f5ec781a06a6513168137712e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cc770a7e3669e2f7b1bb583d8c37ec333437e1edf8207ca5efad61b188de44d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c282bec6e859a25958ccedb273ebb87cd2cee122351896d6d797b44f32878fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `139ecfb2ffee4fab00e3f325fb808b52535ce2d39a5c0bc6f5e5504bd4276c4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6e0647e60f3730fee038a17bd6aef193366e41a6ca7a838e17a90f5a7cd5260`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acc37950d2fd382c0ca51ed080ed74e9ced3f40889ec4c4d98d5e333e9750068`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9083fb98beb068eebc5bb02d6ea5a0333f4aa130daffcd952e4c9365db33f74e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
