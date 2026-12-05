# Independent review of `index/suffixarray.ints.slice`

**Verdict: FAITHFUL**

## Independent proof revalidation

The proof checks exact length, backing and bounds for both view widths, including spare capacity. Clipping by visible length failed the general subview proof.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Pinned native direct Go via a same-package overlay. Independent signed arithmetic and view geometry oracle. Includes pointer aliasing where capacity is positive, both storage widths, alternate backing states, signed extrema and spare capacity. 56,448 boundaries and 60,000 samples at seeds 17, 2718 and 65537.

Legal slice backing geometry and feasible lengths, including explicit nil and nonnil empty storage. Observes nil-receiver and bounds panic classes. Concurrency, corruption of slice headers and intentional mutation of the public Bytes result are outside scope.

## Prior review history

Previous verdict was FAITHFUL.

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Accessors.lean) · [Comparison](../../../../difftest/index/suffixarray/accessors/check.go)

Evidence SHA-256: `fc9a07cef472a89ffdaf279fabdd8020e5dfaaa303aed789336c832aa0570342`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcf86b381b82e21d4713a581a09b9c5a78cd6bb6a0011e3914437e7b50e9bdcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7d13e87a3f02ff3d5b08c52954695c8926aaa760a8f9df24263d4d447fb9d9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e43608e85009ec9759e451d3a0422849a4271b44371ac1623331caaeff935de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0e88a121f376bb71130f42b949a3e764e6848262380b67b013d569f1089d408`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a1707bb4585664429b8da0592012226c5323ae2b1409f503093065c517ea1cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bb31bf1f9cd0f991c4c94075f2d2623033c0d2e83f876ca8d4c26916642072c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `879e22a636648ae9e2fb533b607764c83267df98a2c9ca439a6bf87432603562`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `087a8a43704a5a9280162372f2cc755e4b2e161b4f305eafecb89f7afeac7bc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61f471525d3689cc77928f3bbafb85aa1ffa915bad977f42786d26d6d8b3ba1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48fa4397cf235b4f8a835df2ef95e4c8b7d5d1425aa1f89c89bcd3eec4b9f1d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4999f9ece3c5c0f7aa1281c56146c4ea4c8f33494b42288de15c36d3b0ae8e2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77e97ff69a92f8b1417b9c4b65393114ba315720ecc48fdfa3ad806ec075cef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96cceb75f3a67cb4212db6cd055ca8318f3cebd791761b88e626ace76315e0c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b21d9d9964df7301b46706c2d81831bd71cba131823ee55f30250591ec5b4d4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b48ad2c5bee2606745cbff59f7b9d2e78f44f8931d417908aa55ffcf83f6c942`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7388cacbd37ea21fe661ca0a46c20d8f0eddffda1b1c1ef647ae3fc971233e02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `098469d66cbfbdc641add4cc71d1e82e679a2cb210819e3213396153dc245401`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2a3179c39da27ac0a484f9104eb1cfe8a01374ec22e4211d8b0f0fc2718c4ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `575f0c0faf5fb902e961d5f99579accd17ef8f8a8a5fc86ad4096b292728a3d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `630083fa42e51fb8f037ac736aef2b690255f54e5d9f1ab3a838a130c3de5547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45359dd8cfe1bd5f2e5c7513e0dedad72aa1fdb8aaf0cbeeaee2d22fe14b59dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a362372b792d7ce38bc34aa18a9fbf22abd3a002e1d88b9a7dcad09e4ee56764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `212375de9f4262ff557e278e15e56eb664b10ab71da7c6caf38d79fe3fee8e33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14f9f75b8bc8462f51e96904f5bbdf71087a6ef6aa6534fd811925fbec40dbfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19a7c72013b4703b605ad84dc5ca5f8a23fe09810f044975966c17ed599700d5`.

I checked evidence commit `f00c370` against the Go 1.27.0 declarations. The selected two-index slice aliases its original backing and may extend into spare storage. The independent window length three over a visible length one detects clamping to the visible length.

I ran `go run ./difftest/index/suffixarray/accessors` and reproduced 56,448 boundary inputs and 20,000 cases each from seeds 17, 2718, and 65537 on pinned native darwin/arm64 and compiled Lean. Six independent literal fixtures passed both with `go run ./difftest/index/suffixarray/accessors/review`. The checks distinguish signed conversion, selected width, exact view capacity and nilness, index and nil-receiver panic classes, and backing contents. The scope assumes legal slice headers and sequential access. [Independent control](../../../../difftest/index/suffixarray/accessors/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The resulting view drops the original offset from capacity and allows an end beyond visible length. The control detects incorrectly clamping to visible length. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 56,448 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `50f9b0f1cb2115ac44780fe41284d9586da4e51cb491ef73fdf8c5e8a5ece034`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
