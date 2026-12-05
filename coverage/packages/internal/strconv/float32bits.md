# Independent review of `internal/strconv.float32bits`

**Verdict: FAITHFUL**

Reviewed author commit `2606a78` against pinned Go 1.27.0. The binary32 negative zero retains its sign bit.

Pinned Go and Lean matched 2,880 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent cases rejected seven incorrect results. The check exercised the private Go functions through a same-package overlay, using noinline wrappers for the raw conversions.

Run the [reviewer control](../../../../difftest/internal/strconv/float-deps/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/strconv/float-deps/review`.

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Strconv/FloatDeps.lean) · [Comparison](../../../../difftest/internal/strconv/float-deps/check.go)

Evidence SHA-256: `104abb2c852098621ff819de0b91d830a57ede91334b2b5f6afcdd2737d567d0`

## Independent review, 2026-11-28

The noinline raw conversion detects bit changes in binary32 carriers without floating arithmetic. The differential compared 2,880 fixed and 60,000 sampled rows. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `ab75a040696eb4f3129953e7d82104efdafff7c691151f8e0399815c6b4aef01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94cd87f36b3e1a3bdb30eec2b1bb1fc2419e341f72d893b89906765410a6c818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3e6fd0116282f8185e846d1a872de37f804f9cb3273b140c1d5312e926c4599`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07fcde697c62686320847e1b6bfb5516ef065ba18a579b18c0b4bde7de0e7b26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee5c72b63dbdf7c53dec2f283d7a5c3139f600220cd41e4bac392eaf9cfcfd09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `052e200f065eb7edbb609e4326c4eec3902a27cd7783d5b2b26cb2dd62ac6031`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40eb9d3484a9de0c9d4c0640a7ea4d6f9283064d9316e1826e21a00ec89ac99b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16bcac97540ad6ea6bca85497cf07b828f385d1efe1a8c19e2174b9821daa936`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57e6b3eee37c34c39950901d1974c3f8efed83d5bd345d719e8770e196d2e2f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `054d9260cd25b7c0dc492646d16a09d1dda7607d1cc1e25932134285abc25297`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bb2b9c3e6b77f6ebb8aabc8cfb416fff5220b52f17ed28c34b7a6d9da7018d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0929d8151d366587041ee063ee09766ad88f03eadd657bf78433a42797acad1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7984d8359b6f92fbf080bd42347f654215c719cdf68c52ff5e79f5aa1b461c4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8ecf50904e27464a0407babe7799f16dba85d52dc95541801cf25a774148ffe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `221a3c1f07c02f5a10323e73fa589717c37f3ffa428c66958a8971fc899fba39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6f3499481bbd52dc9b2aae5f0cb6c3fa404924d29c2e27bc81d37aec975304e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f061fbc6e9d9266b1e765a87bd87f6dff89c2b77bdcf0349609f2b696440bd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c607be10604dbdd23715fc7f89c8ae8494ebf1d078995b5a502be35c68f0ec98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `843bbba8f8462a50e64f2e52356ce05e460d4ed2db53b34042ae3bd03883751e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4092eebc774ee1a22d021f9b096d182d9444aad5f40d1c9db33c83f3e2d26c7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c635655bc7ea177e863aad4eb225015ed35d92ff951a141f48f459a727db682e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1120a645c1f6a5ca2bd5758ad97a2b40eb389761a07941fcf28afbae75326d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `636312f06524b7143e8f02470672644c35181b45645310318bfc7b9ccd117c5f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
