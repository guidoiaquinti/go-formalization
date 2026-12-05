# Independent review of `path.Clean`

**Verdict: FAITHFUL**

## Current revalidation

The slash-component proof preserves unresolved relative parents and prevents cleanup from passing the rooted boundary. The control checks the difference on rooted and relative paths. All six target comparisons and six reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `76459210b5580afd2901e529a5f947c14b987f8b26ecfab382d4dd7b9fc07c0b`

Independent revalidation passed 60,524 profiles on Go 1.27.0 darwin/arm64 using seeds 17, 2718 and 65537. The reviewer checked rooted and relative parent handling against the pinned source and the registered native control.

The pinned source skips empty and dot components and uses the `dotdot` boundary to protect the root and unresolved relative parents. The proof identifies the model's byte scanner with slash splitting, relates its reverse stack to components in output order, and proves the fold for arbitrary byte strings. It establishes resolution of parents, preservation of ordinary bytes, and the final root or dot fallback. The claim covers byte results. It abstracts allocation identity, native integer overflow, and lazy-buffer storage. [Model](../../../lean/GoLean/Path/Normalize.lean) · [General specification](../../../lean/GoLean/Path/Filepath/Clean.lean)

On pinned Go 1.27.0 darwin/arm64, the public comparison agreed with Lean and the independent oracle on 524 boundary inputs and 60,000 cases across seeds 17, 2718, and 65537. The runnable control rejects treating rooted parents as relative on `/..//a/../.` and treating relative parents as rooted on `../../../a/../..`. [Comparison](../../../difftest/path/normalize/check.go) · [Reviewer control](controls/Normalize/main.go)

Previous evidence digest `2ff24f2dc91ba658b2730bb92335f63a3ce63816f57625f1885c3fda3b7d69c5`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
