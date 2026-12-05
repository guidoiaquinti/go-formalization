# Independent review of `internal/strconv.FormatInt`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Strconv/IntegerFormat.lean) · [Comparison](../../../../difftest/strconv/integer-format/check.go)

Evidence SHA-256: `8d3c5c04bc64c694264358f57476394af85e58ae56e2d104301e8257418ac9af`

Independent revalidation checked the general internal theorem against the pinned source. All 64,382 direct native observations and the registered reviewer control passed on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537.

## Independent review, 2026-11-28

The signed minimum fixture rejects dropping the sign from its hexadecimal representation. The differential compared 4,382 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or forwarding relation. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `29ad20917beb2fb2bccf2dc543db1b36c0cfb70ff993a404a1567fcf762c344f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f477928c646bdd6a8358b15e30de7f8ef8746fd750ae7d1c175ae58bbcdf65ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `540b532a01a77a2d76a1e5547b0a5750db3dd86d2120bfbf1dc2197f51dbe50f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef1cd1f5213e5ae141e1482df31d86125cedddc00d3fec4040a2c9242946c6cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `889e2b234fe15a8431fea789aa20d0a532de46f3fd11d4d9f59602911b74a84d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32e2448aecebb0da6afaf5555f46cbbf20a19a4ff47e851347b6b9e0cf231786`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbbd280a68d15958439f7b079d3b8c70e56d903ea58617be1444a9146886a929`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2d8ea2dee7452733eed6ff6e5d379820d70e29c0d41c7d58a7a2861b2028632`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `163a851d7a4149c8b619ef95e7872d4f4197f8a08ba5deb099124ecfad2f0cae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0189ead4cfb699b2f5b79e297dd5c14f4ca53566c075ccd86950d51fff7c54de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afabf27c58d4d0186b7e3574b0f193f35b261c0319c015c81e099c5cd37383d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d2b315a6e76f8f61a376989551b7a1594edf8fefbca1858e94bcedad8e30760`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77b5c4c07e5b83e93cbac90cef1bdeff4cf1fa6e60481f7a628f9c2060a9f417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa1833312e6106bcd7bfc2302c408402a20a33c145673ced35f3e799c155e5bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `270efa0f55260399f8bfeca39a906e238dec17edb2c8d62fc9f15bd269fbfd80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `180737d625f44f3df97f11e86f2b66249656ddaa9109e1d62a46c890ecdc94e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5686c31d2a16c0e1c7c2b538b444b61826149bf61ee1a8ce5fc71216c3ccbadc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa4c95d5ae5df913775500f2934061b3c71db8cd6749fd6cf9acff0762bf5418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34fb0ddad50bd74a111720dd7109d917e391f65e99c951eb219a6c1d68ed59d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13343e56af1f90e64474062a66c0adb1c08d5d52e5b4c7c77c22131554f34cee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b80e05f9a957aca176082996b7ea05f1ed977b99b825a1f930318a8376f26ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df424ae7475505731718f6eedc75fa4f75941776bdef342ed799dcc0a2e297e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c921d539ee0ff9017005e64b5da582881eacf6b64b765bcd4e85db5200ef42c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a932d5b2a3bb2b003f66e4cc8c84c8633545410035b5bbe1a4c9bcb7cf27d43c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `612382b806251ad4980495e028e9a250880a793fe6f7924b75d5813c2649a9e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58f5a2c67aa2e52a038dbb2c2fc6bdd2015b7c3f162c97c4488d78f23ee11637`.

I reviewed evidence commit `148f1ba` against Go 1.27.0 `src/internal/strconv/itoa.go`. The positive magnitude fits in an unsigned word even for the minimum signed input. The byte-level model preserves its leading minus sign and native tests compare the exact pinned invalid-base panic text. Lean represents that panic as a flag.

Pinned native Go, Lean and the independent radix and buffer oracles agreed on 4,382 fixed rows and 20,000 rows per seed for 17, 2718 and 65537 on darwin/arm64. I replayed `go run ./difftest/strconv/integer-format` and five independent rows with `go run ./difftest/strconv/integer-format/review`. The group rejects twelve deliberately wrong observations across the two packages. Scope covers ordinary slice geometry and observable backing writes. Allocator-selected growth capacity and native 32-bit replay are outside this review. [Independent control](../../../../difftest/strconv/integer-format/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
