# Independent review of `go/constant.Sign`

**Verdict: FAITHFUL**

The pinned numeric paths return a signed sign class. Complex values recursively combine both signs by signed OR, giving -1 whenever either component is negative. Unknown gives one, and nonnumeric values panic using their formatted representation. Native controls verify negative floating zero, first failing component order, and exact nonnumeric diagnostics. Lean abstracts the rendering as an input string.

The scope covers initialized numeric values and finite acyclic complex structures. Big-number magnitude and numeric construction details are abstracted. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 147 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native signed-zero and panic-order fixture passed. Replacing signed OR with a maximum gives +1 for a negative and a positive component and fails the mixed-sign controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/numeric-sign/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericSign.lean) · [Comparison](../../../../difftest/go/constant/numeric-sign/check.go)

Evidence SHA-256: `ac2f6efcea81578bcb873340cda6b6dd7a53d67be3b4034a8a4f4dfade51ddec`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `7b0867fdd62f7d2a808249192d4e03f21098dfd1933360c6298ace68df6f2756`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `9e126a2db322a0ebbcd55e771d05b402ff32cad766605304ee68604ba3cb7ead`.

The source checks compact, wide integer, rational and float signs directly. It combines complex component signs by bitwise OR and reports one for Unknown. The Lean model uses signed two-bit OR, which preserves each possible sign. The native controls also exercise signed floating zero and failures at both positions of a complex input.

The current replay passed 147 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 6 fixed reviewer fixtures passed against Go and Lean. Adding opposite component signs, returning zero for Unknown, and suppressing a wrong-kind panic each failed a fixed fixture.

Previous fingerprint `174afc6309842153423a735634f06819600bdafa5d82980715ab4f46c9c62436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90cbd99901f25d8ffe8d0006825afc2d2172eac9862caea0ed1962d392ecb00d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89fca748cd19a50cf29be00126c5ecb034df2a456b72a0e7bd2db64ea2fb4495`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e452ecea65d26138401e22e2b8c61693ec27bfb19706ef5d63cc0a77a5fcaeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45b2d93cc7b0df72e501c7864cdd46ecc4ac8ac35a313277611520f070b9f4f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c79b6f8dd6244d145671376aec92519bcc1ff9b7af0ab476a1f3cb70ee00e33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c8cd1ebeccd49d9ee37a6eb00f7338f749e3d371ef1d735fdc1ace9f6b8c562`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5533d673a83ff99b13c2c82d427e8aeeeed9f8669dd47af3f6f7b9ccb080474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6fefbe159c36ca8c14a185c48d84d93f470c8081fd67592263601e616193057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87357eb4f9a65b3c5d75872006c5bbeea79983aeeb300be1d13c8e7a32b242f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e7fda372d9d3576a8be92e02d5a6583c42757ec536c1b52075ee9a27891a69b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38e24029a51e0554b66a2fe0d48546c4e084fb7a6b9c91f58a0291a71eb02f4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dac62c0255e5d5c6440411464544bed5c0a3ab7a684eaf516dd0a4059e9f34f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68a8569d56cae0534caee7a5bf1b584c33db46f6d922b7685b9f04854d73abc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `954b046bf3fbddb7584ea4dc74ac5efdad260b4cffbd818da274ef95993eb96f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bce780353ba1f6369e36b66c96282855dc8442e5bf7147c4499bd3d25ba4c71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f9473a3dc7cd3824bb712e1b3aad5d6e5030b06c1363d149fd92f8c7e1f8e4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb75cf7920bbefc266c53a80ac87bb12bed945f8ce8ee8754cbde415fad137fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2ea627a5c8629510b18eac73e061f34ae9e39446c11ff5e39cb3558c2bd5981`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `602ec8c875ea43d9e8cdb6b7b8ee07a81a1933cde2a45ca5a1df07da4e95cab3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34d1fb6ef423724673d18ca350953660d89d25ff3fb77035ddb9b80ee4fdb173`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9620172b3b178b0b8b757ddd3d9e865f95c8b0d2f5ce7c78dad81385d8c923e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `670cd9aa3d1fafcff846ce9b59ef6e0ed2fee718dff8e1b2fef588f7dc72370d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1fc819aa365d8774959a35cbc63962076116b5ff48c3a493b3879fe8e77d443`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91ce175e8212a301dd78e4769253e2a0c61d97a210b8be6028b92f8b6b8f9acb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `038c75956bee0728dcc919d1176de9fb6434aa6a23946d69f2adcf866939760b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
