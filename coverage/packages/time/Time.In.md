# Independent review of `time.Time.In`

**Verdict: FAITHFUL**

The source rejects a nil location before calling setLoc. The bridge verifies the exact native panic value. Non-nil calls strip monotonic storage and preserve pointer identity, including a same-name location distinct from the original. Lean models the nil failure by absence.

The author scope covers raw packed clock words, opaque location identity, nonnil private receivers and default UTC and Local globals. Zone lookup and concurrent mutation are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 1,000 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a separate native pointer-identity trace passed. The trace distinguishes canonicalization by name, retaining monotonic ext during stripping, and accepting nil in Time.In.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/location/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/Location.lean) · [Comparison](../../../difftest/time/location/check.go)

Evidence SHA-256: `a156ad732eda0f243602b549910aeb84140a56eb3b673e1ed64dfe749c383238`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `702cc73a697f1996c58dcff9d48fbfea1b43f69206720f742d8d628901c11dba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `633228016ac482acfe54ae9eb45d04a05a26dfe20014da5d3999de741706ed46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `669cd9574419a99fd87309596166b7a8a122aa5c83fd09963e564ae9b8da4758`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6efc75cc25162001e05d444077e227b59b43df4d8a75dcaae367b66d1f8fdf46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64921f1362984a2f05ed8d422dea89ffdf9214c7e68a92bed799ec090329d288`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da63d2e888f4e6ea5f00c2f44206962e5d7b5068d719bba6c72a629d09ef0e44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42d53f511e4e71ecd711d97cd524ce6a7462bd13cc2e0b83c1cfce8d25921c62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c4fb14b1cfaa5ae572a52c1e4ddd96d37a9dc6f939e926193333b46ac23c54f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6908ae45789e27090b331b8c2ed10f936d0095424817a607accd6685e5ccce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `253ea23f9a014c21957fe58c566414e825354f6dc101cd6f5bf3e76f7e3310d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63ca031c0a1bf99d9b2baf3a1fff34ad06cb5ad74030d8ae63b78f26edd5b4df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b6bc6db09228913c75d2a2bb27c67a2f5fdcafac2c7e474752f3e440fbf744c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d4b4c8f1f31ecd5b8c7dc8ce10327aea0ab5b053d38de7ad1c88e2ac666993f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90330eb35755fc80da988ed054ce6294e2af9715e94b3c320c41c96ead130bc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `492bfb5476a26f74d8dd346859ecbac88d8b0e847b7bc49e458272bcca59d916`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6369f5b10e1fe800655caa9916371baa858278a1d5e111e66ea9246e6685bca7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf3254e293b5b98816dca22cf2c780755c46e0a32f66b6d90724d05c3f864c16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38ffed4aedec0e2308ac764b0225c326c439155de693c22350cc61f1df897a13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a38aefee9a3f1d54ab00fc10f10bbda44645c0a22cd085ea80e951c3e4b44c65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd08c7b40386f696c1ab48dbf848ad498ee8988b503bb90ee4aaab4128ecb699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff5e7d0875369bfe05e4088fb0591457f0bca3e2e4bcba98f0a561bd8138fb91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08766d4956e38740e10c1b4adf2215f5504b114c004160e5dabe5588c4d0c525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca582f090446e82df0c0bc610a39d80b1e3dc58dfdb4eb9c7edbc674d60d1cad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ab8a0549256f8df0af2209c9c029ae9d2bab961da67ad04f6022dcac3161f56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f94ac2a500a29a8f529bcba3b4f1596c2d06b401902ce9d3bdde6b824c652bc`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. A nil argument panics. Live location inputs preserve the exact selected identity and use UTC canonicalization, and both branches appear in the literal and native controls. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,000 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `59c28ad76439aedcb0b24b2029daa63a6ff40bb3a9476203f33ee7f956778eb4`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
