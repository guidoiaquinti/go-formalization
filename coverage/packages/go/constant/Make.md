# Independent review of `go/constant.Make`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Make.lean) · [Comparison](../../../../difftest/go/constant/make/check.go)

Evidence SHA-256: `d1fdf7de7e911651ef03ea13d0a1b1027ef58d91742cb0086fe8577a925af6ec`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `f1864930e23690cadc9b6631f59a7904c294715597f14d91e524f1561b182d05`.

I checked the rounding helper change for ToFloat. The helper is now public within its model namespace and its definition is unchanged. The Make evidence still exercises the same cutoff, round-to-even and pointer-retention behavior with the existing comparison and control.

Previous fingerprint `a64da52d38e5ff3530acb92d19778267592b63b0329b3b764f3a759e939aa2eb`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `9c98f074d89b16688f96607d0c9c246467dfe3b6cfa8e012afaf27639cc27b56`.

The Go type switch dispatches the supported scalar and big-number inputs. The Lean model represents compact integer selection, float zero canonicalization and the rational conversion threshold. Native checks typed nil panics and the expected backing identities.

The current replay passed 253 boundary rows and 120,768 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 10 fixed reviewer fixtures passed against Go and Lean. The controls distinguish threshold, rounding and storage-reuse mutations.

Previous fingerprint `335cb5a8bbd555e5650f3eaf2d83567dbf5d39bed6e61a976d50b93aefa53c9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35e512acc89e0ec712e88360ec1260cad991ed70000ac33cf098e99cf148ba9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `680057c7c90df0543005d37ceaf22e1df63705944e229518beaee75773f2d98f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b4a69f63f3ec84940de6e7454f2a0a19ec5faa347c3cd73528e9089fbb9412e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5ee67da42735d939468f56ab37f6f0d9b8a5241288de2b66be3416e1c912ca9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d84c9d78471d247c896c13a58e57b191cdd4733922c51ccada6cd7cda2384dc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fd30b0283aa46ad5133ce9ab91a9f8aec14dbedcdf64f9af6fb597f439a215d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c49d72d00d709b340280d416df5620a656a0b1a9a731d283ca8a9d879300d92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8051045e32055a4867d0ddd477d027a50b52194e4126b03d05c1fac9b996e05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5daedb23b2ae734e2644f893eb81b033981035d14b3b598896ac6ba70d83739f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5874cbbdefa60902b602b218e5e6aab67f1b09551dce3f96d6fc25457bff30a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `906b63b6aed307f4e184029305b1bcf1b67426f90bb214c7de5c6c9aefa25608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2ae70d8b5c26e9b3d83f09ba9da75da4aa65fa2419c1a31f12391d6acd4d962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a72f68fe336ceabeb99b5a07ec16e01516d074afc5f3d966c86028ae3312261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e16eea25b5cd2cacf0d585ab84434076dc2436b8f9df7aff884f0503eb8cda1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13885f26cad7c30754530970e36c30a33e5607df7cd601609bbbb90610d829a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71a1df140b428218ce5f9c1521577576a4fadd8d57ce85b50d7f93c862b0dd6d`.

Constructs a constant for bool, string, int64 and supported big-number pointers. Canonicalizes numeric representations and signed zero, preserves supported backing identity, and returns Unknown for unsupported types and infinities. I checked dispatch, reduced numerator and denominator cutoff, nearest-even rounding at 512 bits and signed-zero normalization. Native records verify that retained integers, rationals and nonzero floats reuse the backing pointer and that a negative zero result is positive zero.

Pinned Go 1.27.0 and compiled Lean agree on 253 fixed rows, 120,000 sampled ordinary rows and 768 seeded large-rational rows at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal fixtures exercise 4095- and 4096-bit component lengths in both positions, half-ULP ties with even and odd retained mantissas, integer and nonzero float pointer identity, canonical zero, and a typed-nil panic. The controls rejected two cutoff alterations, two tie-rounding alterations and three identity alterations. The claims cover the registered concrete inputs, finite binary exponents within the tested range and exact dyadic input floats. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/make/review
```

Previous evidence digest: `b39444eff799cfddd90c4d0e9ae35e64fc5619f2a351fefa98484d5adf870914`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
