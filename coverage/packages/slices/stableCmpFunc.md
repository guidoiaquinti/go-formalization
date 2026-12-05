# Independent review of `slices.stableCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Stable.lean) · [Comparison](../../../difftest/slices/stable/check.go)

Evidence SHA-256: `f4ff2bffd3962c15827227d5fa0824908da0fae85969fae084a4ef498fc8eedc`

## Independent review, 2026-11-28

The source sorts an initial prefix in blocks and merges adjacent runs, maintaining the recorded callback order and stable ties. The control rejects changing tie order and discarding completed swaps after a later failure. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `f2ca03777e5c7933f57d899cb420f0de79600e51ca7827213e43ab31aa23f7d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51b459f95a34a7965c57ac9b280fb720bc6cd92f28cf50a9d7b2649c9147617c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a2fee7ddec16ae0666339e58ef3d6b9f87ea1c0fe716e5f31c02d0fa62149ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33d5897f64e129cdc2bae256afbff1a7277c33c9454929e803e321ad1d593bfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b0b75863fb1232c987eed8e292e2a0ce31074f5251577b24b4e1e50db3c0656`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d555e5152859b9b4311d11eb02c30b3f2c2987b046f85b2a80d6965864f0139d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fa533e1af5163c260b70d16a6dcbdeed7a8bbbc5740fa88dc0f333539ada8b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25bdd76e38bee26c62a83a6857915f2773ea912de93abc0efe8abb0c7bac3597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2f8c023cab4fffdbeebc357b15c96f9202a2245efac9d9222ea16cd8c0e3783`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83f68d10e956cd6f33b86ca4004572e15f505c975760aa65e34d2493f17eba26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `001260e328d574ba01640eb8e518bdf443127b0fee20f017eb1c64f6e2919ce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42c0f756382de36399271269e9efc7909dd5d0ea19e1370ce9bfdf91e3948f3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6986d90ecc75090b04fcf181a49ba54ca5b4044cec78970942e99c9aae4effa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02256fc7238c018fdf95ddd2ae0691a6be57899d142e9e879fba1f06c070e381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bd75e14cd379b7970cda7159845eb0eece7bc57f655bb249c0ddbdba8065bde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6d8018b258e2c006b51e811b80eb36c38c1a2378a30173e41414ba0dafce293`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6bc8a0e2ad0049223259d4d60c823be86412f2ff0cb28de5e822d9a86e77088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fddce46f86e0771d01d05f751cacb61524987a5d5eaf14b7a174086da32e349`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b78924d5c9cb2ed7965f2243d868f8c2f375fd37eead602255963874da69fbb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e09151595f22af069f8ada5a0a442878e3c2a09df2dea61c10665246a2915b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f209ca716260fb488d1c4bd33cfe300fb14f0f5c83f0c3c15e9402a9668b230`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22119bcf62efc9bc186897d2a9e1b06176bd9dc9be9333acfe382cba683815c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52c879bcf24217f844b6df6e297b71042d9b20abbc6c3bfaf60cf7cfd9a054d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f91727c579c14b0118842e78ebab3209da2a0c210b67cb021c0e194a0b7b126`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cabb4e107c69b9cde4efc9cf9401dbc05c9811523c093652cae7b0eb6bdf8dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ab9e3813e702d572cfe7d83ca49db6d97739e3dc3f4dccd3d60d19e16c49044`.

The comparator helper preserved equal-key order and retained a completed insertion swap when the next callback panicked. A nil callback required no invocation for a singleton and panicked on a two-element input. All 62,162 author cases for this declaration matched pinned native Go and Lean, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Slices/Stable.lean) · [Comparison](../../../difftest/slices/stable/check.go)

Six paired native and Lean controls rejected six altered outcomes for stability, prior mutations on panic and nil callback timing. The registered scope uses valid bounded ranges and signed values with comparison-invisible tags for stable identity tests. Arbitrary callback side effects are outside scope. [Reviewer control](../../../difftest/slices/stable/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
