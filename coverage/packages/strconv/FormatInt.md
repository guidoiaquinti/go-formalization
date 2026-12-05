# Independent review of `strconv.FormatInt`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Strconv/IntegerFormat.lean) · [Comparison](../../../difftest/strconv/integer-format/check.go)

Evidence SHA-256: `2b139f172e2349e5e6b9efcd753b248a99c143fe46b77e86781da232104f4728`

Independent revalidation confirmed the general radix, sign, native-width and append theorems where applicable. All 64,382 Go and Lean profiles and the registered reviewer control passed.

## Independent review, 2026-11-28

The signed minimum fixture rejects dropping the sign from its hexadecimal representation. The differential compared 4,382 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or forwarding relation. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `2ae5100a650de4514dbf0e0c1319632f05a33f5c334c8676b96e37b2287bb06b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d984f4fd49708da644d9d3d47c318825906963ec29360ba7281b3d86ba2358c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45a498cd8513b5b161eac993172dbbe64e49f6a7fafe236befdb6737fb490818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6691c937daa98b6f4d67542dcf5c798220daef60fb7ce2e428dbc09a43c7905f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a7d779e81516a682656ad62592dd742c70534d51e4e5be46ea4e68d041d3d93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c48eb2a0d086baac8162a9264f4475379c78c135eaa3c4e02bf0bfdfd76e534`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ce6f33ba59bb95573a70e989b33da2a1ca2c9325dcffae9c59434b241af4931`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58ff936bc9e12e6e1dce0fe832ba5e83880d2237bbdac7d49cfc26fd9e52e6c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c79d8ad6feb31f3f0b64b878d2eaa57347ceaa506df766be878c1cad8b01acee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `782265fd93e2366b61ac4fcd830d224088c9767df74c552dd9b05e84680a885e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9815937eb28c74f7cf1b98bcbc755abd4ab60181319065519f5c390414b1f10d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ee75c915ad7e9b0f854dd75af4c811c2415a79ecb6ab54022728aa1fb062722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `effdfecd528d524c3a02af308ed921eb1ca0ea845885ce3ddd3565fdf9ad5ee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `481ecbc3ce6909960f0a56e46161017f27317b33731728e3184d5ae637c5b167`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93c5e84b2a6188ec0608eedefcebc5d7d42f0ff1c8590563a5f0e873e1be09f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33f7354cb80d8043ed61c9d61487583b3185855b22bf679bde4aba75e8c1d819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cf831d42c08cda6c3f46605ed916d750035ffdd9d9f74b63812157e5c94fe36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef41bea743911e7d439ee7ec2addda73e39c9e4d28485f01b53044df0f64adda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5aee529dfeb827c0c3b8eb24295537eda016d66d578dba08fce0066a2a48d03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74875b1f91d7daee2f4b4e625a4512234bb44f0beb1f8076cfd20d1fe5556acb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccaece0a30a9ab790c59dbb814fbc85dd749272aefd3088ff0359b8300b02fa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79c3b5672643fda7cce61425bbd1ab8787e98110f68ec7b2ef44af0f37faff4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9974e48ce843ee96d009a198dbe329f4a92735f43043ed73cab87384d4991a5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `470041021068d3274981de7847c9f7e89116f1838ca46bc9fc45f10431ae75e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b7643c39ce7485eeb463d01298d5b4ad2a117c6665ac2896dc45a2a2f62a4ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c71918f5cb9563dbde1bb465145238456b3fb1c188c7f79f5eeb022052df229`.

I reviewed evidence commit `148f1ba` against Go 1.27.0 `src/strconv/number.go` and its delegation to `internal/strconv`. The public wrapper forwards its arguments and observations directly to the internal implementation. The positive magnitude fits in an unsigned word even for the minimum signed input. The byte-level model preserves its leading minus sign and native tests compare the exact pinned invalid-base panic text. Lean represents that panic as a flag.

Pinned native Go, Lean and the independent radix and buffer oracles agreed on 4,382 fixed rows and 20,000 rows per seed for 17, 2718 and 65537 on darwin/arm64. I replayed `go run ./difftest/strconv/integer-format` and five independent rows with `go run ./difftest/strconv/integer-format/review`. The group rejects twelve deliberately wrong observations across the two packages. Scope covers ordinary slice geometry and observable backing writes. Allocator-selected growth capacity and native 32-bit replay are outside this review. [Independent control](../../../difftest/strconv/integer-format/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
