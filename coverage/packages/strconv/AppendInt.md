# Independent review of `strconv.AppendInt`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Strconv/IntegerFormat.lean) · [Comparison](../../../difftest/strconv/integer-format/check.go)

Evidence SHA-256: `d481b61980bd3e5a15abbd95202bb7b80b0cd17ceb6440f092eac1fc759efabf`

Independent revalidation confirmed the general radix, sign, native-width and append theorems where applicable. All 64,382 Go and Lean profiles and the registered reviewer control passed.

## Independent review, 2026-11-28

An invalid radix on a negative input leaves a sign in the original backing when it fits. The control rejects validating first and coalescing both appends when the sign fits but the digits do not. The differential compared 4,382 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or forwarding relation. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `7e0603c297bd4fbcd1282a69cb224528eefc92648e4b36dabd90d529b3e94e2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c69e64e02f7138c039a375defd5a42305bfdec5b44224f7835dd1ad51b360c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad13c96860901d37233bdc7e00a0c53acd4de722f05b34e97c389a2a97b1a973`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `579429543d52d2cfe032530fc66499b5b90a6f6452abc78fdbe854c389cce1b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae1d5704afbfdd5f1e2e485b58813599f98249fef71ade614cb206e5ea972237`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a1cb71b57a7501726d223c2fdb74bb3b777bee877c24dae4d7492ff2d97bb68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cba97a71858f2ea76a72e4eedb8ed1d7055d60bbbe83f359cde0ebe93e399637`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a9777395f071363072d986c4c83c064e3547fe74caa6367d53dea6a784ed84c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42d9685622ade95f090471544d319c51aebc69c4837be2cfc34a1f31a1be3f6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b39ccc49cd69c4cc356653eb6c569da427551b12ab34e5629fead1aa879c6a33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e1dea8e90fdb3fa1d5e16c2acbe95576dc852507f54f2d3353fcaa682871c79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `767515467033168118cb77fc455783a3a0c7efdaa081d26be5d3f35fe9bf4f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05a7141b0a0bbe1967dc0147db76cd2cc11008378dbc40937f096058ca70d79d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3162a409428d9d4e9ae45ef32da9ab1b31f305475c8f19f2c2c883dd8171253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `538c6e2698041e62591bf1222aad5c31349dacbc8910bd7afe561c655a76eedc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ed830bfe2784ea39308665ed25ea0de9eccf28b080189939b34c5d66c3407e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e1eeba3e4639bb3e10ec4f1a30d9b711c67a6bfb2c38cfccb85b2d58f1aaec4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cffc4e81bb8be461c81b32a9494e995c521202ce58340d6a1f354600f0b1106`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c83a53df714172d69a191994426cf301244a1ac112541af766078df857519b91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5cab8c510d0c97694c39afbc9fa1496c12fc03c002bb3d3cf5c62c157cb4b61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b27a44d65b1613ed671fdf909a656318c3e25aaa0c39cc2ebb0b52a294a787e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c206be8fcb0495e00bfa7a0d66d89632c369e6f2c98db18b11d8b8ee6127c37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2b7c4efdff966e4c3cd28a20a8c4472253c978cf949f0a93dedd29f161baaab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a72bd6714d3001ece6550cc224471c781f21bb6830ae78d25fb9b84208dc5e46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53b67ac9c14c757a3ad84791f5f5c60977188385179eb95268c13bab3e744478`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5140b9255dd18d77648b1e7260aedd5d15d738475936c7c730c2b1cf3f43ac12`.

I reviewed evidence commit `148f1ba` against Go 1.27.0 `src/strconv/number.go` and its delegation to `internal/strconv`. The public wrapper forwards its arguments and observations directly to the internal implementation. The negative sign is appended before radix validation and before the digit append. A destination with one spare byte makes the sign observable through the old backing both when invalid radix panics and when the digits force growth.

Pinned native Go, Lean and the independent radix and buffer oracles agreed on 4,382 fixed rows and 20,000 rows per seed for 17, 2718 and 65537 on darwin/arm64. I replayed `go run ./difftest/strconv/integer-format` and five independent rows with `go run ./difftest/strconv/integer-format/review`. The group rejects twelve deliberately wrong observations across the two packages. Scope covers ordinary slice geometry and observable backing writes. Allocator-selected growth capacity and native 32-bit replay are outside this review. [Independent control](../../../difftest/strconv/integer-format/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
