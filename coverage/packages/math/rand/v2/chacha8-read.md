# Independent review of `math/rand/v2.ChaCha8.Read`

**Verdict: FAITHFUL**

Reviewed author commit `56f4df4` against pinned Go 1.27.0 `src/math/rand/v2/chacha8.go:54–71`. Read drains pending bytes first, uses little-endian output, and saves the unused suffix of a partial word. Native Go returns the requested length and nil for every reviewed call.

Eighteen pinned Go and Lean fixtures passed. The control checks both Uint64 and Read against the SHA-256 transcript published in Go's pinned `math/rand/v2/chacha8_test.go`, then exercises mixed calls and refill boundaries. Ignoring pending bytes changed sixteen fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/math/rand/v2/chacha-stream/review` from the repository root.

Author evidence passed 1,800 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Nonnil receivers initialized by NewChaCha8 or Seed and reached by sequential Read and Uint64 calls. A zero-value receiver before explicit initialization, states restored by UnmarshalBinary, allocation capacities after growth, and concurrency are outside scope.
## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/ChaChaStream.lean) · [Comparison](../../../../../difftest/math/rand/v2/chacha-stream/check.go)

Evidence SHA-256: `b754dc998a9e71e32ccedb41ce21ee3e759e5ac5d3ce414609c48db18e9289f9`

## Independent review, 2026-11-28

Go consumes pending bytes before drawing more words, emits full words little-endian, and saves the suffix of the final partial word. Lean follows those branches and proves zero length returns no bytes. Reversing the byte order per word fails the fixed Read transcript. The comparison covers 1,800 stream boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `fb154141ea9878ed11c156ef104fb29a16b5509634fa4e210fae50a1ee31147f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b35df8c699b687daeb8a867491bc08bd41673fd2a7b5fb44d0cf776b891f4db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76ed31b096b5aebb68ccca7d32e209620ac94ba4f401ea45333f68f2c0458b64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3d6edf26243df2f858b64081e4c9f52e18099a600e934a784a90c34343b875d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `669187d80ee9fd9a76f89c55b946478b0e8f7c67bb7b7be0ec436f43827f2a3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04cf4552341d2f559fb4b3119945cf045178e29dbe58631bec8d86515fb3c47a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2b853e890d4515f3242aaa2f9bc3e0b1b055aef1aa4a81b8e567ff55be0a90d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21e64561c7a50f532c21862c4200785cda7168062d2a348fa5b25a1d5cf9d981`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56e9a4950e2c454e85cc916368f308744b426b0b8aab5888b6d21a8732b56caf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69417477da38bfb9e9f5f12ab72062f692da948d88fb6c8e016a4fca29cc7062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e07d8f6fc3ebb6c8d785a97253e4f016cdd31d29d25b4a27883376cbaee142e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d513044c75d3ca558b184f62d30ff12c4ef82d25afcc606fd2e7284016d9eb8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b8e34aa41f1e26597ea69b6d56962a12135a9a38637ba11cba20bbc007c9a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aab7b693d66a5f0352bf627dbb9f4450a7219ae281f52f72658cfc0ba771d89b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4190f734668997a4df33efed0672772eb5bb584b6c3c60c967803ca0943a0fbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ee49167374dd61958be2e2dd91cc99d9ef9b356f7804b5c0b378de7e9479092`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `288996f005f5b7f8fd4760caa43ea678a739b738108805593e5cd367f55b2df0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `658c9fb4d1328d9e26b4cdc2b4f820117ac620f908d681145692f68af3bcb66c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `112df1970b0742ea9aa71a17690777f0bab1fa67414bfb8271477f16b457478e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a05b1c463626ab8b934e3fd8b9a45489cc72eeb898bb201d18ac5a41c71e64f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c1d651e7466257b738c48d1f6e24e5ee28a644803b1ce945ffc8b114c8963f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c771203b66614220a6ddcac0935d8b6df55153ecb99c6bcaf324fa66d9dbdec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47724d3ed2fc670b28aebd55bce56f3091e2d04caa0701a33e94c6861a54537b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `153840ada9eb1889d520c9fb5844988aabd1f1788c45799bbf426134010ffdec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5776980a23b81f51299b6dd404d399243d396cebd65cbd21361fd0cbc1d215f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e82d056ed4142888335e04513375e2708ec6646e75635bc6d72928dac71ff4c0`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
