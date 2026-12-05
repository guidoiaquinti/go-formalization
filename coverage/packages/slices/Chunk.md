# Independent review of `slices.Chunk`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Chunk.lean) · [Comparison](../../../difftest/slices/chunk/check.go)

Evidence SHA-256: `fbb21d76d76a2b32cf7e990f5fa528dcd1135ef25358e716cbbbb07240e47d32`

## Independent review, 2026-11-28

The source checks size at construction and clips capacity on each backing alias. Both the native and Lean controls observe false-return stop, restart and a write visible on replay. The control rejects copying a chunk and hiding that write. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `1ab244a8143a0f8cc184b61c8ff5aeb8e074c50d5782162b45b071303eb66139`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37833cf6ffbbc338fb3382c4ad4f05a43b1896c05f2cd644db5a6a9c798e6614`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc0c34a9ad983f7a7cf52d8a92c37ad480ffaf628760d7ddb205cf089939c986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86971cb299eb0b2ad2c58ff65b9326faae13c57f8482c6f291137bfccc63e09e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47f90e5bf2617a3c475c44c7113829df2f72d9096c110e50df277f65ac3df280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ee31d38260a4f6486605a2bda8b7575bf16592cf86cd0cbb14270150115db6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37952c8e13dae02c3ff0916cfd4c5c8e51e6d29be237479dc882f103b32643fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07c6e52524acc9832926f45e054d474e348b1e55b7fa27f3739736c85912975e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51187dfbe4cbc2a330b198a5701a31aa9ff5143168c59715b3d2901fb5835555`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4603da39d0465731daf93b14747cdf433573c109e5a116b542f2960c9b5c550c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05bf946cb25865e9e1d726a8a11ad5526a504adea555479638f9557011f6c79c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7922000b800c05f3811e6657604f314637a04640dcbe29de4b2a1900e0d59c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2767b24be2e93a3fe822e2d8c0b66ce884562025cabd9bcd7319a583cc8a0359`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf2a5572111ea99bbf7e140e1f9dc30bacb101c76b7ee086eb515b2f6cbdb78f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29f6b5ac8f936e954f6d15f2b59986548b9ba3016a980a348660e13c02f84d13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9dc0c258e03468ef7842eeccf080f80f9ff1d90c2f5446638e0cc27dd71732c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee673087751e3253f809100feda2e83f15087780bb83c40003ba0be777772054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c0215312035720bb5ddf4f932f46bd39d748bc9847aff76c16b0d8ecf879036`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c2ae759c3682a6cf4457b8b6c9b8bb9a058a52c42f228b75ec0899a34fb5fe2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3050d604a81c46b0c1e73ff0c70b8e8b241d2095a87d63aae18faf3f30cb2d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b155bac8ba6c31f1889688e1acc01313070d7b3bea0f5340398c0907732d3b29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e23aabb52d0a701958cce2ce122d7bd2c313e9c081d1e1c9e8c23107bd7bdf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f8db69a7401677b1f7108c7c638aebeb022ed11cb2a10c1add68973d79f57a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e8cd4c7135c422cb9a66d88aea510b5b1a32ed208ff90e199ccf774a55732ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cde62872868ad502f9026c3337721bfe60cea4523f09ee1f5e50ef6d766a316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eee4ed1396b3914dc383c65c903bb825b69314c7cb25fbf9fae9363f613c9cbe`.

I checked evidence commit `68ee474` against Go 1.27.0. The size guard runs before returning the closure. Each invocation starts at zero, clips each yielded view to its remaining length and stops when the callback returns false. The model snapshots the contents passed to the callback, applies the modeled write to the shared backing, and starts the second invocation from that updated backing.

I ran `go run ./difftest/slices/chunk` and reproduced 5,402 boundaries and 20,000 cases each at seeds 17, 2718 and 65537. The independent `go run ./difftest/slices/final-trio/review` checked three literal Lean rows and matching pinned Go observations. Writing 44 through the first chunk and stopping must produce a restarted first chunk of [44,6]. A mutation that resumes from the second chunk loses this observation. Native address and append checks distinguish the original element alias from new append storage, and verify the untouched next cell and spare storage. The scope covers finite sequential callbacks and the registered first-cell mutation. [Independent control](../../../difftest/slices/final-trio/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
