# Independent review of `slices.xorshift.Next`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/SortPrimitives.lean) · [Comparison](../../../difftest/slices/sort-primitives/check.go)

Evidence SHA-256: `f48a90a4f794c92fa8928315b879bccae598a86602330e7a6fe5172a6f8dab90`

## Independent review, 2026-11-28

Each XOR stage consumes the word produced by the preceding stage, and the receiver becomes the returned word. The input word one distinguishes the parallel-stage mutant. The shared driver checks 35,526 boundary rows and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `2be22410500ba1b33c44bfaeadfe81338473197ede25bf512d6f477b9e30b0ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b68e85ac54503d20de2bd1e86bfbc4e241280d468b567f9c790551f2f9860da9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c70220b3406fd5ffc92741cb9b474258a1e3236c12b40bba1f2dd7273116bc3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8554b103b0592cf777a389da4766b2b9e0a8136fa928c0d2c78e1caac81fa6ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97e1646b68577ec3d0c1cf0f929e3e3bdd8fd3cba93b9c3ebc1f7d62c56bee68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1fea68ba76de04936bbb683434b52c321c89b05aff34bd7dd43fdd5e4e51cf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea17f43036520042b54644ee818c5ffd12543f31620361d68ee8f12b59def357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db282181973216eb068e864163da41747371208d88a4e28827ca4826485760a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f9173d3032e04d471086d16517844952871bcfa5a2b33f1fb1bf25bc9478399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `771d42ae6aecb974b81824107f0ae2f49b722cd91d8e5952a7be962efbcc76ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cbc83ebb6c9606bdefa15bcd60e93611bc9908dea53abc00e0cc6fccffd8361`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68c8dfe5922c58546f87f3d30eff9b9214aae27e513cff5aee1a4c033d0e380b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25cb9ed18a1b791e19374eb4f9d9dd2c635cfac219e3bb598900195299604ee6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35f736f07d9a7c2ef089a0471221cd8f216f1397675a2cd1ddd148aae468580f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec25e3f4ba057dbb0e616c0f8bf3e67e906b2d0529b863596a7bd25626fe60a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2d742c8041ca5d1e5a526b438c029ec068de79425a2417ed7bbf900ddf40f2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2a0f0e18d5a6e7370cb8103aec39390a32bdc04989ce4954d7f09fdf5655098`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a501b8d875296e9f373fc4262baa3bd685bba430573dd0e751755c0ab8bd63a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `850af88e48eed59f682ae7926f0da652023e55535e7f968a65f6643d855f7ead`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cc96ec4260a7cf265901892c8a4a6c0b6173ddf53bfc4e626edd852d5dbfb40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ded523372bb4d986ae5441f9a5630892f5267ea115f08d7ef376e4e69c4a43a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `353e4a51e8574c70dab470018f186758d525b68588d9795c859d75f742d795e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9367ae476c52ff6c7e481f53ef92ad71c4cfcb9965309df2028a40f009ca59c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `805223520e5e4ff915d79ed19d03c8687e80055ded82cfcbf97bb3d2e24ffa34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14b1b96a91c1fe1e2a24dd5cc9382e3488270aece1f8ef0e2d92200938a642a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8842cfd0366ec6b0276b028a24c0699d5fea1eac8627ddb7de3312a50d85c5ab`.

I checked evidence commit `f15e6f3` against pinned Go 1.27.0. The receiver update and returned word contain the same result after XOR with left shift 13, right shift 7, and left shift 17. Each stage uses the current unsigned 64-bit word. The Lean theorems check the zero fixed point and equality of updated state and returned value. A nil receiver faults on the first dereference.

I ran `go run ./difftest/slices/sort-primitives` on darwin/arm64 and replayed 35,526 boundaries and 20,000 per seed 17, 2718, and 65537 against pinned private Go and compiled Lean. Eight literal fixtures passed both through `go run ./difftest/slices/sort-primitives/review`. A parallel-shift mutation applied to seed 1 yields 139265 instead of 1082269761. The control also checks the high bit and a nil receiver. The scope covers single calls and excludes concurrency. [Independent control](../../../difftest/slices/sort-primitives/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
