# Independent review of `internal/strconv.AppendBool`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Strconv/Bool.lean) · [Comparison](../../../../difftest/internal/strconv/bool/check.go)

Evidence SHA-256: `d121d0d13b0d6dfc6a1c4641a240e067dabf7debad758baf06e468e0960453b1`

Independent revalidation confirmed the general theorem against the pinned source. All 64,416 profiles and the registered reviewer control passed. Lean rejected a corresponding mutation of each model.

## Independent review, 2026-11-28

The control checks original prefix and exact spelling after append. The internal check also sees spare writes and reuse, including allocation only when the capacity falls short. The differential compared 4,416 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or the two formatting spellings. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `023e08f0266d5ae02a624866ca900a91c2a2e9ae41d4cd12d74cbd83ac3f4eca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `841528216d07b614c22eed18f0006f0db0ff8cd192f45418488d36f001ccb46e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `319be28a46be46454dc346afab12469fdf1c4c298d399246e947904919449446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ff82d587e3161b01c57e9cda5a5307a81f91507489e8b41efcecb55958ae2ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3c745fed486ccb74e31461daaf65961a45fc3ad5eeb6f83ec7f670a8145bd5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1e97465ea5a82a7e77cb50d669ffd966e11f475b6b47266dfe9a3a2b1dd1703`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07cdca7f7b1464b6fcafd12534554017de033eac482d1bc12d994fe0727e266c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de15be804337a0a0434f0dd258ac94e04b9cbbe79738e13db5797463d39262d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e85018916d987bc97f1d880d944994e428b961503e0d84f2f5a426a16603d6ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f77dac11820f93f932a2036f3af1a21bbc5ebde8455a98de916c5e6bdaee657a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa9e09defa78ec5fc1c5553d439e6392fc18d067d723f51c1f2ceeb5e23f0cb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da378ba0c5c27a162fc8eccf3cd4e2c6f6c51a598f254ce860742dbb01140f58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `561200eba1a793528cdf3f5848a1f5f13c470026a2853b88679cfd51a94d4088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f255138087de1e79a4eb890a90ac14ec4e653eb5fd1ec23407bfb9c30da9b59a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b0da37a02fe23e2e668275a36f86dac9524d4429a80b994c60b9754f2997870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c55adfd832134e688e58411d382b2983dd2e4cc37f4eec523d5f12bf70c9a29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75028debeb333c0414ba508d9115f9a8f57b25c3bf5a45cc8c48e927f2cd9bce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3503f47e8f6fa1670edad3a9231b44f6a6dace3295a207a6cf8691a8f98653b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff39264d05d2dfffddcd18289032c0d69841439888ec1230a9abdd3cadb0d06a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d383034ac70d8ff819282e0d6cf98d9d6a40dfd1470e3dee5220d3c577dc21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9e1c89c7a1025ef43f98222133bcb7a9adc1f7a56ee9612513d8bc21786b32d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c94b0dd1ac211cd5dd8a59155991528e8c94e75a49d5577c88eef5843366778f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bccffc495559cc1375db8a98cd22e87aee8aef554082b400cbca238de66d7e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `433523261dc42c03f487f58baa7cf715740df82bf1f030d0422b1c0daa429dac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d74dda3991e38664bdeda8637fd9a3b509f2b1be88d8c98cead321b4e59e1924`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `866bc8cb0e3b5c778be2bd57b2187be1ed79f6558e3b0cd50a68abdb311b7e81`.

I checked evidence commit `cf525f3` against Go 1.27.0 `src/internal/strconv/atob.go` and `src/internal/strconv/atoi.go`. Pinned Go appends the complete ASCII word as one operation. The fixtures distinguish exact-fit reuse, preservation of spare capacity bytes and detaching on growth without touching the original backing.

Pinned Go and Lean agreed on 4,416 fixed cases and 20,000 samples per seed using 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/internal/strconv/bool`. Five independent literal fixtures passed with `go run ./difftest/internal/strconv/bool/review` and detected ten wrong observations across the group. The scoped kernel audit passed. Scope covers arbitrary raw parse strings, both Boolean values, legal destination geometry and signed native error tags. Allocator-selected capacity after growth is outside scope. [Independent control](../../../../difftest/internal/strconv/bool/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
