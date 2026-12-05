# Independent review of `strconv.FormatUint`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Strconv/IntegerFormat.lean) · [Comparison](../../../difftest/strconv/integer-format/check.go)

Evidence SHA-256: `528797ff5e7c4ca50ffb7d1d270215754c365ed6437ef84094287d797f8ba26d`

Independent revalidation confirmed the general radix, sign, native-width and append theorems where applicable. All 64,382 Go and Lean profiles and the registered reviewer control passed.

## Independent review, 2026-11-28

The literal base-36 fixture rejects uppercase digits. The broad radix comparison includes the specialized decimal and power-of-two cases. The differential compared 4,382 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or forwarding relation. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `cb9bbe343f91a3cbdfe5bb430341bb69d48bed39fb78f52b554e60169e461b4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba33e11e6643d2a54b5a088e8f8458d24e3e087d0cca99090377f7be0b0b4a61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1d11b546e2b4322a89c55844927f4f5edb05749acb331908ac059bc7ec83b23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52313e5ac59c76426bb0de996b4e4519f6bf5d408186f007cc88cbe24aebbbc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd5ad8815880fd7187cdc61ef61a62b7d7e1042df7a1fe2c92dafffaba6e5a43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9915b0b0d7b94f02a242a0be028ecd94f4e8a71083b6fb38fc09fb3c7ed031f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `183cde86d9a04877768f1389716aaf9b95097382cbcdf0712caeadb8caf2f695`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fad6f40b23c058319ac28c72f971bb542f275184c00471fcbb789287ccb3563`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36070c48402d4b35abcf4a27da2d67756bb62ed057603b718af6a285208b4c53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e62c768b3d8a18fc2a777054fbe7ed077630a30f2c08bae52a1bd1c4d7545e83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19b7844a95bcf8e7c018eb1c96dc2e7dec13319cf7dbd51439244bdb95c25f8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `192c5519acbe2b47bb8bb58a3b080bd7746b13335bff15911266d9d4287995cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d97c253c26b2ba118f12d08fd07c1664247fca949e39275096747acf0c9b5b5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7999484d5235f9e9338e81db81fa35b1447bd133eee7f62fdf0607cacd9b7a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a86525aab5884e69bf1f1ec7319a468a5888663543ec7c6b408d208ed9c4c66e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eafc3f425deb4fefcdc7b4b611e295566d58bebd63ace8b8d983de2370cc3243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45ef5998ac11fcbf50f9c4acaac94c2fbb65f8ba443ca0b5b7970c146557a457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d45ca11dbbfd12f6dbaeddab272e291185ae81094aee61f383cce3d937e0ae9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `052dc0e1f570281449fb7fa1a6490033f3b498723dcba61537ec21813b585b49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee7504de373981f810a28821f64f899f841726ab033844162ef4990c4b60aa5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5134ff539a86143b9ed0cfe6100369aa96e8b09dfd48960d2f88abf495ea884e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd98d79759a21a20aa5eba16ce1752d7296462b03b3c8f2de3424b037593ccb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `997f0b08bfada98706f2e47a8cfe077a2999e6b5010f6aaa344e1af0fa58842b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa088dc39c660e8af31348233d01f7d5912d11034163acd5098a556b568ec401`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56a1313877b6dd293f3150dbdb96ac8251aef6ddc613aceaa713411e5c2c6d53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ff8a68aef2dcd65e52a891dd51dcff44d15ee0cfc519cf8fdae6f07999a4bc1`.

I reviewed evidence commit `148f1ba` against Go 1.27.0 `src/strconv/number.go` and its delegation to `internal/strconv`. The public wrapper forwards its arguments and observations directly to the internal implementation. The internal source uses specialized decimal and power-of-two paths. The byte-level model yields equivalent unsigned digits using quotient and remainder. The fixed base-36 example rejects uppercase, and native comparisons check the exact invalid-base panic text. Lean represents that panic as a flag.

Pinned native Go, Lean and the independent radix and buffer oracles agreed on 4,382 fixed rows and 20,000 rows per seed for 17, 2718 and 65537 on darwin/arm64. I replayed `go run ./difftest/strconv/integer-format` and five independent rows with `go run ./difftest/strconv/integer-format/review`. The group rejects twelve deliberately wrong observations across the two packages. Scope covers ordinary slice geometry and observable backing writes. Allocator-selected growth capacity and native 32-bit replay are outside this review. [Independent control](../../../difftest/strconv/integer-format/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
