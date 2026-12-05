# Independent review of `index/suffixarray.expand_32`

**Verdict: FAITHFUL**

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/ExpandLms.lean) · [Comparison](../../../../difftest/index/suffixarray/expand-lms/check.go)

Evidence SHA-256: `aeec497708d53d03f367f5ae53b3e043d30e17d31df9a10ec868380d5f395cd5`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5161dcaa68db6157740f2ebb5a1ad73d80827c8c9f5b20e3fafc5c62ed42008c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22b8789ccfe1bc992f767b11126721163e1fed496064752266c399cca395fc80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `700777497649593dee6e811e0d92c88fa5011623ee1548dc3cb4d2bf36e63e69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49cb5d8ca741e648bd6f149dfbacbd556f6ea991e54d44b156089b20880e9b35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88253785acbceb1b6905f23da18fa913bdf27eea81287106314460772933b22e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4994a9fb58c56fe06c0840d63940359c57363f4c46dd1dcf3b462151c2916859`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05f45f52732edc236e42931fd983a6a09c5edc1776c1d88e8aaa2b55b91839f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `171d8005811be572959fcb6907f4466540e4f9bb69bca979281fa65984de56c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d318f0983c2135501e11d093a18413b6c085c4ff111f719be3c109f638ee367`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad8ce73708491b17aa3f57bc62370fa5b7f033d35144d560953ff1755206f7ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df58eff37e622b64feaaed522ca396679e3d0dc35335d1509923d744fc824218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2774fdca95f0f3d90cef6ee59ebb3fe346ec2e4b6998dbd28b130121d0668bff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c0d6f82a0f22bc5252900d39e3462fd27116116274c09deb4103879151835a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e71ac77d86d8bbb7ca9a4ba2b170b80bff1dbebefe23c5cf26713e8fd82af68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18ac3b2313ee928c0d85e27e76834b4def6894012df9dd1a2900643992c5ca6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efdea482c740a31673aee994c715b2df0a8ef7426ec46a6334ea60eab577f1f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7ac163761067d169d89c4b027c6410a92eae6ea7494c500a6eaca5ec3d44f86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc8c00cc244a8ac47234de1fd239e03dd7b455a23aa940326ab1995448f4d69a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `484ae68f80234a40ec3c3fac3a0d207283ed9a96fa3265747ffe4a077df28e22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf8a3ee64c8c7706d0b013c83f80823ca8942054077614916984e56e49990f74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23007b89238b205a4002f9e20acd65b4f9876fc469d75eae4ca4699968b23b15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d5a18c939c0602f6f4aeed9f99202388e1b22a977ec652e1ecda69fae8f7e3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62c9bcf0fc385225aadbfdcb7bfeaac25b1c4ec5d1dc6278b8841900a1741df9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaf2f6f2a7e5a5d78de446129846276582a2595c2fda08a2ecef80f60af2cac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9327ff92b3c9157a6f3ba0d05bbd33e054798cdb9cef97f4626e2de5dc07b80d`.

I checked evidence commit `95f1348` against the Go 1.27.0 SA-IS expansion loops. The source uses the supplied alphabet geometry and signed 32-bit symbol and suffix cells. Native fixtures represent wide symbols by doubling bytes, including the profile with symbol 510. The backward sweep takes each compacted LMS entry and reserves the highest remaining slot in its symbol bucket. It preserves the relative order of entries within a bucket and clears the other suffix cells.

Pinned native Go and Lean agreed on 8,178 exhaustive ternary-profile rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/index/suffixarray/expand-lms`. Four independent rows passed with `go run ./difftest/index/suffixarray/expand-lms/review` and rejected seven wrong field expectations across the variants. The controls cover equal-symbol placement, zeroed holes, nil or cold or warm frequency state, and preservation of spare backing. The scoped kernel audit passed. Scope assumes a nonempty lawful sorted LMS prefix, disjoint buffers and representable indexes. The ranker in the oracle is fixture generation. Sorting a whole suffix array and malformed intermediate states are outside scope. [Independent control](../../../../difftest/index/suffixarray/expand-lms/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. For nonnegative int32 symbols, the model reserves each slot by decrementing its upper bucket boundary and walks backward to preserve the compacted order. It clears other slots and retains spare bucket and frequency cells. Four fixed rows checked all profiles, rejecting seven incorrect field values across the group. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 8,178 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `9b429b6baedbf0c24d396f94ca722b8633fafc16881a4863583066581039f9e3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
