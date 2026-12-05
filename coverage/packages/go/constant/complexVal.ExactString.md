# Independent review of `go/constant.complexVal.ExactString`

**Verdict: FAITHFUL**

Reviewed author commit `ee01fa5` against pinned Go 1.27.0. The long fixture requires the complete exact real rendering and detects a mutation substituting the shortened ordinary value.

Pinned native Go and Lean matched 1,824 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures rejected six incorrect outcomes. The Lean scope takes delegated quote results and successful component renderings as inputs. The native overlay checks concrete quoting, lazy flattening and slice reuse within the registered scope.

Run the [reviewer control](../../../../difftest/go/constant/display/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/display/review`.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Display.lean) · [Comparison](../../../../difftest/go/constant/display/check.go)

Evidence SHA-256: `471e3e13b39def740a3ab32aac8aed9c2b78e15dcd5ba63c22ee896b98d3d408`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `4fe62294daba30cb8f665dc38fced5e4807699887522d61973ee2551b3359282`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `55f7bfc4ab7256ef073f6b10214da1965643e5efd00594b039be680e75f26e79`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `c8107f601b3fb463a1d39928473a6bd99fe21f92416caf17e3818ac83dc7ebe2`.

The source chooses exact component rendering before it formats the enclosing expression. The native fixture distinguishes this from ordinary possibly shortened rendering.

The current replay passed 1,824 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Using the shortened component rendering failed the long fixture.

Previous fingerprint `55242f2a335004f121027df58cd022d0671931a648ae103b917075ad5a17e0d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5438bdab90010da194f83056c94b98991d9331ea79669ac78fe217f4ffb8a6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c0afa2299b26003c4fe6d8458f35111b4cc1f73bcd6d76e0cb3fabacc032f75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe23f13d7c2d75ff9272dd246e3107e8aaa9b4f5bcd74a593c3994df42541de4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `485030b57b64d08747792c05967704aa521dcccce2e2ad410a22b0bcdbf0a6e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4594f13eedabe19c5aa25a3af597d3e82eeb2313e96e07548c0d30886f0164f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdccdcce379b1551761aeabf14c711a9557f751bce6bde148d14c1fad5a46786`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe53c11a3def62185885c9ceebb9db860403a6e34747e4bc453796036164ae7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f03a402c29661c40afd27a0cbace1262a4b98fc2bb7dc8001399864cf3504c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3b247f09b4d62a8dbf0376bf9333844411fdf0f91a76695619bffb518ef36c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30a9314e2c84fea9bd42b480ea185063b43229f6b2c2ebbc0f4cad137ba64301`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4bfb5393cc1ffef23e59bb724487bbdbf36b9b35520ec82b0707778ae3696b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da9b12c47744d0bbbe02658c5f557e90d5297c027abf389696f73cdef7580750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd5edc846ecde6018dbe17acc2f01241bc7b73d41b69f20dbe65859e5e020813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81779fa53864d1f849246e0bd7a38f62c24e17d38b00a8cee9db29896c6c2569`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e22a12789e6ca6d1bcf3dd18df25ce87cfec482af49c72ba5f48fd59c2fe9d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0102b1d03dba77d2ec61753ceaf30ba1256bda5d88cc8cd1cbfe101b4865a25d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dce24902cac992ed5053ade5b528a5d8a69c3deb579cb4f607298677d54b2ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39186d37e8d6eb3c53b480fbd0359d0319f1e1810281b4afda4d396e017ce5a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e637e9e8d58a36d37e2ca2e374d0511d9b02873e4e012da17c7561465712ede`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24e0a84019f7c0f8ec211107979d2c4fd27ce2ee541d8f164682f88c43d6d775`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b888113a1cb3278f06ac8a6ec07f958e06eeaa3888818d38f00baac656ba701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `819cc72ebb6a5ac443905f70e65a6606e07846662805aeb3c6d1cdfb844f22eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `971784ea23ad30e33339223b6ce774134e6eace5c2a849436c5d670dd45a2051`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
