# Independent review of `cmd/compile/internal/ir.Name.Name`

**Verdict: FAITHFUL**

Reviewed author commit `6fe481d` against pinned Go 1.27.0. The pointer result is the input pointer, including nil and two equal-valued but distinct Name objects. The registered projection or replacement theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 147 fixed and 65,536 field combinations, with offsets sampled at seeds 17, 2718, 65537 and 104729. Four independent literal fixtures reject nine incorrect observations. They distinguish a nil receiver, separate same-valued receivers, unsigned high bits and independent field changes. The native replay covers raw metadata on darwin/arm64. Later compiler behavior consuming those metadata fields remains outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-fields/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-fields/review`.
Evidence SHA-256: `2df78c7aae27631c05f6254db2a5c7ca4e7da462b36c16ae0e467c4f0baa9a96`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `6fe602e8ebf97035b080b2467e033950f4a3eca58ce462b406e4a200660f9c9d`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `e27ff0dceb5699957d3fa7aa80f7e5eb149531251a5a6a7e97ada97b6599f8a3`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `f51bb7e3f1c27e1e5f63fe715bdb7dcdf9aeb60c30f91d434c32be93139e47d8`.

The method returns the receiver pointer itself. Lean preserves the identity token, and the Go overlay distinguishes nil and two different same-valued receivers.

The replay passed 147 fixed rows and 65,536 further rows spanning the pragma and operation widths, with offsets sampled using seeds 17, 2718, 65537 and 104729. Four literal controls passed on darwin/arm64 and rejected nine changed observations.

Previous fingerprint `9f0dee134b0de3d7542ef7060ae027ef6db8120ff77c136c445ccf9f03739581`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `867a7499241ff4b96141cabc612e0d13b38f5f6258a9e69609568f9a5fcfcff4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f54505f19b28c7ea538d389c4b4e270ea618676662f916aa0a5821388e39bf06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1dc2a6aa378c35829aa8b983bcb94206dcb76b2ede4d445ef96504d1128ffed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `844296f838d2e8678354d33d7dd384ad469cb4ee260924af628c782a8437e86e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be20db065d56ee92dd262303d3cb8527f5448edf893d9794160f5ebc0532db23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f9303485fde127961b35e16209c93f9544a7350c96cf2fc4a5ec808ee44e9ce`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
