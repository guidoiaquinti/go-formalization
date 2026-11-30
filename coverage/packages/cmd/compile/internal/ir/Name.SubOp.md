# Independent review of `cmd/compile/internal/ir.Name.SubOp`

**Verdict: FAITHFUL**

Reviewed author commit `6fe481d` against pinned Go 1.27.0. The accessor exposes the stored unsigned builtin operation byte independently of the OTYPE node operation. The registered projection or replacement theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 147 fixed and 65,536 field combinations, with offsets sampled at seeds 17, 2718, 65537 and 104729. Four independent literal fixtures reject nine incorrect observations. They distinguish a nil receiver, separate same-valued receivers, unsigned high bits and independent field changes. The native replay covers raw metadata on darwin/arm64. Later compiler behavior consuming those metadata fields remains outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-fields/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-fields/review`.
Evidence SHA-256: `b122d5a94b378d850ced9f9203938cff57e33fdd2eae8bf55d41fb6eaf827c8c`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `aac1db77fd27ac5e0eac58ce345a8d4e8495d85d7717136570d347b088ddf8f7`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `9bb8c73f73294b8ceff1e7aa6b207a35e81202fc8f161b8fd4d0230e20391526`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `69e4be8b6bfaf26fcbdfaae07acc9c02ac770a1df5e85fd9694e4f71a69fc090`.

The method projects BuiltinOp. Lean uses the raw operation byte, and the Go fixture checks both endpoints independently of the node operator.

The replay passed 147 fixed rows and 65,536 further rows spanning the pragma and operation widths, with offsets sampled using seeds 17, 2718, 65537 and 104729. Four literal controls passed on darwin/arm64 and rejected nine changed observations.

Previous fingerprint `33000e8530a6f6de96b93205c6053652c0935c1063c41f368bc7f654c4e443aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da61139f2d69bc49fdf5dcfbb224d4ff54c77a36bd03a1a4c98d35f0de94753d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df4689bf3771d9978fdc061a9f58e3babf4b00781fdb775fbb348ffd495e409c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f2ce135444c3df93dd68d503b43289b0c5bc77f7e31a1ee6f3a8c409b41c2d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d403b9173c50c5616e4a97620567334acf647311cad9c91f8ab51fa1ca7395ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfc221fcaa5a58465e39dcc1bc47a67ad856c3877546db74a527090b3ce7b15b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e2c6429d53516f693bb8a778d7a66a4f16a4e76cae7958a31c4c5aa3ba72252`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
