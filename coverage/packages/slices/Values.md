# Independent review of `slices.Values`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Values.lean) · [Comparison](../../../difftest/slices/values/check.go)

Evidence SHA-256: `464972e528cc80ee727619dcab6acaea16fdbe7e98f8db0eb05eaf86c082e1d1`

## Independent review, 2026-11-28

The source captures the slice view but loads each value when the iterator visits it. The model tracks callback writes and stop and panic outcomes. The added control rejects snapshotting, ignoring early stop and swallowing panic with two, one and one mismatches respectively. The native and Lean differential passed 11 boundaries and 60,000 generated cases. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `7b2f2065210c8a0e22bcbeadbe9b7cdbcf50729955107f259f08ec97a3376157`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6272265d657a78e51daac5d1080e730062c85a924cec88d497ed1f1eac46a86b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7d69a1d8341b9a50e5876c2c1e609d3a31533748c1efb7ee68a9539105c2dfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2d3a08cecafd69b34d8a73f755be76502dc5364476a2c72bac9259ec8bf0cc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64e7ef6214d6517119ecbcefa6c73a64723b150285e6a27198ced74197175da2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad79add8cf4c0bc5bf760e4e169d5b9e03f5422917045d3c843b39d90b627abd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `130119a35739ec6c3db5d314c6fc0cad30f69e1c302b2c748e4967f07c210649`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2c0b9b7de430b95640ae19990c3405ae36116bced1cd15cb74e234072dfa993`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e41c43bd9c373e91b4167185025c7c71c90b975066c2ab78daca3e05bba7bb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05e75a1ea31b0eb38d14bfdb07b31bd26c3df126f56ba4f57ac9c03e094d7b41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3184c66d64d1b35161328b2c61ae865d6d5076080a42b5e615f88f22eb23b0dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7b99ef5574addeb29f4fb552d4ccdf2119b793bbbac6d14159fd9bb57075c01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e238e2556a76404d0cb5c61899c9ae4db0abdbff0384811d09c2cb75648a8dc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9b5f23a2cabf38dd1abfb1a183e819ef57881c351c471ae64347e9191c4b4e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca234c9eeb43243757392c0340197e223ac73ec65658edf97c949691fed34438`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aba9b4b5d39695df77052519fe355fe304e8ee3cad5e0b53d84f76729a83e5b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e290947239ed737ae32d29530ac3d0ba3e0e521151b50e6f4152f2cb6b1e4dd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdedb08904baab96533aa9134d8e96925915032463fa834d3589649b232f60a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58e28c657ec92cec8503713835b3335d96115dcb579d48bc82b6d73623c3c733`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f36dd1746f1fe328d768254891a3d29b18a0a210254e4fffd5c105c423b774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbc60c10d548ca81e6a5d612c0c4a5a2995c20a37c1e9ac9d86aa3e040897f3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce41b38b1c60c34e3fd1de843f14a18727fc95fd2333b430548720713e428519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dd60fcdbab5cc472a2e0044345c48c1ef28c6c76365cccf2bcdccc37892cfa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5da91581d71e5cbbd6e213a6883a4384b1edb3c5bae040da22ab5ea316dba2b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b72a34146c66cde0ff377274c03c898dce6d2968ff42bade5f8adae4b6f61e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e33a3b41c077a359e6deeb903cdce720196b5d4903b068f53db28a68285c3c18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91402a905fa0b650bbcf273813e444f338b9a4fb6e8eed2476aa41757d9c0e2f`.

Reviewed ec0f2ae against Go 1.27.0. The returned iterator captures the slice, ranges over its original length in ascending order, and reads each current element before calling yield. It returns immediately on false and leaves callback panics and edits intact. Calling the iterator again starts at the beginning of the captured view.

The independent control tests five fixed model outcomes and native capture, stop, panic, and replay. The caller extends and then reallocates its own slice variable after creating the iterator. The iterator still observes the original three-element backing view, including an intervening mutation, and excludes the appended cells. A snapshot of the values at construction or a traversal of the caller's later slice would disagree. The native control also verifies callback panic identity and checks the retained backing edits on the next invocation.

The complete replay passed 11 boundaries and 60,000 samples under seeds 17, 2718 and 65537. The claim covers sequential use with bounded backing edits, and the Lean model is polymorphic in callback state and value. Concurrent or reentrant mutation remains outside scope.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/slices/values/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
