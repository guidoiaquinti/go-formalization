# Independent review of `time.norm`

**Verdict: FAITHFUL**

Reviewed author commit `7732011` against Go 1.27.0 `src/time/time.go`. Transfers a carry or borrow for positive bases. The high word wraps at native width. Literal controls include high-word overflow and the minimum signed low word. Using truncated division without correction failed on two rows.

Pinned Go and Lean matched 15,552 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures passed. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/date-components/review` after building `godiff-time-date-components`.

The month helpers use civil months one through twelve, and normalization uses a positive base. Native replay used signed 64-bit machine fields. The direct date helper models the uint64 day word and its modular arithmetic.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DateComponents.lean) · [Comparison](../../../difftest/time/date-components/check.go)

Evidence SHA-256: `265f47f212f841e4c2cc174dc2253fb05c51491beb75e242510e62cac40a50cf`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1739a30cb2907a280f5b2424f67efd76db07dbc87572b7582aba8e9c20eefbeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d431bb6615e84c3f805f4006561f21aa5a295ae3510e733bb2761d73d0a7c236`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d32f6b597877cab176fe1cd8e748411fc075ee09df711c9f5a287d5825bfa9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `528b36868dc786408f307ae0f1a01ed9e2fc77a24bc85252725c21f8857d3c1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5a889911401a4596217f639e46af19a080d2ffbf951796429b55ca511f559bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6952a00fa402ec00a7cb5159b6ef0f009c90559684e1730486b36e19184392f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab8b32fa1e17b8cc6819e2397e7e319b60127982fc204ae49a05f8201b1245cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87c22bdb33fbdc263d941a46cd0a653b521625545b017a4272a44d645cd82f36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4322843c84a97c393c61b6ed9eb903b315c96cd91f476cbe0384fb52bd16dbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `687eebf9ab368c062c2e3a61015b6e1eba11011fac8b3f4f97996eb9ee95b227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3ec4bb59ec8ace2b6cc0e3d91faddef6a031e0c4fc9f8c150809c2540faf56f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d69158a9ed3eb341d800e102f9e33b411e97c6e8ccb71c704c5cdfff3b574e5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19a582b51630593318928d14255663624fb3b6aae5f2023ba3feea28de53db3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2b96c75b66d95b72b4faf70e2bdab7c7c6aff8a797908335546b3b89096996a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dc13fc4bfe0fb8094cd2402df8f100ad7e0bbba0d6bc9dce117049bb01f9cc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `641cae0e66e898897e5a149fe7b762da8241bba5fe31252d7fefc36b8688c637`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `439bd5c44143f22dc903b27cf7d9e01e7445db7178e405b7dddb4c6bb9b4c001`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4ffaa3a0bd5841f29835dbe0d7684f32cb5f3cd825adeba28bd181a9e6dfff0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1828d5d473b78f8af72463731147b09b223198a6083827e50210f745ca28ece`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1467c5e32c702adbc56c0e559d988d2708dc5a9a236f4c17a8316419aaf57f57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `526c7a7940e852009d8bb73f688518c35bc4b17daf3373506f3fe9edbafdf5b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2610b629cfd7a5af78a6f0267977e591979a9b92d3622e4060ba5813708926b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5973f1f154380a329d88e81fcceb415897d311b76b253c6c0273928c9ee02743`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e15b216d2beb20e4fd77889238555917449a02d2e1ef3852e1976d4db7bb445a`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The positive-base model uses floor division and keeps the low value nonnegative, with the high field reduced to native width. Literal controls distinguish truncation on a negative low field and failure to carry. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 15,552 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `bc679d546f3ad9e922ea2928a7554bc65a7f9c9f10ab89dac8120996312f877d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
