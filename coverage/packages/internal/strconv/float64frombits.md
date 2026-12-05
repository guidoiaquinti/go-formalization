# Independent review of `internal/strconv.float64frombits`

**Verdict: FAITHFUL**

Reviewed author commit `2606a78` against pinned Go 1.27.0. The noinline path preserves a signaling NaN without setting the quiet bit.

Pinned Go and Lean matched 2,880 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent cases rejected seven incorrect results. The check exercised the private Go functions through a same-package overlay, using noinline wrappers for the raw conversions.

Run the [reviewer control](../../../../difftest/internal/strconv/float-deps/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/strconv/float-deps/review`.

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Strconv/FloatDeps.lean) · [Comparison](../../../../difftest/internal/strconv/float-deps/check.go)

Evidence SHA-256: `62d90a969ba9f0819cebb51c805eff10eca408043da5467cc73831e5c5c51f06`

## Independent review, 2026-11-28

The noinline raw conversion and direct math bit oracle detect altered binary64 payloads, including NaN payloads. The differential compared 2,880 fixed and 60,000 sampled rows. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `520e19f9a0f9ba004f19b9cb9671b6997a9f8f739c039d5e6e4b976b9a5ef8d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `360336a2301162aa68677d96eb1ff4cfc180e3241408d3c8e735744cf28446b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ada562e93aa1d765ff2e2866dab7fc47024ff14862002bdd44d4e40b590d9b76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d5fcdd798e41448ca3ee1a6693e09cf5b65759c221e72bcb27915b78b95f214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a14e7c5f31a61211438c1bae7984cf67ee964784d9bc65a2c204390b61e22260`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d947c828b84b9a5cc0a91362d4cbd92f7ce2cd699588e0a474afc3182df651bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23d3c121b97a102b48dffb028b1884289e6f50b00419a4de4a6d31fab3e74e3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1ca8b3a2d4137fad842d18cd322e82794ccae5076180230f62d95147226909f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3969d11925f1884031cf307e87061043b24d6148c2885590caafe8ad35b33444`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfdd86f3a0c7b0e2ee53b71fa7df89e8b52baa9b285260362d006bade2a0e05f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba674683f7a125f66c77bc6c4b9b09812cd91dbf43b51d6ff4096c9f139a9163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e260fbfea455b19af9b6de1c17265b20769d2bc71bfdb2fe2b38513a000fc8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4c084735382e6809751055ddb983965cdaa5eea3e41bbf886a2ceccabb0b4e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b0e782bf52a0b97a395ffe2addff188e6bab553be493485fa96022ef6e64757`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `201b4d2e9247651df4ddf24ee9b2f97de1b1b714df4d966ed010208bed53e1a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8daa22f61a707adb2c173cc520d03c6428d06695365841d3cb9fe27f6cef3c3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba36b784b3e2e03fff5b86947c087792be210319775145ea61864ce060c93fb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a20373e66bfd7c571acd72e321095bc5d21b2de38f63b9684d459bc9bd04844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81074cb356e6635841f61ede8ca69491c24fa2b02245c7df124109dc238fb00f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `638eec0be91f5188690a85d66a091788c5acff2b19b4fd02ed62750be37b39da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6cf2e57bb23c147141139a1989a3792cede86169e9124b8b3f40679667abced`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afc1b94fa12d0f7b199fe013c0ac76227e4e8127587efb5b9952f532d400b730`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fd8124dbc66a5d70287cfe25cc8a12164f4604b6a3cb01a6df46482028a77a8`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
