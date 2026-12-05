# Independent review of `internal/strconv.float64bits`

**Verdict: FAITHFUL**

Reviewed author commit `2606a78` against pinned Go 1.27.0. The negative quiet NaN retains both its sign and payload.

Pinned Go and Lean matched 2,880 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent cases rejected seven incorrect results. The check exercised the private Go functions through a same-package overlay, using noinline wrappers for the raw conversions.

Run the [reviewer control](../../../../difftest/internal/strconv/float-deps/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/strconv/float-deps/review`.

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Strconv/FloatDeps.lean) · [Comparison](../../../../difftest/internal/strconv/float-deps/check.go)

Evidence SHA-256: `e3357ed94981f45775768a9123d49406121fa59b98b668eb1cc856d379ade14d`

## Independent review, 2026-11-28

The noinline raw conversion detects bit changes in binary64 carriers without floating arithmetic. The differential compared 2,880 fixed and 60,000 sampled rows. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `e64c92de142b91845d82e11ffdf861e44c9235db7d805c966dab80885fcbd717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51eb7e74f455f1733886653546f6cec5ffe94a63b4620789c5ad28a7f9892c02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2bfc4eb465446d69866d2b29aaa5ce4448cbcc0441cefb055407a958d658e6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c7d7e6f25b6e0926ca9a8ba59e71e7e462e25874d42bc13544453b68c217022`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `439c201d0248b8c8178d324d5a9a62f6e36bf09b208dfa619a7afc52847f3eb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e2993a62d7606de7e6898a777d802ff678c861152f3ee58e0bb001c4b91f3a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d39a5ebb939ef7cf368333516281af1330c6f91ff55e48e3faad1f85e16a4e7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cab41999a3de12a4ba2f1e7c3283939545d0e4b0cd308d56ac2e32873a28bd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05186f65289cbd081791a736afa849499f0f0794a17a9c91b6c869e0aa32f11f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `265973d82475f9bf599f835d02eb990b2a33f60c5716c70271a3d2ca30b24122`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42c8d6a16ed8e056e4bd744d16bb19db8b043c53a015810f9accf657c52218eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01897d6e5ca23259f4751c28eb4e9ea9b2a238a1b02e4887d590a85a1e9101d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f500b8e961cb24264df6010846cba98ed06b16f66bc9b14a7303b77379484015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ab2b304c5e8b6d27ff5e8fecee00fba51f78797e70cc9b56d9e7616bec4d5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4a839587b6d0f20e3ca57848a42df2717217c1f2018e560a858af9dcfbfad24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c52a2d560debaedd7e61bec71d3fcb6760600f28228c5278903630117beda7aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa1813460be56b9fb4f9f684cb0ca618a987b2e77f79bf2393a085efa3b8d7d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4db700adb4e62b393c7204067e38ddf3852be96551a2eb68fbbc310777e46e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf2396a79bf24902237f96884ce17e0bdb0d596948f96c8209393675043e8260`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30da73bae268967c14a00e5c0dd48756a86d9304885443b3cc530c5ad130d4cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b503a79148ef273c9b0b6a19790b318880f4c8bf98ef311578f3c06eab5e6547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `415fb248f98c0c96f296d059eb225f82d80f1c15d1b5b745e5431014f690538f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f26df6eaa0f1a3dee4834831bc2c12904d41dff074e13ba6f2b69061ee8cb6a`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
