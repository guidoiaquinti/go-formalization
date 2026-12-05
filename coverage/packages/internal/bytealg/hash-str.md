# Independent review of `internal/bytealg.hashStr`

**Verdict: HOLLOW**

The registered theorems establish the empty input pair and one collision. A general theorem must establish both the polynomial coefficient sum modulo 2^32 and the wrapped prime-to-length power for every input. An implementation that changes the exponent calculation away from the empty input and the collision pair can leave both registered statements intact.

The registered comparison and reviewer control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict records a theorem-coverage gap in the current evidence.

Evidence SHA-256: `976b1b19798547c203c10252dba790b3358a4f755bcd2416f3421e63f00132f9`

## Previous review history

Previous verdict was FAITHFUL.

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/RabinKarp.lean) · [Comparison](../../../../difftest/internal/bytealg/rabin-karp/check.go)

Previous evidence digest `a4edcd8ef729c94018686026d5ede7a4fc109a1909add9b882d0602507bc3d74`.

## Independent review, 2026-11-28

The pinned Go source folds left by multiplying the running uint32 value by the constant base and adding each byte. It computes the wrapped power by squaring and multiplying on set exponent bits. Lean preserves both operations and proves the empty pair and collision witness. The big-integer oracle checks values modulo 2^32 for both actual Go instantiations on 597 boundaries and 60,000 samples. Reversing the fold or using a one-short power fails six or eight controls.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `5bf0624d52e335b6a34a294fa9b0fe953cd16c4864ffdbaaddd29a4c8c3b9074`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67594a0a9d3dc9655baed9bd8f9a58ac94dc6b1ddff12425a97b9e8dc8556fd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2874410f2bc9e128b460293c174fd4661e69408fc3c8a7a7a3903ef39a934d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e2b5df6ba1a3b72ab1628a182f7d5e4019df06d7396c6a62fbc062b20dd3e68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bde0eb06ccf74c9829010b843766ac83e354f86ebd62895e3c618df2e6ebb806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a0eb07ec4cef7411610a007940024469c4e837baa6199e4c6ac4fb8f7dbe42e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aa4321796ba952f195fb97d1e4fdbb3bc6b9dac0ef1167a67c880084cc5971a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d886fbf27f6305962b45add33293dcb96b13b0d59f315a0004c73cbee11b48b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d7dd7b75cb20c103de418566c56e5a158ae4f3b987f188cbb4a337c0f2217d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `692f0d2fa6a102062e1552dd6b356eb5e7289239f4ac1e4c3f5acf18823c781c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22ab2d157a67149bb63770cf66fcdcb4cc29b6239dc93c168c7086aa7084514b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d620ab96ec48346e4ade842fafd01628a21ea5e8c53758dc94bf4783813887e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a0cdf0ad079423ddc9bb5a62f90b80e4ee4f169969d0ca89199e62bc0437f34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7500e326d25ced16b035583dbfb2309e25a1d4ec9226b1aa43016b26c2d3c3ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bf9c6c0dbd08be74f51c217f3ba57d0ba853045fb927859fe2dfc893062ff24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `502f116374b8132dc46512134a8b9425bdc2e5d36b51e0b63cc0077dbc58721b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d72bdc2fa632ee27a54f924663d1c3df92823b32bd3a8df39d3a150c6c6cd048`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e799ff83e412afe0d5ca3a07c1c37259a9bfe091f84679ed20778a46209643a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c462998fca182f05d38436eeb2f91310da741035e9683e80a215c790e9fd1f27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06fcc6c39666e90944600c48bbc5e2afc6fc0312698008205ff1c7b3e21416f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `456160adb1da9b68dcf9c96c92186eaafcf1530564702d47c8e4af3536ea877b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `219e267f8827b224a22d632ae38fd3dc3931bb2686315b774bafee389751fcf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acc0313a6fe7d46ff2569dffa890c53e1c68cda1338688689f4f89f114843b3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd5090c5003bfdd2555a4aa256bc9ab209303894dde51875401e865428951fea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc5f0434b0a4cb83480b7ea370e2b795972b9f01657fae9187365c422f801d3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65723cf94d203ab9f3e8628dc0ef36be7f4fbcf9402780d67b481304075799d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13cb47081a25699531f8a79f87d56440e498a51aee12b2e59946cc47bfbf2139`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0a71903fd0dc1ffeebc8f6facc6f1dc4ba0e2d1705ef8543d70998965c9843b`.

Reviewed 1816c15 against Go 1.27.0. The forward hash multiplies by the pinned prime then adds each raw byte, wrapping at 32 bits. The square-and-multiply loop gives the same wrapped power.

The shared independent control checks ten pinned native and Lean cases, computes hash coefficients at arbitrary precision, and reduces the results modulo 2^32. It exercises differing first and last hits, overlapping matches, an empty separator, longer-separator bounds panic, malformed raw bytes, and both hash-collision directions. Rolling past a collision to a genuine match distinguishes byte confirmation from accepting hash equality alone.

The complete independent replay passed 597 boundaries and 60,000 samples using seeds 17, 2718 and 65537, through both native generic instantiations. The claim covers exact arithmetic and raw byte outcomes, including the bounds panic class. Timing and exact panic wording are outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/internal/bytealg/rabin-karp/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
