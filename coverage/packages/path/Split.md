# Independent review of `path.Split`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the cut immediately after the final slash and reconstructs the original bytes. The native control checks slash-free, rooted and trailing-slash inputs. All six target comparisons and six reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `25f5cfdbd4672343304a65d9a29a93e7c23e193d5a61282d97fa06caadadf34e`

Independent revalidation passed 116,802 raw-byte profiles on Go 1.27.0 darwin/arm64 using PCG seeds 17, 103 and 2027 on stream 0. The independent control rejected a native source mutant involving the final slash.

The pinned source cuts immediately after the final slash. The complete Lean equation obtains the same cut by subtracting the first slash index in the reversed path from the path length. When no slash exists, the search index equals the path length, making the directory empty and the file the whole input. The reconstruction theorem preserves the exact input bytes. Allocation and byte-search implementation details are outside the claim. [Model](../../../lean/GoLean/Path/Parts.lean)

The pinned comparison passed 116,802 cases on Go 1.27.0, darwin/arm64. It covers every byte string of length zero through two, nine additional boundary profiles, and 17,000 longer profiles per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The seven-case independent control passed, including repeated slashes, no slash, and malformed bytes. Returning the entire input as the file fails the last-slash equation. [Comparison](../../../difftest/path/parts/check.go) · [Control](controls/Parts/main.go)

Run `make diff TARGET=path PACKAGE=path SYMBOL=Split`.

Previous evidence digest `812b5e46b18124f0f6c345d18f2118fbd98c5594ff76fb12ce03624352bb69fd`.

## Earlier revalidation

Reviewed the exact last-slash cut, reconstruction, and empty directory when there is no slash. All seven shared part fixtures passed. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 116,802 raw-byte profiles using PCG seeds (17,0), (103,0), and (2027,0).

Previous fingerprint `30f8e7221fb8e9fcb8f013b7cc519d005059618709df914b6eb11b91a42f5547`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
