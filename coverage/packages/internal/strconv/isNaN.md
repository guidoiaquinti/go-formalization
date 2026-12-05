# Independent review of `internal/strconv.isNaN`

**Verdict: FAITHFUL**

Reviewed author commit `2606a78` against pinned Go 1.27.0. The native floating comparison distinguishes infinities from both signs and forms of NaN.

Pinned Go and Lean matched 2,880 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent cases rejected seven incorrect results. The check exercised the private Go functions through a same-package overlay, using noinline wrappers for the raw conversions.

Run the [reviewer control](../../../../difftest/internal/strconv/float-deps/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/strconv/float-deps/review`.

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Strconv/FloatDeps.lean) · [Comparison](../../../../difftest/internal/strconv/float-deps/check.go)

Evidence SHA-256: `46f5e619eb19b18e663a201b4b5a649a3efcc3eb9607334672fc943a89cb7403`

## Independent review, 2026-11-28

The exponent and fraction check matches the source self-comparison. A control case distinguishes infinity from NaN. The differential compared 2,880 fixed and 60,000 sampled rows. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `3adf0804152733d5d529cbc2a711b318f76d88caf8cff74fb1e12a1695f29154`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43b4612604125673414fbb1a24c47ccbc7f4db65cef39b6e049ba283aa8d92bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `418f38f5c63387d8da37e23bbe775f3e0d2229e306a7236bf5e54546a34eeef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af7b883f57a0b90cdff629f35826e7b4fbc0e028ff4fb55364fdc16e0ec36076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `456c089eed267c484eda192a3bdd6e48164c8c1bb457682cfbedb13f7e111820`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474a69556f849da8d1927caf32117320e7afd6299f727187006ebf48179b3fd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cb2711532925c903623fa1a6cf0e8f364d608331b92d72c545edb0c299e5403`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `766b5d4ca3b4dcba19eb0011af72974e1dabb4e04e43bf92f4e2e7c9c159b430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c1b7996f23354b6cfc6b2782c55d204ddd78d199fdb134c5223221e34da90eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `005d3674ac565b3234330f5b4fd2843640cba30783a28ed7fd97ec986762aa8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a4f198dbdcac78c5e9813a461ffac6a3405718230ccf72abf426eebfffab480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c93965597e9702f72bcb0f78b7e83bc0fb9bce557ac74cbb873967e1454cfce6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abd9aca4ec1e49f08f93e4c1210987d6a8007f93247c0605be73d50812c1a759`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f2176d23a62dea8e2f32358ceaa723bca36056a58cc20453fa629d315359cf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61d61b8f5f58af7fb713daccf3fd1c9d9e1eff67f9abde102b5876da3c9c342e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54b13e63bc990a4a33c3e3e2be304abb503d60ba41bee59705fd8d6a6c1aa61f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40ac666bc356faafa0e435ed12eb8332f02cd2dfac7b1d682affc7aebfe2c25c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `120aa0b63cedf16ffca42580d0df4cf31860e3bd76caa6e7074f426be37749e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3188ca0a8c14ece76761198722c954d7bdf7cfd4bc017e2676c0444d75b5284a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67aa805428bd8bc214818c356bc7cae3d8a88305b5366b89ca648ad25b1033ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59911b4541dab11947b375e899fabc79de8612bf1810c8b95e84fc2413627459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8415d85226880701d9ca60c1bd5aca5b9d5802ee26bd08a20c23459719dafb07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c41818b8a0421e2a0d164e77d4851482dcb554e29cac0c9f8279f81813b9f094`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
