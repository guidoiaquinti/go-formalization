# Independent review of `go/constant.boolVal.Kind`

**Verdict: FAITHFUL**

Reviewed author commit `c483761` against Go 1.27.0 `src/go/constant/value.go`. Returns Bool with numeric code one for either Boolean receiver.

Author evidence matched 150 fixed and 60,000 seeded rows at seeds 17, 2718 and 65537. Nine independent literal fixtures matched pinned Go and compiled Lean. The control rejected returning code zero on 9 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/scalars/review` from the repository root after building `godiff-go-constant-scalars`. The replay used native 64-bit int codes.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Scalars.lean) · [Comparison](../../../../difftest/go/constant/scalars/check.go)

Evidence SHA-256: `feeaec8d5b2ea315de630926d5bf5cc7ffc3d00d8b88ca4c2ebf44dcf6dfafd5`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `d6970b9cec307f20366e869b6c03376411d510afe014145b1f70373e353dc119`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `a40a41b0529f2df115e29dc6e0c59943208ad86dcda6a5de60027343c747aa3a`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `9caa76f1c0494c34f680319ad4780f6f73135fe3490684f9a35af4eacd1862da`.

The method returns the Bool kind independently of the boolean. Both boolean values occur in the differential and control rows.

The current replay passed 150 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Returning the Unknown code changed all nine controls.

Previous fingerprint `bf3929b5a1d36b144599b2d49460e3ffb982103d7972079dad46e35ab216534a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f8e61518c182dbd9f87c1c05b51dd105be9191bddfe65eb5fd0dba0f2f31b76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3d019325664f77932a835ae14765ccccb7977343bb790d13e1d70583e770192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f7f684890c855e02eb5169bf40378357c40be811ee3b377fac2b7754435f224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d2f900cc17472fea39dae637dd7250659e28a7bab57feee9d9e7b6021ff218d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57fe9bd3bd6c8c786f383fcd362ae04b396fb954beae29029ff44626d4643e3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab5b80f12d1ce086c274db4ce41716d8f716408468d74fc25f13839fa1e88097`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5102354d3dc49d8b2d62eb7c9290c238cab9e7eb90515d213e8b1940db0ecd93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faa4ab6421f4dfd79d2327d8112ad28f069482b357ed3d8ba382fe9a5fefaec5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52e1772920146bb1810677402c19d57a9a408a64c343069dec37914e410a4a85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `568bb1b377cf5f7fc3f6073d66ce4ef1d11d7d2598d0e8a552c1e1c4ad0b275d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5a66ecb6970654232d7b3853c581fb55da266f188739d5c83f162ca8cf4fe91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dea62507c1e8ca9c8796cc0d2e177a0f6b5acf01aa02c56bb013c0292b974b2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81623d331cb81747134c8fa0c74d609bfcc66158c2a490e47de70a6a8a22a52d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69c68848596c89ce8aa432d6bc58479dcaf294393e50fe8e34721d6e3d432bbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `681fe398b742ad1adeb9b52b27dc2ebacb8a00787c86bc39a168650a8bb415ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7647b255b41bfa64aa07246889694fefea12958506c186b95e8bd332e795754b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7d8dfeeeffbddca99d8d10a8a651abe3ea3da08359d62a69050811ac1feb664`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a048a74fe172c78dfba08a7f945af92dfbfd6de6115ec56a0a5fa83dc62afc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88284451680d9ecf4e448a2f399274134215e65a9d2514048344cf9343649fc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09e7d94ad8dd682995f88bac8b29bc7aae74a2169e0fd0135189066cf56e57f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f9c1690fdb50ae649ac60066184c21b46cb5fd74c8089ca0ededd146eb938af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be36a590e8a7f22f8e273836e3214af4c50309a3729f0f3e647fbab064e601b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a31815a6be0a258b9c00be50a0bfc02039ca0283c9fe832d2a7e8491a543cef7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c01379762203e2845faabf9f7a7725021dfa2b45a7d8b9b8c57df0c06eba52d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cdbd617d292c4e91d3072a3e5df66bb5a85b7b31e612f865f3a08e508b7b945`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
