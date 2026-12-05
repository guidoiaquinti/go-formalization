# Independent review of `slices.rotateOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/RotateRange.lean) · [Comparison](../../../difftest/slices/rotate-range/check.go)

Evidence SHA-256: `a6c2dfdbfb835f2adbe37694c00b1e85a56c4cd5b07774d65383c9091310f0b1`

## Independent review, 2026-11-28

The pinned loop swaps blocks according to their lengths and performs one final equal-length swap. The control detects omitting the final swap and an incorrect block location. The driver checks 1,124 boundaries and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `5f99df9a1c5c2ab53d0badfed45a61198d5099634df1de01f450d006937a17fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a53617d90610494354aaaab79e123d4741dc58cc4638367bfe980841c9b1ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76d954e3da92cd66ba1f80e49a7df46c1bd8b701631c2ab52821fcd5f7ed268d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93cdb4d95a423beb4859200e77767e95e2c86f34ac9b65c9ace89f805d454b57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad1b37c329256699a40c43e985a71601862eead7fb504e5be1bf8ef7a950eb13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f97b0e192eee64a187ec67655d76a72168d0c8eda1776c19553c37a3342508f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81bffcdcdaf82a2d42d26a7645a365608c44abec03ad9f5fb5c1204f45c3764b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a92e8da4380e5fe5f5d6a9a8c51ee8aa6311332a8375e175cfb174eea0d52241`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42a17f8fd2abb2a442514ab68df9c19978e739e09f5e08f472fbe3cf3b265ea4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0e648a4a9b8f1f0c5cae198f2f954b8854c23b69e575a5c2972be0551de5aef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2275231387a4bbbac78e3eceec343f770c4cf8ba0d67f4275ef5a57a68f4ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c75deacf0fbefaadc1750526d36d1c14d0aa5ded24b81abe77316574d2cb946c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c9b258e43c8524e12ee36f1743f6415c27ba21dc8279b9e70ee9f223e220897`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f913ed4d306a116b816e2078796c156c22be33c8cf95d774838b4cf2fa6dce03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b3aeb2fed8f1c42ab6390ebf86912fc31699e8f8bd2ae2b7a8fbcdf93abff12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6e2667617ac2f1e309e7ccdfd8629d213d9630fd426232bc41a1f18d092c3c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13d01915a8bf5eaecbdad53ee7a697ca1d55cb1187053a5de1741c63875f7a7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af50aed68776982279809d742f412c3606333f94a33ac9b5f2c834ea7274b3fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7459df92e5782d440d92672a73d573b90f0e45006d0291b8cb120dd8fd0a2d70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17e5bd608dd3916e7e02d5da7cb440519fb21822b4936ed3be72c6bfd3e9e6c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e3e124c0192d69b9529861610fd340b54f0f0baeaefb832082ddc98d439f22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f67eda6f7069fb82471bc6c0d01052b3fde347e4ee711981c8b8615e3004377e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c51066c05e9300cd07ec80b40987eaaa4bf73aa93626429dee04b25bb4ef6d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e456d1d25ed346faf2332dad6583384fd4605d9e823f0d3d6f8380b4834e4d74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd57737b5a113b05ee6a1377606bdcc9e421ed0215890eb372fbdbbbf5855c94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `252a3f4c74a960e898f30cec4edbdca06fefe1f897fd6b1b62726983d291b0bf`.

I reviewed evidence commit `e596c81` against the private Go 1.27.0 loops. The model starts with lengths `m-a` and `b-m`, swaps the same front or back block at each branch, and uses the same final swap at equal widths. With both blocks positive, each unequal step strictly decreases their sum while keeping both widths positive. No active block extends beyond the original range. The Lean fuel suffices on that domain. Both empty blocks cause a zero-count swap. The comparator variant passes its comparator through to the pinned swap helper, whose body never calls it.

I ran `go run ./difftest/slices/rotate-range` and reproduced 1,124 boundaries and 20,000 per seed 17, 2718, and 65537 on pinned native darwin/arm64 and compiled Lean. My separate `go run ./difftest/slices/rotate-range/review` passed seven literal fixtures per helper and rejected two block-swap mutations. Omitting the final swap leaves `[90,1,2,3,4,91,99]` in the equal-width witness where the required backing is `[90,3,4,1,2,91,99]`. Swapping against the start of a longer right block leaves `[90,1,2,3,4,5,91,99]` where the required result is `[90,2,3,4,5,1,91,99]`. The fixtures also cover longer left blocks, both-empty interior ranges, nil and nonnil empty slices, spare backing, and a panic-on-call comparator. [Independent control](../../../difftest/slices/rotate-range/review/main.go)

The evidence covers adjacent nonempty blocks and the both-empty case, with native comparisons instantiated at `int`. Exactly one empty block and invalid signed ranges are outside the claim. Lean proves a general both-empty result, comparator independence and equivalence of the wrappers, and a concrete unequal witness. The general block-order correspondence is checked by source inspection and sampled differential tests.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
