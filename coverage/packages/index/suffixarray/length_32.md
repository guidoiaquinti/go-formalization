# Independent review of `index/suffixarray.length_32`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general proof connects classification to exact half-index updates, including the terminal zero, positional packed byte encodings where applicable, and unchanged cells. Replacing the terminal zero with one failed the universal proof. The comparison passed 69,841 cases per declaration using seeds 17, 2718, and 65537.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Nonnegative signed 32-bit symbols and suffix storage. Length-matched text and logical suffix workspace with representable values and additional preserved spare cells. Unmap takes the actual LMS count and a valid compact permutation. Malformed internal states are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/LmsLengthUnmap.lean) · [Comparison](../../../../difftest/index/suffixarray/lms-length-unmap/check.go)

Evidence SHA-256: `de86c51cca6a4b85a59ee4cabf2d9632b8fc65eb4c106e2acde21f240bc86af0`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5027b59fa27476c9f0f7342b5f3fd0e4cca6d7056670900c3013a364eeaa8ad5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8d2d7dc46c40ef53dded964f3fb9f6f22a1a901ad8706feba1d4c05208bf490`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35b537fab791876ca7ff7d5aa4263e72a738472b9a1b272c2e7a177446d1fc34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c7c7d7f3be3aeeba521713646b52c0b3dc12425850d8b12c58bd92c4cd6d7ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5e7c5871a98dfa1cc63aea436614c286347896548d663846108813918e620e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `160dad6e72b57ca958fed2803b03653177a62e51a80e38b197496497b934f699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `311eb7578a0611bc9207bf0488af746c63ca4872a2a42b3e2d6770838e8d8fb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7b48d9a5aa396d388fef62a933cfb198a35253602753535cff0648d7b31a918`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae752070b9ca99e314a829d68fe2f663ed32c98fa9de3460d108fcdf446c314e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e6441168739f3d4ac12d8aad980890a181dc8501c3308ba62d093d71bc71588`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3934d3369ed73dd10152ca9ab3071ee4d689c74c84956dd44482e662d9e49e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95ce925035ae4b7a3bad70608184825c9c2fbc0abd6246ee3260a7acf985803b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3012b5bc66b43ff67c3207f6137739c2b7e62b759382c602c5ab97fc928661e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e9b8ed3c39c562fc8c75ce94cdd1e89feeb5d13b2d0e3c89325a8005c988ab8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32c93524ff67a80513c5f59443606baeeb2530a013516a31a694598a62cb0bb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b87d4ae4f7930c209dce872055c423a7050d62aa61840c121636e06952bf8e89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5bdf6a4d426f30d2b4feb83da390730a19fec83f90c2b22034246eedb2c53de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07e64e416810aaa53e07a08122ee1fec0edc7116536fe34bf6bcefc38e133ac5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ad57dc01d77c203dd9a692d87cbfdb2b5d2f86ee2a655a1f4fd8a427665a0c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16ebbde3a4fd2ab163d3feb2896f8c325118c71ad247887eac4477b26c78a0b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4046bd7c2d96ef1626596864eca359f02c795ea42e1a6e9adf643063d1d4bfe3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e4b8d3783e3cfab24252a655e6375e687c4c97c484cabee06dca4b9fa65d8b4`.

The pinned wide-symbol implementation stores ordinary lengths and terminal zero at half-index slots, with no packing. The control covers 3- and 6-symbol nonterminal sequences as well as the terminal proof witness.

I inspected Go 1.27.0's `src/index/suffixarray/sais.go` and generated `sais2.go` and replayed `go run ./difftest/index/suffixarray/lms-length-unmap`. The pinned native and Lean comparison on darwin/arm64 passed 9,841 fixed ternary texts of lengths zero through eight and 60,000 sampled texts with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/index/suffixarray/lms-length-unmap/review` checks four fixed Go and Lean rows. Three rows reject the no-write mutant for this declaration. Evidence covers valid length-matched workspaces, including retained spare backing cells, and valid LMS counts and compact permutations for unmap. The wide native tests use nonnegative scaled bytes as symbols. Malformed workspace states are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model stores zero for the final LMS start and the inclusive distance through the next start for other records. Nonterminal records remain plain lengths. A no-op length pass disagreed with three of four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,841 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `9ffbecb14625dfdea9167f5fd90c252a93409d18d3f72b13cff55a9b688bea36`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
