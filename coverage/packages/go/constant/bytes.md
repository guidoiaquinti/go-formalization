# Independent review of `go/constant.Bytes`

**Verdict: FAITHFUL**

Reviewed author commit `56599df` against Go 1.27.0 `src/go/constant/value.go:724–750`. Emits the shortest little-endian byte representation of the magnitude, with empty bytes for zero. Unknown and Boolean inputs panic.

Nine independent literal fixtures passed against the pinned native declarations and compiled Lean. Using big-endian output changed five fixtures. The control runs all eight altered rules and checks the exact rejection counts. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer/review` from the repository root.

Author evidence passed 3,024 boundaries and 60,000 sampled rows at seeds 17, 2718, and 65537. Scope covers canonical integers, Unknown, and concrete Boolean wrong-kind checks. Inexact low-word results record the pinned implementation. Incidental allocation capacity and allocation failure remain outside scope.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Integer.lean) · [Comparison](../../../../difftest/go/constant/integer/check.go)

Evidence SHA-256: `2e451eaba2ee91ca9d9a0f93f556d2e2496e091a280debe6fe8e2e11bc50cd13`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `6e78f0c84d0703111dfa7d85c6c8233864fdfdd0c3fb9ba80f8885d92811edf2`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `0f29c45d853b76362ff5ef51bf8ab79fce002e815b7efb6625237e9692520d5d`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `b7bb48f41f50b795f3f865bf3937fc8dd73df528fee6253cbc8141767a7ff6ad`.

Go emits each magnitude word in little-endian order and strips most-significant zero bytes. Lean models the trimmed data bytes and excludes capacity. The overlay checks both signs, zero and wrong-kind panics.

The current replay passed 3,024 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Reversing byte order changed five controls.

Previous fingerprint `996f5dac2fbc7b439b44909ef519ee66e94bb7a1a8906bb8f2f29cd3070dd7e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0898e51a924ab87b5aa9a0a365b537b9ae0f727f3a4ddb192610dae2270592c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5399daba9a33646ac1cbba67caa6cd5c198147f0a32c71b899e630249f2104f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c415ddfa46dbf7c8a8c6e714df7df700f99a8fce012f989c0a1bd0d872a3898`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22294b895f00d60a36ba9569463e2315059c737fc25338441fd8165967255620`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64ecb383632359bc6901491cca9ee642d1cae5084abea7ccef6720195fe5dc3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd0753c7368b7236b18516fc546df0ef9ebd51499c68c57b33a713e48f0ed0d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c9a034392d51532d7557100aa221d90e404e93d395d16cc5579ee715f274c05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c57093944cb17ba93bfbbcfd7ed2cab58f04a34f7b1f83bd70ed220554a0ef17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09aef2e832159f29d5c23e3d611ed892f12a6cfb783ee91276ad3bcaf835cce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8fe97f8b53c9154df8f60c9ac226e3e3adb18f212e404b3772722e0416b2255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `092c9183555de49d1b9b864dc926bead87f673bbe1a051cdd77e7d3b1390689a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a21b3ee863fc556e7a3cc9285c93aa8658c1bf17487844ed0371c9be81099d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbe6a32f0d30ad0665387dd798c2edec7662ce4e91957fdce93256daafa4bda4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05550ed86b1678032e66af6eadb8470a81b9b07c6d1d698a5a8040d636eb1695`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee77821fe8be6a28fdd7f2656dec7736bc908cf7acd52c356d7668ef5fdc9e30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c151d00e66f6303f45d7897e8339f8de908890536f4995f9049367cd0c0d5f24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0311d622c40021de04aa7597c1f7aec47670f38d75e69fb9b42474eed610ca7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f09353916a1248732065e0d6508cf6c49596c4c2297d32e2031f181cb002a8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c96a7462ca33bbb7761ae8a2b1ec98935af06f06101284c9fa1e6d970faaceb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73298a6ca585763838738d662cd9586443d57f690353190244c1ff637944eca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ce89f3ce9eb9859ff4fa3b009fffaab2200572e0db594bc834a7ed2ea3176b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16583965e9fce1fb1a59f9f3456dd3cf6e5f66f829150a9187fe025df25200fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1fe0f15efdce2b2a3e31c170551130bc9d7355c3d470c6f86b0bcade4ab2126`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `621ac60e22f2fadc5709cb904917fdf404137eb91eee5628c61f0dab4ed380b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fac1122f6d218b9204a27854deb6cdf97ffd6be51df9c6cfa6ab00dec5e2d57d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
