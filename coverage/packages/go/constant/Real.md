# Independent review of `go/constant.Real`

**Verdict: FAITHFUL**

The source returns a real scalar or Unknown unchanged, or extracts the stored real component. A nested complex fixture preserves the internal identity of the extracted big integer. Other modeled types panic.

The author scope covers canonical value representations, finite acyclic complex values, Unknown, nil interfaces and typed-nil strings. Scalar payloads are abstract identity tokens and panic is modeled as a generic outcome. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 200 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Eight independent literal controls passed. Reversing kind-check order disagrees on the two nil and Unknown permutations. Swapping components disagrees on the nested projection and scalar promotion controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/complex-components/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ComplexComponents.lean) · [Comparison](../../../../difftest/go/constant/complex-components/check.go)

Evidence SHA-256: `a8737182debafd93c57378a409a6b2e02da1edaf93eef82061f0fee5a4de7174`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `cbed92452e6609c80f6a115a87bb4e87aeeb471da7a56dbee42bb61c64588631`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `73bd3c78c7104d1dbc7444a6bcfaee9cc1f269ea39586564188f015f3102e9e7`.

The pinned switch returns the original real numeric or Unknown value, or extracts the stored real component of a complex value. The Go overlay identifies preserved components by their original carriers and payloads.

The current replay passed 200 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. Extracting the imaginary component failed the nested fixture.

Previous fingerprint `ec994c5e50005c2b15d56afb275892f3f337b40f7b8415106e89bf09354c8db3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f5227ec4f71f21a7c1d362b8ec62295a65a4f93eaec3d4706241d9b531edf57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05790159c1c7a45a69ef4e3f7a2bf95805af752d7d57f9ddce17f3a0ad956291`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9d612498fbf0d093d44d63ae2f4e23c2815402582aa838ec06672dbcb05c3f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc5a163c3e3d2ff5dcd8f703867865dd6b595ba03f8eed8f54f548cc98ba5417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb0d918f0acfc49e4e320ff6ecec6876622c64e9a9c1ad1421f8810a8516c108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d10b95598460650f78936af948100c3eaa74a96fb08255b2b3a3be0da5c070c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f2692c6a027bb61b5894b12fa918bb48cac3752beee5c62e81ea24aff253a55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `737c48f0ccfb77359fc2f238359d62d8d5d170dc0665a92c1dbdbb52d0c49791`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d746b50fa1e5f0207c09b706a7bb76f52861fda959ac3f90c1d19e520daba1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b264609c60976e3d6138bab91cbd783687f459852c9b9cbe285c6723b44f89ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `296513a10c0b4e92725bedc9901d1be3b9c8344b29b055c8a73ac7a24f0a7005`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b8496f8b2b7c7252d00683023c067a8fb670a041a607612467ecdfde17f3a76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30da508d30f797f5fd1e1cf8a80fcdbd3f32afeabbab9d722cd359932f88a2da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3931775e0d0dfecd3a647174a27882a8ec41adadb26cc23fe73bf9a9bcf5111c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1bbb82a44c3ec3602a5024a124a20c6f399798cb9d83088999a0041d7552e83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cccd07c909398b6dc678e88415d35f408a1024b10418b06d6c5eba6dbd3a6811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d60f7759b4cf2d68bf573ef3fc56d2888d16cbb8ff4d5f6c632d4b328b5629e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d7a0f619053c2ff519c8a520911e36c35a3bc0c769b952ab79dfb5fca4a044f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cec415c4264b45a2b3e04cde521bdda2f9333559481d95ba11c9597b1bcc121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8e0390b038af4d5b789a61c6a2a992b6da1656a56214d38e18716d2ab951da4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca656dcdc75ccb0be32834e63c1b6cb3972f7354936a22d215fd232a7e484183`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6629faa685284753e25052792213e3965b7fcfa39fe8f1d9a09ee99fd00e95d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb0ae864d90e6c9c2aa3a3f643ca91b8aa72c4dcef373b95fe6cc055cc11fa03`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
