# Independent review of `math/rand/v2.ChaCha8.Seed`

**Verdict: FAITHFUL**

Reviewed author commit `56f4df4` against pinned Go 1.27.0 `src/math/rand/v2/chacha8.go:31–35`. Seed replaces the generated state, resets the stream position and clears the read buffer. The control resets mixed streams with pending bytes to the published test seed, also from a zero-valued receiver.

Eighteen pinned Go and Lean fixtures passed. The control checks both Uint64 and Read against the SHA-256 transcript published in Go's pinned `math/rand/v2/chacha8_test.go`, then exercises mixed calls and refill boundaries. Retaining the old pending bytes changed eight fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/math/rand/v2/chacha-stream/review` from the repository root.

Author evidence passed 1,800 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Nonnil receivers, with differential replay on seeded reachable states and a native zero-value reset probe. Concurrency and resource allocation failure are outside scope.
## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/ChaChaStream.lean) · [Comparison](../../../../../difftest/math/rand/v2/chacha-stream/check.go)

Evidence SHA-256: `52dcc7e0aa744f12b81e4da001ca5f9a696f7c0a97daa77db8a2671d65feb25a`

## Independent review, 2026-11-28

Go reinitializes the state and clears its pending-byte count and buffer. Lean proves equivalence to fresh construction. The control observes both fresh state and the subsequent first word, including a reset from a zero-value receiver. Retaining the old state fails all 18 cases. The comparison covers 1,800 stream boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `1fbf453cd86f6660fbe7e124f3e3bbb32942942e781e9d6dce761f51173e047f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05fa6c218737ffa350b596ef4fbd4d071995a26d477e8c4b0e2ad7254a291db3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b60150b0ab8a274ea5d883645ca8e55b7a071a4a0e4801496fda3d7473bc6cd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2006c85af734975b973f38cdc261639d2446a4fbd2f902fae4cdb040c9888f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c00b550585d6e7ee4f83b9c7be1ecc6938c044ecaa57bc56166c8b99760e9e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5edbf63cd05df4d0be3906c9d06d927fbe51bb6b08f252aa1941d6a8caf98c0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb4e96fac37df25ab99be0d77bf12a84b5595577e787202315f4c333cbfda0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2096d08d6fadbc6ac2a50eb08e9206b43d097821d73991fec79a8acdf128d37d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1e21272cbe579f64ce37bcaacf5fa4f688476b6ad38d8d38ae77b3fbff97442`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06accfe4e84d616d23df1d3e7b6f5bd1e36d9634521f8e3a52683eec07c6d2f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f899d52a3886dc29e3787f2299ee054cff701535fe2e5b791b988652b16d415`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2100b21346b9280f871e4c2376f1d4af58b2921fcee84e2c7acddbcc8d2eb89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d31f4e31d2996a963e650ae8e27edc087878a797106cff535b4e6fd6de3b2e9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95ef38218c7ae4be00a783a3c740022e2d231ce4329b8d8b17230f31a159d973`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07e3b2e02eb6b5926ab9e7f0a0cc2925cf4b6737d6c438500d8da07aeeb5f22b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eca5739d628dba28261259b8707a48a2e1e2631bddb3aed6d020aa887085accb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5564ea0b7b3ddb8c5562baaea802be984e8bed471b9884dcb790298219cb56f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8035b75afd6e057a3c94d540092cde5980c0ac013fe1836d9afa054dcf39d49e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5bc71d181460285b811022f51716658fef1532fbddc436c152ae483e5520999`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e28a3bef86900d95e8d5be10fb072edf20a389f3f4cfe4d3f0178a5a50978b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d842e14754b38ae3956a4dc6008f7513caccb4fdc91eff6eb30b822cae711887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbf2ac377d1efe413170907a05cff673710ee55f283e78bee8c9820469e1e492`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29fe0f2a31d532374c69276dc9d100013d1ef3f374298218a398f70d076f6b8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5380f3d1d7806210213b3e0bb0c965ed50de4d558082188771a16f1aaa47755a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bcec6c26351323a1d9445bc461fb69374714855fb1f30c0bf5006e7b07dad59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff850b7d183df7c5e65d8fd21eb7aa962ccc47f103ba9add08c5e3e83706f811`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
