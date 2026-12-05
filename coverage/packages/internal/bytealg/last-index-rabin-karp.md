# Independent review of `internal/bytealg.LastIndexRabinKarp`

**Verdict: HOLLOW**

The registered theorems establish the bounds outcome and one rejected equal-hash window. A general theorem must show that the reversed rolling search preserves the window hash, converting the selected reverse offset gives the last exact forward occurrence, and minus one means there is no matching window.

The registered comparison and reviewer control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict records a theorem-coverage gap in the current evidence.

Evidence SHA-256: `607bc95668265aa4de13c0d8776333f6d7ef8a8102f9b56cc7e1f2e07b2b0865`

## Previous review history

Previous verdict was FAITHFUL.

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/RabinKarp.lean) · [Comparison](../../../../difftest/internal/bytealg/rabin-karp/check.go)

Previous evidence digest `46de8376ca1954adf198bd2fb5e8c21b87f60af6e408b7b7f773736a475a16bf`.

## Independent review, 2026-11-28

Go initializes the reversed hash at the final candidate and rolls back toward the start. Lean reverses the input and separator and maps the first reversed match back to the original position. It proves a bounds outcome for oversized separators and rejection of an equal-hash nonmatch. The differential checks 597 boundaries and 60,000 samples for both Go instantiations. Accepting the hash alone fails two reverse controls.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `e665dcdaa64f60c3a18fedd692139e87f17f562b3d5fc629657eba22254a1198`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5422f18a0b1a16b58f5567d286f256f2c4a3d4226a50a3e4e7a915b184880f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dba5d7c269af098eca42be36e98149317f83b0f43aadf5c57fa35554a436f76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8801cf981a4ab69323d4d11c0d46cf36495ba91a555eaffdb9527085b4b9e402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `135fcfce05beb78d65769f9d53c53103833e2105a2ccdd61b22a755fc596e774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d498c080dbf2d7875b07e3ec5f333c3d1d785cc2a49e70992e8f02465b7c2f8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35b2cc4975d34d2380f90ddc333146e7571507112503278b74c4544226d17c05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd974086da91104416d3e9975bf4a3f534114aa58d663409c630fac81bb9cecb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d248cb728c1761d9ab025067f8551f5622929cb4b216d9a4da9386990b173efe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e902cc35952b7bf3a5aeee19cf9793c05caa5fe88fc85e71943ccea67ec99d06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7015622f463ed3b55ed1bc21728825834db3041a6b4001762061cb77e6653fda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49172aa0b29f45c5b2dfc894f07bfc0ac0122e82c4fae9037ffa7ee7a962e4fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81c4ff5908a22ea8ebdf912ab9150f25940288c2fffbe1beb2f67020aa561491`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9408ea8e6b49159a748a6df366ef80f6f98bb08e417606c77d7576d68691100b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d47ac6afff96ecee70a3a7f72ff4f76f001ee41410179d125744d55cb6066f78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b959965838dd18691f9967ba00a2abf5abe7d404106945e5f45563550ccd184`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e41fcab8e8e012d7c3d66c390393fa0705a605fe083ab5780ffccfdb2ee574f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5e6bdbe5290a199105d8d63ebe1c008ba9fe2ba22fb22cd0911f536fddcc86c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ef36240be5e511bd374d7177bd436ca7d8040c7de4ecb83bb5abb0c813ae1c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3d84a4aef09a7d1dd37c8545c493adee29373bb429450a3c33deb93d3a17703`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c93dc9aa5e88cb74722439613072d7cb3cd6f63110eec8a02c16d7511100579c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1049de6ce9e1825aefbdaf485131dd2a3cb3ddd30890f8967292e3c6831504b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `615df43e0af7cccd33deee59663b1263b5c2a498debb6b108b8d7079d9640eee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33e36b9445ef3354bbdd1c614b4d5d412fc8491847f387e462446e0a6eefe410`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e111d1b3a67037b51174cc7d658505d23862839bf9908d6abfd534dce1c08684`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b55084681980d3df5e2217c417db757408f90c6fbc703e5f475a3b70563066b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4c960e120bf24b664bf3d3a12ec54d1d84c4f62024e119d94725ccbf612cdc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e44dd1bf6ba5f6cdfbaeb80e591e96323a2b6a4e2125a1f6dd8dc77031b32c77`.

Reviewed 1816c15 against Go 1.27.0. The reverse search computes its initial window at the end and rolls toward the beginning. The model uses reversed sequences and converts the resulting offset back to the original coordinates. Equal hashes still require byte confirmation.

The shared independent control checks ten pinned native and Lean cases, computes hash coefficients at arbitrary precision, and reduces the results modulo 2^32. It exercises differing first and last hits, overlapping matches, an empty separator, longer-separator bounds panic, malformed raw bytes, and both hash-collision directions. Rolling past a collision to a genuine match distinguishes byte confirmation from accepting hash equality alone.

The complete independent replay passed 597 boundaries and 60,000 samples using seeds 17, 2718 and 65537, through both native generic instantiations. The claim covers exact arithmetic and raw byte outcomes, including the bounds panic class. Timing and exact panic wording are outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/internal/bytealg/rabin-karp/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
