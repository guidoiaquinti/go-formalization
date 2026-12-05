# Independent review of `go/constant.Compare`

**Verdict: FAITHFUL**

Reviewed author commit `774aa5a` against pinned Go 1.27.0. The comparison preserves byte order and the exact values of compatible numeric pairs whose promotions are exact. In particular, 9007199254740993 remains greater than a Float of 9007199254740992. The fixtures distinguish real-to-complex zero-imaginary promotion, imaginary inequality, differently scaled equal dyadics, Unknown inequality returning false, and unsigned byte comparison. All three Lean theorems passed the scoped axiom audit.

Pinned Go and Lean agree on 594 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Fourteen independent literal fixtures reject six faulty comparison variants. Inexact promotion and invalid pair/operator paths remain outside scope.

Run the [reviewer control](../../../../difftest/go/constant/compare/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/compare/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Compare.lean) · [Comparison](../../../../difftest/go/constant/compare/check.go)

Evidence SHA-256: `65384609e91f9033285572282efaf645726bb1113f3576f9c3a9198fef3cac43`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `d53c1dc6c075581e4f6934d20450e2de02794c584844116ced44f9d62d948a28`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `4ded0840586c665915698b0db8c22d690bbef74fc50cc529058bfd150b48e70e`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `34223479bcd82d3658b5ef0c65e38a20241c41df80e6c9f88f2549f7fdc953be`.

The source compares aligned carriers and uses pairwise component equality for complex values. Under exact promotion, Lean models numeric ordering by cross multiplication and string ordering by unsigned bytes. Native specimens exercise both integer carriers and exact dyadic mixed numeric values.

The current replay passed 594 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 14 fixed reviewer fixtures passed against Go and Lean. The controls reject six altered comparisons, including signed-byte ordering and conversion of adjacent large integers to float64.

Previous fingerprint `99be1497fde96dc692be3edc3803230a1168f411d8d2e0c2aaa67012eba5b511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1a48fd51f6a3dbed3bc12c7782a37ae5e3c3e980c874b09d2baa6d90f3d83d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ccbb1bd1e7e08990f0ddce023dce2733966afff1c55feb120ac1e591dfea230`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa13114679c97defa8286bf5561ab83c3ea9a75c1311df15a82a34cde689f7cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d4d78912707e5924768524da520e91f320160e67444796eb39184e4231331eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5089c466b76369910e1dcb8a683005b01b1cac589f62da32f2f03805b0f32a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cbd50846ec3104e8e6ed852c1b92fa568d3aaa21d75d477b3c2e3da39b822cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `159735ded3fcfc5021484863840e98e7d2d4c6e9584bfb8afb19d2705e516e0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4198120da48d75f7671dc076b09859cbe145da642ff18b5fcdabb35474ce701f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3013fc962d8f7141a10ad4c3ebcb101b4abf8baeb39b447731775c5e1382f239`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3868a9fce4ed1bd4bf0958f93731e9f783db6d5099a2e8206361ed4e7e7190f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84658552f2e5ce0e063ca71c79091a7ab81cddc693644ee9af2a75bff0180a97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `546054cf60f4901d22e267bd8e3498200e3051c09815ea3544f54434dba042a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `448fdf36034a50ce34ed06d6ce0e59e531adcb448d70df34e60af4fbfe990191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `676fc78c7d54b8c643964a52e1682da2dbdd27762ee4463c3cb149246093608a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bccc090db63cafb598d365d8c3b83440cb89caa4aef0c8e6d05f7f5cc92a8602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `661da86eb67bcbddbbe0b6193ac9848e5a735a69c7dc49019905ae2cfb43d66f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e61f5d55e95fe5b45112c3ce564aa9823fea234c3bb1b282fa63e181291dae1`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
