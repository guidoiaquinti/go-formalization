# Independent review of `path.Dir`

**Verdict: FAITHFUL**

## Current revalidation

The proof locates the last slash in the original input before normalizing the directory prefix. The control distinguishes splitting after normalization. All six target comparisons and six reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `7d4b25a093e321787ce3eff6b88bf953edc1c8ec48e60ed986da9fb58325d9a3`

Independent revalidation passed 60,524 profiles on Go 1.27.0 darwin/arm64 using seeds 17, 2718 and 65537. The reviewer checked splitting before normalization against the pinned source and the registered native control.

The pinned source splits at the original final slash before cleaning the returned directory. The kernel theorem gives that cut for arbitrary byte lists using the reverse search and composes it with the slash-only Clean model. With no slash, the cut is zero and Clean of the empty prefix returns a dot. The native oracle independently finds the original slash before normalization. [Model](../../../lean/GoLean/Path/Normalize.lean) · [Comparison](../../../difftest/path/normalize/check.go)

Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 524 boundary inputs and 60,000 cases across seeds 17, 2718, and 65537. All four Dir control fixtures passed. In the control, cleaning `a/b/..` before splitting gives a dot, while the pinned implementation returns `a/b`. [Reviewer control](controls/Normalize/main.go)

The claim covers the byte result and the composition with Clean. The independent proof of general Clean normalization remains separate. Allocation identity, native integer overflow, and lazy-buffer storage are outside scope.

Previous evidence digest `aadb119a29da7cf5a95961338f808c16c230a38f00319bb8671b884102311596`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
