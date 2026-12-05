# Independent review of `internal/strconv.Error.Error`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Strconv/Bool.lean) · [Comparison](../../../../difftest/internal/strconv/bool/check.go)

Evidence SHA-256: `7a6a20bb7c69913ca4dff7a8af6d3560f4631b90c2ca5d7db271d0e0073b39de`

## Independent review, 2026-11-28

The four pinned error tags map to fixed messages and unknown values map to the fallback. The control rejects a swapped known tag and the use of a known diagnostic for an unknown value. The differential compared 4,416 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or the two formatting spellings. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `24d72b7c15068e8962dc8b81d8968e429803b1ba84b5dd4b7819f2041493faca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fa2db25c473c0f18123930dd7fa5f6ded6837d851260b2b8b6820f77114e45e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `372ac2e550bd6e61c929d3958d57ef6c198fb32193b6c9d2f84505cc68e7f03f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `302e17826dd13ab0f105a442b860cd2e72f7eb4cce28fba87499e4c04b75087d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6439ebf6c3feface49b61897304f671f45e3cf09a6b41e5bf8d9bf7ac2a49673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65c588cf2d191208880d8842b0ec85804b65d7709c6416fcf9c0cdf3afac5586`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b571b892d19199daba20b76211e2dd6e407117d7603b133b1bfe8e8e9e7d8f24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f63f320759dac3ede998c6c1927152bf6dc0f44d07e829cd5cdc7382bf56aec4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9effbc13f2a39c553ae3ce3fc33cd4308e1a93b0584cc8051aa3151f10e305f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `286d1bf8861ff7ad594cd6f5051b7e83f8517840effc225f021855805205bf51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac8b545707dd31fafe1c1885d304bae81c624f76aefbf3c9a9f9d70ca76cc3e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0249286cb8b8d63bf1055bc77004ca6ea8262268f271727d55a05fa479a0655d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cf2e660de1fb8ad3de0c8e35409c25da7c568542c4066a17b1e772e468bd38c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `393612ef9dc89ca055cb231466dd83c18bb76337a8fa7df678d690e23932206b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ea397bcd07ee52b014a6440b1a82673abf042fc6030eb5bec9334c51880d8e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c91774365a339305ab9a389e2882ffa901253b5f463370ac770a509048ded691`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `912e18132f2607d70a3e857277397f958732fea7dd45b52f73b995216c30a0cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9224097147bb75bbd2630362efe81024830e9bf9d7c83fbd96672ac95d57fc14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6670f221408788209436d8628f3e8c699ad06a925fdb5bd6d556a8f6f52f3cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01e490b0d6a73d94f7c486b494dab860df4a005cb9959b0142d4017a7cbf30b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e489c3873b6bd88a78b022d3307e42690db1434ef53247f53692ca24c39be40a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a52f095ec3829bf9df21f4e21d930b0132d8748730c97bad7ae00c251a566698`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33bf577fc31b262acbdd6600f2bef7176d20b2d265b5fc397192972c51549257`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bd931626e5f84451bf6d2518bde1af06bf1f488c1ed1af76059acc870bc284d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79e30ed72d1ba535e195e92b4b56815cdca9d949ad1d68e69315a1c0eb130915`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `538ca1eadaa105841aa8a17d8a093f4e9706e3412d3a7e6018b93027d93e863c`.

I checked evidence commit `cf525f3` against Go 1.27.0 `src/internal/strconv/atob.go` and `src/internal/strconv/atoi.go`. Pinned Go maps tags one through four to their fixed diagnostic strings and all other native signed tags to unknown error. Independent cases cover each known tag and the native minimum.

Pinned Go and Lean agreed on 4,416 fixed cases and 20,000 samples per seed using 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/internal/strconv/bool`. Five independent literal fixtures passed with `go run ./difftest/internal/strconv/bool/review` and detected ten wrong observations across the group. The scoped kernel audit passed. Scope covers arbitrary raw parse strings, both Boolean values, legal destination geometry and signed native error tags. Allocator-selected capacity after growth is outside scope. [Independent control](../../../../difftest/internal/strconv/bool/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
