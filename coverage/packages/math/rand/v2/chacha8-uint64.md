# Independent review of `math/rand/v2.ChaCha8.Uint64`

**Verdict: FAITHFUL**

Reviewed author commit `56f4df4` against pinned Go 1.27.0 `src/math/rand/v2/chacha8.go:38–46 and internal/chacha8rand/chacha8.go:49–97`. The scalar model preserves the output word interleaving, four-block transition, and reseed after 124 emitted words. Uint64 advances the generated word index while retaining pending Read bytes.

Eighteen pinned Go and Lean fixtures passed. The control checks both Uint64 and Read against the SHA-256 transcript published in Go's pinned `math/rand/v2/chacha8_test.go`, then exercises mixed calls and refill boundaries. Clearing pending bytes changed sixteen fixtures. Emitting the four reserved reseed words changed six. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/math/rand/v2/chacha-stream/review` from the repository root.

Author evidence passed 1,800 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Nonnil receivers initialized by NewChaCha8 or Seed and reached by sequential Read and Uint64 calls. A zero-value receiver before explicit initialization, states restored by UnmarshalBinary, allocation capacities after growth, and concurrency are outside scope.
## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/ChaChaStream.lean) · [Comparison](../../../../../difftest/math/rand/v2/chacha-stream/check.go)

Evidence SHA-256: `badc6d4fdb4a0fdb3b2a8190836b8db8c0e7278ab3b8f4f63db723b52422e877`

## Independent review, 2026-11-28

Go returns the next word and refills its internal state as necessary without consuming pending Read bytes. Lean models the same progression and proves pending-byte preservation. The fixed transcript checks the native output, and byte-swapping each selected control word fails all 18 cases. The comparison covers 1,800 stream boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `c97f1ee96cd6863d27d44f0d30511fb64cc444d135034ef1c7a9ce80d0cc1812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d312bbefe0dca401be696f3d82f93ec623af3f2c4457fcd4c25574ba5e44047`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1a60cce9f632a278fd43e97c19e129e0bb67dd2db5c98b3f4f36fff09c4b882`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3356cb494037baaccac07faa5837fe1834650d690895657e84471bc12f38bbe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e4920621ee80d82d0271194b39e7a3d69cf552b82565231936ca68c883d4ad0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72a6c36776e3e0e419d56d3a60242e8488ef268f19618a367a780aaf9ca83405`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbcbff8d3c12dc1dd5f71d7982c3d762db61a1328bee10775733a944074ad4e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca1eea3472f6d3325d774d8cddd894202b12db8e1306a28113714fef412843be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a11bb168ae339a4cb49d1e534eb2f4fa2ddd4f858d146fd23edebb9e0a23123`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d98dc6ac862aaeb5f7eb12f7b7a99abbea41a6a241b317a358b49a6b45f8fb64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90ff37c1fcef5d9dad06feee0f7288dc61e7563cb6c4181c92e2b2a8c7c95e8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc374fcc47c3c9f0d6876a91543528c508d38af17b4220383f835e3cdd15569a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bdd63587e04e80e9d239b1b13989798fdd0df5df7510677ff9f188ed201a8a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c5d0d368700e17fdf5926197dd607ba4adf16e50aaae729f73dd67143caf11a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e319538f5aaa000453a225d6d0b3837b486589c5d5c9796c4d020765ce94dea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f1e7d0f7f1a93cfd10da6324adb9fe2e15dcffcbade67366c2e3eed2be53ace`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7690275dafd99ee22deef16eb9f0bfd306bb879f5cba360fcab9c8d0fecf62be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fe2f9360f75b2cc2d7a620a437138f1e83105e0d6c9967b37096a65b8f364e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca420c44b1fec7c4975d52ee73c1d1416bec72ed9cc378e491ea122181ad2ccf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04d3a61a64b5dd90629aa93ae5150bb84bc93705bfec7d9214581fbcb19d2856`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d77799b4a0c5ee722553fcc18cd7690ef3ade4dfd6df31949c6d86c5afff78b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffa7c9efd8fdb1b36cfbc272b2ba55d8adf4aa4be7f20d7879f860c38cb3ca47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20a7d30ec8c4e4b12410ff21e2c32cd389ca813d162bd43ed7345a1115822449`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34ead5b301dff5ecf6e1acefbccb3d3e2c0a6828668fa6ac85a0f0980810e0eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a12b664dab4f769a3ec24dfe4011107caafe1a2879006d9eb4cb22d09d0ca6fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f4ebb08e10a34367a8d610e8b031b7d0458395578960f09f5f5cbc11b8b9306`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
