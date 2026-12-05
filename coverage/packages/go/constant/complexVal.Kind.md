# Independent review of `go/constant.complexVal.Kind`

**Verdict: FAITHFUL**

The method returns Complex independent of component signs or magnitudes. Native fixtures construct the internal complex representation directly, including both components zero and mixed signs.

The scope covers initialized numeric values and finite acyclic complex structures. Big-number magnitude and numeric construction details are abstracted. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 147 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native signed-zero and panic-order fixture passed. Replacing signed OR with a maximum gives +1 for a negative and a positive component and fails the mixed-sign controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/numeric-sign/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericSign.lean) · [Comparison](../../../../difftest/go/constant/numeric-sign/check.go)

Evidence SHA-256: `4786cbc4e2596fb9d7a2b0df5885283c1f760a2c3cc448af54457184db72ded1`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `9bb3b441deca6aa5c33d0d24de537a7565cb7acddb608eef168ef1357b60935a`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `daa37f8575f2f1dcdf40046aa93eb9ee4fdff3800c371fa04fb14247432419df`.

The complex kind stays Complex independently of either component. The Lean theorem fixes code five for all component values.

The current replay passed 147 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 6 fixed reviewer fixtures passed against Go and Lean. Reporting Float failed a fixed fixture.

Previous fingerprint `42894cfe068e172d851e87dd5c6b0fa4ede2c8d14e0c01f8ab7570ac36e2e412`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76ffa237671813df70f560142507c366d2fcfd7bb7bdb9b5f31620e73c84d526`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3756fa00086af7d0fd786d4cf564040d125620e957d3fb8e3d3a77d49e5fa9e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb90e24789a41b1aebe194e08e8a7d74a885dd61cc136e25a89062539ea28dce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4cc38393634f75abccba2698e700dfeb4c64e5666234f60a8813f37638a87d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfa8297a4e6fbc450cc53a88f5164c4d45b3fe2af0ed8e1fafdcc40d6afa04f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4758802eae31aca541f0cf36e08cb8d9f8426f22c2ae670a0b88e7da5bdbaaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dc70fa023092fbd3648227914ca5e0f0cd98f4b96b4604adf0f934456917772`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc3b9e9acbac82d8d5e5b6f81a171464ce53681f8d5a7d122fe0283975487a1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17f95234618bcdc428b7e4923eae9d5b16362651f6fcfc03135772db43e825a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa6863c211b27b2145ef98da6e7a7705c3197cc17b071ad6079775ca73e235a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4d907826a1da40e45fbce058546ca81c7f449cd59f3a541617f1ad5293589ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47178718336d2b20c11fc67e0dab34078661a271ece656f613e403620a3cd8b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a90e6800237816b3a5f22c2c9d163064e41f3d1aee27c21ae9e2955bcca6709`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83aa774f277ccca1f5ef502d475d602be2d1211e59e38c458890383e31e2572a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab31c731ec4db11c174c7a37759927ef28fc84728544a2997755e09278dfdb3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c0c52845bc3ebff8376d3ed390a51f771015619b50132991656c7c5bc85a68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb98872755c1e04bc788749bde0e5b11741b00d5870e2cd6c025bdd6c14cd933`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `559f50cfe6e80199be95013e51f6245db8e49b47324b37097757db81d9d73320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c308a94e000521d0033ab230432f8cdc548e23708e94740c61b483524680c13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26580d8515575fc4a964bdff26376f4bdc9b62d2e480261d857f0b3eaeee1894`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11321fd25e0190c56044ddf0b23d80e2991149f4487648c0bc475b0fc6c67c48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41f165e1aa164ecaad3da6b749d0d76c3c01a76f6790c3b4d9ff401d50842696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4868a06a5d9bd163dbd44a6e53dc9f8f0891190bed295c2d3cd2f1340b7a365c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6857696205b185d2c39afce99c7922ea62dd7e39150fb91cda936d80f79251fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8087168611c3b89069371147d872e164c95f79cc3d94a52bf23606199c6b002b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
