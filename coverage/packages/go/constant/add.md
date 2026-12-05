# Independent review of `go/constant.add`

**Verdict: FAITHFUL**

Reviewed author commit `da4817d` against pinned Go 1.27.0. The signed maximum plus one promotes to a large integer, while the inverse boundary falls back to compact form. A rational sum keeps its rational form at denominator one. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 961 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Eight independent literal fixtures reject thirteen incorrect observations. The model covers normalized exact results for the registered canonical integer, bounded rational and Unknown inputs. Go's native and big-integer arithmetic paths are compared through their returned value and representation.

Run the [reviewer control](../../../../difftest/go/constant/exact-arithmetic/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/exact-arithmetic/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ExactArithmetic.lean) · [Comparison](../../../../difftest/go/constant/exact-arithmetic/check.go)

Evidence SHA-256: `bec667b93368606704da426f67850faf44b369c0d9ae552841e6c7847455866b`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `5c3c1594be0295d37c01fd0a28ca2d42d405202c4f226db61b9113de7ea52e3d`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `3af8f3e7ff16ca74553010b1454669b5959037ea4080ec21a52a7cd0865f76bf`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `7768244056f0ff0298b088a69393844b1e0fbaeec1b5ead0df083212a5c2941e`.

The wrapper selects BinaryOp ADD. Integer fast paths and the widened operation agree with the model’s exact sum and compact-or-large classification. Bounded mixed operands use a reduced rational, and Unknown propagates.

The current replay passed 961 boundary rows and 60,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. The controls reject overflow wrap, unreduced carrier choice and loss of Unknown.

Previous fingerprint `906c7bd7b8f9c04e7e3ad82e479ce8bacae47073bba66b861e5f2fccc0bf40d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32fb6c030373c73968cfe4043a1b01edae20ffeb0e8f966b9bca5ba0922291fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd8f37f76cc0363b97d5e637ab8865039de79e3ed13b3780d4deef7e04d3370e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc7bd490ed4c00e9ad68c040cac3767e635a26615a3c3fe6e17eda42e003496c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c43ff8964982e136b87f325fce13514412f3e3253e072bc3c6e09ed28d641174`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4591490ddb0a644246d09ed937f3e2aea096500b0ab705dee1b48162a23c7d9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02f1c32a5166c9679627d553eb07697ed763533b75a19eaea806415994979d1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c901cc5940fffd87301eb681cf40861da42ac7747215d631737f32b8be285ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96428b76ed3a04fcf1707b93a08eb9b7c79d69892200ec067b6363ed417c395c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd6188085d24bc386204e143f0e6255246fbc347754ecdaa23a380336d44c4f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `532da5cd70ac83ed2a6b250b218f57c25cf726fc45d53df8988b4348139151bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `432a9c02c4133a4894e5b70d455e38063cce67ef66e1ff3188cdbfdc07ae8810`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6b181d73581fa6957ba6cd2d7045311bbff1499ce69e1d0c149b524e6365c32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `993bb8e83e2cd9b83a284de3ad51c31b7558a8539fceaac04cb8a3ecbae9a8ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0e8246d758b01cdad96a5654f55e19f2df9106061ffe73700694e70e317890c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd76506f66e46673de51b7a893584ee11655582e1d706bfbac9046b070d90863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `243ed428ce682fcae41d9ee48b0c72638ef51659916043e9abb6f6b060c32b07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43affccc1ba67534363f9d9e4c6435fd7c6c40f68e8e42b494f4e22cacb646b9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
