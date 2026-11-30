# Independent review of `math/big.Int.Divide`

**Verdict: FAITHFUL**

Reviewed author commit `53a4fc0` against pinned Go 1.27.0. The short division writes the remainder after computing the quotient, so a common destination can replace its first word. In the multiword branch, the smaller-dividend path can retain the high words of the divisor while overwriting the low ones. The long path sizes the remainder buffer before checking whether the quotient shares that backing storage. The observations match those capacity-dependent behaviors, including the divisor alias discrepancy recorded in FINDINGS.md. The native fixtures also check returned identities and preservation of untargeted operands on successful calls.

The focused replay passed 39,375 fixed and 60,000 generated cases using seeds 17, 2718 and 65537 on darwin/arm64. Eighteen independent literal fixtures reject seventeen incorrect output observations, covering ordinary ties and signs, shared outputs, a multiword divisor retaining high words, and forced buffer growth. All four registered theorems passed the scoped kernel audit.

The Lean model summarizes limb algorithms through exact quotient and remainder arithmetic with explicit views and capacity. The scope excludes raw shared limb slices, a single input pointer used for both operands, allocation identity, and post-panic mutation. The reviewer replay exercised only the native 64-bit profile.

Run the [reviewer control](../../../../difftest/math/big/int-divide/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-divide/review`.
Evidence SHA-256: `a9ace71ad2e97fe8bffb26986d84679a49817f7af355de6f889fe4845a155a12`

I independently replayed 39,375 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `875cffa1e301a82f05ed1be76dea1d8572440241d53ea2d90073e7fcfbc0bb4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f294cfdc55454d193201dd50664ffaff61bc75e73493ab990defd64bfc576344`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe1b1b3d33d73e90c405ad7900984d6ae2e33ca28cf1f0367df530e914e44bdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f3a4098e7823a78495b0635d2a10739274b31e3759c09f4c2d02cfaf55f2e03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9143bb74ab56ff60d7b4e5824e8ab742cf7dede83d8276c087cdb39fa7b6dda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b74f60cfcc20713a767ea0e184090877fa9829cb932c7bec635bafd7ece1aba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b3de72a2ef6f7b44ef4b91c74507841f0af6e687236fd6e52cf8f6b6b7040b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4fc8fd55d4a80ae46199594118c701cce9209470990bc40c633332071fe075b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39f2c0c30a4254c3fe27b35f448efedb4eeac2befc9f1e589c72f568b7729d37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `347b35b4a543376e1ba09e340ccf63a3104325086dcd29d70c107e0e351ad3fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecde90640e8132bfd53952adbcb180930b73ebb5970d3c47bf4637a99a72179d`.
