# Independent review of `go/constant.floatVal.String`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FloatString.lean) · [Comparison](../../../../difftest/go/constant/float-string/check.go)

Evidence SHA-256: `b04a9edd48056bda80c45445ff6a63a59713a9b01e7b001a13e73a5c59a8c7e0`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ce59bb17d94317d30e6ffc7b1904be66ff4464e9472593b356b80663c5fea482`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bf5193f3df611774996d996ae908ddfc48d7ad804f1d68d2f46b9c624f6a9583`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6e9c1426120c2743355579a075c2b582f73726aa83bafa22a385ae56b85ec116`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d1a4f519d2169675ab08bdd3ab86ac4bfc3f9347fccda3795ac8c5110af9340e`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4268e4fdfe0976f7cb284c3080d8f0fd6545706da2a5ccd5ebd675aee1666199`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `465c3b7c361ff9eec2fc54702a90101209ab637feb166b2273c197d217363931`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `440ae67d9404d01a1c96fb62ab0c595302a2a02d3edc36fd841442bf4c0856bd`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `2ff10a93169fc97a2fb49b0976a026cadb6e633a0db6fa438791d1849c5ac656`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `6eb6b77b67f45d38376ed7c108d1dbdc112dce1158fd6d3a2ad38055dafb4cde`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `daa6ddd5fb49cffc2ae5f98d453ff4b48278d312aa95821bf65dcfa52f5032fc`.

Pinned Go formats the binary64 result with six significant digits, except that a stored noninteger whose preliminary text has no decimal point is rendered with the shortest binary64 spelling. The model accounts for both paths and their separate rounding rules. For finite values rounded to binary64 zero or infinity, the model follows the pinned mantissa/exponent scaling and the Go Pow profile. The native control rejects omitting the shortest fallback, always choosing shortest format, formatting the saturated result instead of scaling, and losing the sign of zero or infinity. It observes the scaled output for both exponent signs. The differential matched 224 boundaries and 60,000 sampled private calls on darwin/arm64. The literal control also replayed both modeled amd64 Pow profiles, with native amd64 unexecuted locally.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/float-string/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
