# Independent review of `math/rand/v2.IntN`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-bounded/check.go)

Evidence SHA-256: `699e23e4c93165c5818a8aba7da2fd97b9df23166aef9474222b1b87387b151c`

## Independent review, 2026-11-28

The Go package wrapper directly delegates to the native int receiver method, preserving its signed-width validation. Lean proves delegation and the native overlay runs the actual wrapper with a serial injected source, capturing exact results, panic and draw count. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish taking the first rejected draw, retrying an exact threshold, miscounting a source panic and drawing on a zero bound.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `b52429eddd93ebde455d84ce0da7b899564034a711f5d6410543b26e7820677f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3184589c83553041b38ced4104c874732ad66bb76bf858a911bca83f9f0cbb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73919c4e882c55edfb0d98f8c7590b57bb3e884fbf60e374b5d3d959378d5d29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bce3a547b43c49793f67d63af97ec6487555bd3847499debd410c3e66710aa86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ecd6ee135e0e1b582d3ea4c1f9b6e4f15666ad272d8488ab85007160c219973`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cb3f99d364b0d0dac1bf18f8a9744654579f998c241183f0eda7ad50fe83816`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b22090f3a128ae19ed859ac40654e57f3163df86a799df355581ae98003cbd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78422be9d9b315b9fc1002593a0d9348e47e170fac8033d187a4fe7972aae5e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5c31263157b2ef11b1fe386422bba320fda13e053f2b25ae1da80d49532c677`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24543c65b489279e57f20e483b127abefe9a8aa376dfcfc8711ad1f006491840`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fd1927faac8474259d837757f556bf052aae1ec2409efeef28534993dde6d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a0f9210a1f0a5486325ebc68269ecb812b30a6a54e36bf228964492c39bcabd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97553088fbed404055e9d4c720cafd77f8834484d188f3ecc35c25ac79da7065`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b319b1d95e236a758cbe629eaff3ed9df27799da7999bdb9bf604ae4a07fc619`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3574415d6fc3a2bd5883ef81c8837570e4c27ee2272ddb94a9ab12db8d5663b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ed8d99071f32e295a0337894c7264a4850e875cdd829037366da69960c79429`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dc268078268bd55cb74a307f5778114ba8ff1cec2a1d7145626db91e2dc9609`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff76608a614748e1013804f19e9a48f238983a74e6edc1caa81d6507c05892e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `875391d5a66e7c692047ff82e09adb5720e945f71b79fb61b34dcfdc8c1ea121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ab0e0221731853bf2f42c6219176574fc77eb45249dbd4f5bd8dc514311db24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beced818e21ce17116e9c8b2ec1c6fcea7da5a71f37871365f785721109e99eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `174d8493c4dc90bd2a18eb973f95137709bdf89514be694481686ca0643f62ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e40355c6751106b41970e23d67c2d288ee9bad70ce3b677a6728bbaa1d1cb4f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bda586cefa83195e6f8892ef142b04f32323630494d530f1a2e23012587a44a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `629ea666b641ca75a07bad766f0755061610d2428c59772b2064a925fc7bf544`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e385d537d00a70259f23a5b1e87c08fd6efde39aacee3b56c9b461f790a01621`.

Uses the native signed width for preflight and makes no draw for zero or negative bounds. The exact package-level Go entry ran against a temporary serial test source. All 61,536 author cases and eight independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../difftest/math/rand/v2/global-bounded/check.go)

The fixed controls reject skipping source rejection, rejecting a word exactly at threshold, failing to count the exhausting draw, and allowing invalid zero to reach the source. The test overlay restores the original source on exit. This review covers the delegated behavior on native 64-bit Go with deterministic callbacks. Runtime generator output is outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
