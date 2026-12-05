# Independent review of `time.parseStrictRFC3339`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/RFC3339Unmarshal.lean) · [Comparison](../../../difftest/time/rfc3339-unmarshal/check.go)

Evidence SHA-256: `4d42ba88a3f50a3fcda34f2a0ceb1caaae9b28bfee7ada392aa51ad70ee314dd`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cbad32eaef11d1e7bfb198b7b0079e6b83cdead2fdba3f718333c79bb69a4d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cca1faf9c9a696006d37cfcceba48a964032d05d962f0f08f9b765a5b859754f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f70a43e4180ec84687a8b1fc9b6ca93bf7346f81666317857931602911ba7360`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5fe6db705a7be371bb74979b66160e61e1b7c8786bee8aef7a2dd449d7e887b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6c90d881bc5fdb9ee3206dd4d48ad7bfced7fd03dca13befd038219974d3335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb16bf7360b3ab2e2a475a00e8bb4c64949c9e1c8b900a4b68ddacf97e45b6a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce6968ffbc38a698a2e18f0a59a9071bb9ac2497f34ad3d1fa5d28472f42793d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2826b73a72ddf06fba7ce5ed688d19b44773e0d53cb998d829fdaf0ec6c6f3c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `432266bafbd8d308506942bb371956ceb8f15ea640137f7de4a84d19fd3a37d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c29277124d8e3c5c62ff0a87a1cf69a28e354539cea404d109776da24672879d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29320089876a62a3e2440931e250cdff1ac91312f0f78c281ac5744b85f4fb64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a65990e7f9eb0089a6c7c4affecff49fa6d8c99f62ac69fe5ae05e94e3e9b7c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15c9872795300a6a1bdba795543a352dc59bf97b53d10a0263ca2351f32aa8ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `596fe6df642c7f56133f61236319fe7c32d65a41e0dd4e26aa4f6694a951cba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `767e16a9801d9edad1b820f1f52234a574845bb1a619bd396de948ae3be64fc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `145f9b606a156fd55ca0cb1c0c2f51ecdab8c2e05a864904359bd96df1b22a71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f66da1ff430cbd071784279b9790d61126f9acb711ca46ae9bb768f72adf49d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c6011d866ca1fba3e40843aed21ce4a8b04f9882b6ba2086a082f74ff46317f`.

The source calls the RFC 3339 fast parser first, and invokes the general layout parser on failure with the original bytes. The added strict checks are unreachable in the pinned source. The model leaves the fallback as a supplied result function. Native checks canonical success and the empty-input fallback error.

I inspected Go 1.27.0's pinned `src/time/format_rfc3339.go` and `time.go`, then replayed `go run ./difftest/time/rfc3339-unmarshal` on darwin/arm64. Pinned Go and Lean agreed on 3,155 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/rfc3339-unmarshal/review` checks seven literal Go and Lean observations and rejects five mutants across the batch. The evidence covers canonical RFC 3339 text, the empty-input fallback failure, and the stated JSON envelopes. Error comparison observes the class and exact message. General layout parsing and accepted alternate spellings remain outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The private fast parser delegates failed cases to the ordinary layout parser. The pinned source leaves the additional strict checks disabled. Empty input exercises the fallback with exact error output. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,155 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `85aae582291661ef7045c56cdb239c3e9e02dc13255382724e08b94cdbd9371f`.
