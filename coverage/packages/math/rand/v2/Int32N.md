# Independent review of `math/rand/v2.Int32N`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-bounded/check.go)

Evidence SHA-256: `c8af1d5d0df50c86094af2641c073ee08b059413fd818ae3b79fd67b00b3dec8`

## Independent review, 2026-11-28

The Go package wrapper directly delegates to the int32 receiver method, with the same nonpositive-bound panic. Lean proves delegation and the native overlay runs the actual wrapper with a serial injected source, capturing exact results, panic and draw count. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish taking the first rejected draw, retrying an exact threshold, miscounting a source panic and drawing on a zero bound.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `3b2cfad3c0e9c58adb818cddac16ad6432ef50068691107a29fe79a93eadd5be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `918e2a3aee929c624de47d213f18fdaf4d65a7bbc5139e5f668b41d95a92f7ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbe1a00cf89fad974c9f9835cbd160c3f9049013d22d61589f0fd8d69f41cbc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da877f9359b3c7227a9966cfddfa69f899f71faf9512f0c739b6d408fd896002`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7a202b5a4a2b8c291161605129655239309f4e018b978a3c09459034312753a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e73aed09f92002ee61a7f6bb5600730a54b934ba36f78d3aa239a361d3ff14fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ef128b1f82bb599fab13f231b09239b655c6ba7759b07dc9be53bd576d33f90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0b95d3c59ce6060388ac05cb8063f50e7fe2b8e4e6fbb29078de1266b4262b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16d8285d5e373ac1fd36417e81959b4946af52467fe1298e1e4566fdbffe7a13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `877abc82caf1b9b7de0d829448cbd4bd3f49b522101db5a9cbb5c8e6acbd165e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8a35c8b1958abeedbd97ef816442aa4d7884326a47d363487d2de1b476d080a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b07dfeafdc381c5b8a04128ee23cdcab1e51a08811948e6ea06317d2d9b92dd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7578f022400ec89be5a61befaf1e3fbf994ed1f869fb211ff79965e73f9b1814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc4043e1f38317aa463c12ae9aec1bc4aa7a115e7c18a20e9d12da2d522118ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cbe548019ece61d0bc61607f1cf190618dd8d049f7e0811b0c6a8b6d8877783`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8797fd9bfc57451c3ffff9aa88431e5f73f3ec684855b8984788777a1850f4cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e00ebaa302d083cb85946152ffef8c41a0b5f9d1a2b42d3d8f3ea3d4e23deb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cacea46c2b64b993789196100c2342c11180d009fa43dcb80890950d9e4e4cd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a00dc6481cbc637025f1ef1879e0c3366daea0439e8ef076adf9e870468f7257`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4337f93aff51e187faac27f0e7962799a43169566b0486fc840d5985632a1069`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92c407ad16b3692ab80d2ae903533a2f6d2fd864ff7c032590b07ae199a2cbb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fbc7797aaff1a6d08c59de2da10c37bfcea6d4a3a4fb1226a65e9507d9df6f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7683a7d9c688db436fb86ae0baa7bc4f5638fc888730d8ac68bc455d6f17d16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `482e1abcfa74df47582380afc0ab3f9d7eabbf6536befd1823ae7a32a358529f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00410f3b909752095f519ea3aef0526ada805f7b1ef2c4ef4733697a8ab926c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf194e909f8f7c45fde4dc516ef7c568d85361b0cca3d581907b992156266dc7`.

Rejects a negative signed 32-bit bound after native conversion and before drawing. The exact package-level Go entry ran against a temporary serial test source. All 61,536 author cases and eight independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../difftest/math/rand/v2/global-bounded/check.go)

The fixed controls reject skipping source rejection, rejecting a word exactly at threshold, failing to count the exhausting draw, and allowing invalid zero to reach the source. The test overlay restores the original source on exit. This review covers the delegated behavior on native 64-bit Go with deterministic callbacks. Runtime generator output is outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
