# Independent review of `path.Ext`

**Verdict: FAITHFUL**

## Current revalidation

The proof identifies the first dot or slash found scanning backward, so only a dot in the final component starts the extension. The control checks dots in directory names and a final dot. All six target comparisons and six reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `1b7a09f9b753933dd7e251ccd91b7140c7ebf8e962474f5f3bd8372a64e47529`

Independent revalidation passed 116,802 raw-byte profiles on Go 1.27.0 darwin/arm64 using PCG seeds 17, 103 and 2027 on stream 0. The independent control rejected a native source mutant involving a dot across a slash.

The pinned loop scans backward and stops at a slash, a dot, or exhaustion. The general Lean equation finds the first slash-or-dot marker in the reversed bytes. A dot yields that byte and the suffix in the original order, while a slash or no marker yields empty output. This covers the final dot within the final component and excludes dots in directories, including when a path ends with a slash. Filesystem semantics are outside scope. [Model](../../../lean/GoLean/Path/Parts.lean)

The pinned comparison passed 116,802 cases on Go 1.27.0, darwin/arm64. It covers every byte string of length zero through two, nine additional boundary profiles, and 17,000 longer profiles per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The seven-case independent control passed, including a dot in a directory name, a dotfile, a trailing slash, and malformed bytes. Dropping the leading dot fails the trailing-dot equation. [Comparison](../../../difftest/path/parts/check.go) · [Control](controls/Parts/main.go)

Run `make diff TARGET=path PACKAGE=path SYMBOL=Ext`.

Previous evidence digest `32dca153632cae6ccb62269076183532f6de9b310937f540a413629227c07adf`.

## Earlier revalidation

Reviewed the reverse search for the first dot or slash, including the empty extension after a trailing slash and the dot returned for a trailing dot. All seven shared part fixtures passed. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 116,802 raw-byte profiles using PCG seeds (17,0), (103,0), and (2027,0).

Previous fingerprint `1844d2f0207b300139cfa23a9ab10cc78edb1414f37446db71fac265ce2a657b`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
