# Independent review of `go/constant.makeFloat`

**Verdict: FAITHFUL**

Reviewed author commit `e5ea889` against pinned Go 1.27.0. The native observer checks actual pointer identity. Controls distinguish keeping a negative zero from returning the shared positive zero, and converting infinity from preserving its pointer.

The native overlay and Lean comparison agree on 2,688 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independently chosen fixtures reject thirteen incorrect observations shared across the six declarations. The Lean theorem proves the stated local equation, while the comparison checks the other branches within the registered scope.

Run the [reviewer control](../../../../difftest/go/constant/fraction-parts/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/fraction-parts/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FractionParts.lean) · [Comparison](../../../../difftest/go/constant/fraction-parts/check.go)

Evidence SHA-256: `aee64a7a3fcc02184f96922e1b3f298381e6dabc453eca468fd51c9a36e9a59f`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `1116523e891612e9976db9f817a9f8e2da9b627a8e96e934201a529e8842774a`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `954f8c3c44aca533e8c1cc84b3ddcc2f31832f8563dfc577f7fbe68db5a96cea`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `e5562c50c330e697ec464aec409168503b2a628db3624162207b0b12d0327963`.

The source handles either zero sign with the shared zero before rejecting infinities, and otherwise retains the original pointer. Native observations identify the returned storage branch.

The current replay passed 2,688 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Retaining a zero or nonfinite input failed two controls.

Previous fingerprint `41086ecb29a141d7832cd1d67562d666d9ea7d14d2b6b3629fce72ef1ff4d785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81a80a29c0bf337e5c840aa5bbd50958af9ab9c4b5efb07c177783058efd8a17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e23f562e0cb30e07989639a0cad2d0e60f0cc226cdc6e02cd9812af312c65ba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4be6c04392851daff741d7525ba3be8ba8906e69dfb3df749456ed6de04db374`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e236241e270c4a7aa0ccae255b020fcf1a5a30aa9c57192dae70f30f7f04799`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7520bab2f0fc515e8120812e301cb48e06aa7e44174ebad4c8e7fb4516e575b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64ea75558568e45b5e974414d97e68f5204f533209541684446ca4a689ba057f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6170666792ef08541ad2ce0a238c38d872bc46007452af45ba4fabb5f0b7ffc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `890aad99830db31eea18f4bb7f2c6458c6923d2254f04005aa60a366c8666b23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2a9ca183d315bea6994172a272091edc32817ae31d15d637d044836ec176a80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e1dca7eccde8c3398829bc78f90ac331a1565ff008b5d2c8ae8362a30df44ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d121f083bd10e453dec3be32d95a5557af449cd9bbdeeecd611acf52e1cc2a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `152b97ad6986c01340c5bdeff08b93bb8038dbc0d7e3d17ca22431f17cb1bc1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ea4ef0b17aa967a45dafe561ada6fbd32fe5c1c7709065340cf84b18cc12f67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `718463d5eec719f0fd94af178bc4ea70e23b992fe8d3798819138c9eb403b37c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4416115181ba548dcf318a757df6d99c3022c13160b0f9213c9e3443f3333681`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49166bc970e23b3c252ce1b0f9c266f354b5209cdfe4494ea9299a2f939a41be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d897c0703298a8bd33e5b4db761e959aa92bcd5ae3b090dcc6651d6cac541ff5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e39af0dc518e2a354bf7d4d46e29397f16418752d5ef3834a8bee8ae12be56d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0189653a9009097bbd6b4b1dd2c38428fc8c986ffd9167cb120587457486d8f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cf4608b3f79858aa4409e5cd7270e4d6b5b4d10cfd2534effcece1e05002abc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `467740a952b25353acf28145a46cf42772e856d5b7a252fb8bd0f3be410d40d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `694369d96a72b37534a1b1cce1e080f6e5f5666744b7e96936e7f5f5ac4fdaef`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
