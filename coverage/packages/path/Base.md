# Independent review of `path.Base`

**Verdict: FAITHFUL**

## Current revalidation

The proof strips trailing slash bytes before the final component split and distinguishes empty from all-slash input. The native control covers both degenerate inputs and repeated trailing slashes. All six target comparisons and six reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `d11703279ed02d4ef67400a573e4ba8b9da91be7222a5f68a03d787d934c7d49`

Independent revalidation passed 116,802 raw-byte profiles on Go 1.27.0 darwin/arm64 using PCG seeds 17, 103 and 2027 on stream 0. The independent control rejected a native source mutant involving trailing separators.

The pinned source handles empty input first, removes every trailing slash, and returns the bytes after the final remaining slash. The complete Lean equation strips the corresponding prefix of the reversed bytes and applies the exact `split` result to the stripped path. The empty original path yields dot, and a nonempty path stripped to empty yields a single slash. The first remaining reversed byte cannot be a separator, so a nonempty stripped path has a nonempty final component. The earlier equations also preserve the empty, all-slash, and trailing-slash cases. Filesystem semantics are outside the claim. [Model](../../../lean/GoLean/Path/Parts.lean)

The pinned comparison passed 116,802 cases on Go 1.27.0, darwin/arm64. It covers every byte string of length zero through two, nine additional boundary profiles, and 17,000 longer profiles per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The seven-case independent control passed, including repeated trailing slashes and all-slash inputs. Returning the input unchanged fails the existing empty and trailing-slash equations. [Comparison](../../../difftest/path/parts/check.go) · [Control](controls/Parts/main.go)

Run `make diff TARGET=path PACKAGE=path SYMBOL=Base`.

Previous evidence digest `1f7c6469e73cf6434e958fc34af9a9f325375d087c48a9827d0f4025c095d77e`.

## Earlier revalidation

Reviewed empty and all-slash inputs, removal of trailing slashes, and final element selection. All seven shared part fixtures passed. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 116,802 raw-byte profiles using PCG seeds (17,0), (103,0), and (2027,0).

Previous fingerprint `4d9715b8742ffefe424ee3c224410d6907d64643aeb06505fbb3b50c0900bab1`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
