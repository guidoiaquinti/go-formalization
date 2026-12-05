# Independent review of `math/rand/v2.ChaCha8.MarshalBinary`

**Verdict: FAITHFUL**

Reviewed author commit `56f4df4` against pinned Go 1.27.0 `src/math/rand/v2/chacha8.go:112–115 and internal/chacha8rand/chacha8.go:133–143`. The payload records the current seed and big-endian draw position, with a length-prefixed pending buffer when present. The fixtures decode both fresh and mixed-call states independently.

Eighteen pinned Go and Lean fixtures passed. The control checks both Uint64 and Read against the SHA-256 transcript published in Go's pinned `math/rand/v2/chacha8_test.go`, then exercises mixed calls and refill boundaries. Writing the draw position little-endian changed all eighteen fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/math/rand/v2/chacha-stream/review` from the repository root.

Author evidence passed 1,800 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Nonnil receivers initialized by NewChaCha8 or Seed and reached by sequential Read and Uint64 calls. A zero-value receiver before explicit initialization, states restored by UnmarshalBinary, allocation capacities after growth, and concurrency are outside scope.
## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/ChaChaStream.lean) · [Comparison](../../../../../difftest/math/rand/v2/chacha-stream/check.go)

Evidence SHA-256: `4a4f69a9f5c47ad15e996715b1e65f7f7a1d03368c91a5349069fd935a90afec`

## Independent review, 2026-11-28

Go delegates to append with a fresh buffer. Lean emits the same conditional read-buffer header and pending bytes before the state payload, with a theorem for the unbuffered case. Omitting pending bytes fails eight controls. The comparison covers 1,800 stream boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `a0a2b33797f0381350653b177f62d23cc3e0000fc12510622ccb18a34ab52016`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c30ceef14389032e84ad085d28e236d0aa59f8e70a88c98ac4737b3496ec4e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00d04f671243c2577dc61a3c075fd7c5d187adc67bfd1b07b7bc93ec46148ee0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3273391bba792655975935408fd02e029a9f39ce56caa6f985121425992d6c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e74d703999afcf84e54017cb205c0c6710488e0821e9ef599afbb85c61da318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a52e05ac4bf20096e4b965fe854f9fb371b3a69f9e61e0fce2831d342e72be4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf6575b5f4daeb0d952b10340c49f10b11895ca101e451d78c0b070dc08ec466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f6fe1b1b92652a81647fcfbed92cc8deeb9341de3a21f1359025fc1404083b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65de79730d82d393226612dae4a2d168d1a9e6f2bc74375f7a74bb506fe91531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a411b67cdab3ae498da0b15ad814abbe4e5429950125bac9ec9fd2d439d70be1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b09f1edc0b76ec99071344fbc7f05f08799b224308bcc3149c13c9608840354`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3184ca579eab006d21749a6d7ef4173cabbb2c0713b44d4fd85ecaaafffad2b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2370e203224f79634ee636ecab2c26f6e8b52680d2293556142b37045efc8df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ab1d789a04a1b510649196019af7a48322844487301d4d6b26e59364272b633`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b788db4cd7e957258994be4ce4328961daab4fdcb003f63dce4508258f6f929`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07c475328b131a95adfb4d2fc40212437f2f8cdb1406e8dbdd1f791fc64b0256`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e130bfdeb149139d6cb62d8b1d049855a2960f1f782b7117a4c167175bff978c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2841deb4204b1d163cd1a8f79d32dd47fb5a1ed0865590d86fc177c81b1b7f6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f936abc83277fda44bf04b0ae5fa4a6d881d3a4e3796f82099cc147accee5ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2983dbdd0aa993430eb11e4eb233eee846bb2c432022ec238dbead6c184f57f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78a9f9a1d8e6f074047c3af5bb33834ea29fae1c5b5c8a6a8eefff7854f3fc22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66d6183184ce20f2f83c4a8abcea2df58e7d34e8df4b8ee044b4333d962987b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cc08560e92105420d4bbfc370aca9a5d388b6a68c8c7b81ebd5394b7845193d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47a5b223d641f51013bb87d26aa1a22193299b3e46ed610b15e55b3fd344ce45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `489c2c40102ba815d95b13b052d713ee1f8f7a0973f17998343bbc7bbc92bfe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4f9c463b4872cfd4f97bba04bc07c0224d8be2efa2f9cfb48dcf0f04b79db2e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
