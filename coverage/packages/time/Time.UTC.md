# Independent review of `time.Time.UTC`

**Verdict: FAITHFUL**

The source passes the internal UTC pointer to setLoc, giving raw nil storage and a public UTC location. The native control checks the raw storage and stripped words as well as the original receiver remaining intact.

The author scope covers raw packed clock words, opaque location identity, nonnil private receivers and default UTC and Local globals. Zone lookup and concurrent mutation are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 1,000 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a separate native pointer-identity trace passed. The trace distinguishes canonicalization by name, retaining monotonic ext during stripping, and accepting nil in Time.In.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/location/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/Location.lean) · [Comparison](../../../difftest/time/location/check.go)

Evidence SHA-256: `cf9eae7790a9c6a54b22be511067dd3e4c523efbd2cf0f62524005f95a64ae6d`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `782fd3cf8c01eb4c9f92f5078d23b56ffa6c8860fbc23110f12b59ebdd13f3a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52e92ee1182a820f9d964a79aa100f117e32742fee6f0e3e9519bd6fed791f44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2de6c26d52ad60aed211cad187220ad85e06efbee51555241f35ac4e2abacda7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eb2fc34c98107ec1a5d33bc7ec7fd7a1fccace5323f0b17d6418cb411809dca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d8e46fe8c5bc2615afd5194e59e0511398ec5a3665279a4e7f0b84b406a96e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0075da1f74766f77d9e3395d6bc4c329466b6999bf2b9308d7e8eb7c330cfd0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00896ad58c09d2d84d64224ffd10fed79baedcdd2ccdd405279796d13e32e863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `776f6a8da4edf7c0b295866a22dafe78b5ffd5d73c198af5236fc2a6a9e3b12f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f35058abebc75964f2965ad171c384431e4ccad50bf1dcb0d7b8a52d63b6454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95857e9aeaedd1a20c2f14ee6b49187bc7945b1d4e7547c986411ba7496328fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b0faac6b80470398015d757d4eac6672f834c75368da9447c52f60c4be68cf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `245e01408ee59d9c02dd11303e52ff11cd8b6dc9261ea756a261016b8d284226`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38373a47e07bd32d5debbc019cfe9b140ed14215a7e3f5929be3fbf6c69fc48e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `468411019a4cb1da2a9fa9bbaa96998a0be7baa9a2b9460345069c01028de1e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16a9c7a4882bb8b80a9722bd3302ec07b9f192e13a7861c276c82126409ca65e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27c26614a75223e888a3f19a0259453de8135792e616834f77cbea3f7b00b3c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0779f4a3a0c25ede5350ceec8e502009867e983645dc5d9960316803db06eaa2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8d4956e0f7b773c432f8e420e5d57f2e49082573333939f429311c931b0a858`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdfe207dab7331de0be9b7a8f6beb111c183c253426bb60569b5f957af696c59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc0966af295a01ae5901ef980f42ce46090419205bb19112b412461cde95286e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8823e930df2bdb948540f2135b49ffaf3376648d95ba8a3bb14bd8cb0a7cf2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49c79fb987b32b7e2c0267b5a95aa00bdbfed939e9fff5d99ff01fe3f0d7ed28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8de7ccb3a911cc73c2042db8c9061747f048536bdea6b5b736cf125cf0dcb39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9fce6ad8b8da4623c5cb3122838455f207fa053138ff8f1ae0edcfa6ef360e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `681c8778824edaad81ac279cc08f2546b47044f145b655323dc41c8bf9ff70ee`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The UTC wrapper clears the raw location field and strips monotonic state. Packed and unmarked literal rows check both backing words. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,000 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `4701dfe871be865068ed2814774645246f9e8f127519672dd1c532eac824b76e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
