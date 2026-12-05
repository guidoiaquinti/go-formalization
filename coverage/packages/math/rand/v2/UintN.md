# Independent review of `math/rand/v2.UintN`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-bounded/check.go)

Evidence SHA-256: `5fa15d729ffc31d94ef109e7d8175f225345a52a0ccd2287eafde109e3e02eb0`

## Independent review, 2026-11-28

The Go package wrapper directly delegates to the native uint receiver method, preserving zero validation. Lean proves delegation and the native overlay runs the actual wrapper with a serial injected source, capturing exact results, panic and draw count. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish taking the first rejected draw, retrying an exact threshold, miscounting a source panic and drawing on a zero bound.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `01ed1f8cf341b0a339e37cbc79569901a0964b3793ac6c1fc121a9c935c8b739`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc115847c8763df571fd3e4ff0a4826faee236ce203ca01334363d1161f03375`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `826f30648d5ac69d742d30db9c0cf590fcf45c4a5d92fe5cab147a10120e343b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a326aa07caefcdbfdc27d309fa7bcdd857c7409e8e7462919be130e8985e23b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a4584f8c989c04b8179b249f42d276497a414bdceb5b2beb525a838b0f264d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dcf459144796a393e2cd78ab24b38a75155e2abad57c82af34ee9a2ad290309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0dffe44172c0ca4021a4a54db33868ac534b6c319eb3c28e25f795ffa315022`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `382374ac458ae7c051fde5857f53716102d7a16c3b719e162e6b01e433d24791`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0f72133024c1c3f1d7443210e7d9b2f8a7ed1ebb7a6697cb9c2eb7161cf8c89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `765c0d3006bbee7226be2e4367d161173c2488645fd99e6a7bac4936d1303d46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2975c0ebf57fae70cc21af3a3d25312c33d9e52bb3e17b8d2bc1c8411de3f2cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58f07bc63e2fd0dfd9c15c81c5cb5c6b12ce614e1b7fb1b44507395510828aeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6599c6a9dd29b8022dd11b009061ad918e2c0c54395bba8dd2efaaa649a66f11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebb6f749469a7f8a072edf2b7d2064e684cf2629521ec9f7a00c9da4940e989c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1b9867763f699a7815afa45c9dd00ef96fbadf5e5db4b38415799d97b6de10b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b5bf534b485c470b4d4a4098a56e40076d0c12b5d3d63e34562a7055653c537`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b76229124177d9d0144dca14851dd31daa4a46d7c151dcaf89e1d54420f4759`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7645502d7efb1793963a6f56bfbef4885c422f5bfc2a4802542a7d070a05ca8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7386d931cfbbae361bc30d6d4660a56eccaab97077dd42fb74cdfd9eda0a7c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19822097eb67537827708e7259edd2cf476c3d16b7e53e01842f0f97efb4382f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7504b4f8dc0bc9ca3ee4731f92ef7183a073eed0369fb3b04f114a2b373f86fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7575691addcea81d79a37a90fc884081f12c2399e68e5a091412c115dc03e9c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bede82b837656f2eed1ea1fb4d5ff1791994d2655f4c56133425c8c923613a45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38768004353f41ee1e3c2728b2f50222b2d99792509d74cdb7af7e555f22a9e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d84342868ba209cddba11877d52f8e692e5a71f185c161af57395e875dd29593`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a58605b6cc6fe1df6f4fce1f1bfca446335481298e2ef3830ec0f3e2777f7df`.

Uses the native unsigned width for reduction and rejects zero before drawing. The exact package-level Go entry ran against a temporary serial test source. All 61,536 author cases and eight independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../difftest/math/rand/v2/global-bounded/check.go)

The fixed controls reject skipping source rejection, rejecting a word exactly at threshold, failing to count the exhausting draw, and allowing invalid zero to reach the source. The test overlay restores the original source on exit. This review covers the delegated behavior on native 64-bit Go with deterministic callbacks. Runtime generator output is outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
