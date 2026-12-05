# Independent review of `strconv.Itoa`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Strconv/IntegerFormat.lean) · [Comparison](../../../difftest/strconv/integer-format/check.go)

Evidence SHA-256: `260c928d307c8d05a6bc460c1b8ecb83b1576d627f711a742542bcfe4c03a296`

Independent revalidation confirmed the general radix, sign, native-width and append theorems where applicable. All 64,382 Go and Lean profiles and the registered reviewer control passed.

## Independent review, 2026-11-28

The direct native call exercised a 64-bit int on this host. The fixture with decimal 35 rejects a hexadecimal rendering. The differential compared 4,382 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or forwarding relation. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `9124efb34a38efa9fe6fc35f73e70a6eea717b54b49320ee89a315d68f569bcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cc50e3affc3920ef7e596e9283840510f4e50882b0b95cffa383e045e0890a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8607b8b45b9d54381823f3dbe48602c347c47b72a1be9f935046c70eb77b63a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4edadba49d01f8f74e8e3f73517e8a30fa8640ce9e3bff5cae29ecdc0163e271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa8c85acf829f2d147939b4d26380cdbd9990cc99d5482222d978d2c59b83242`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b57b4b0087610a310f26c050242db492ffe80507b5a7efb74a24825b1905ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4680701847f04161da47ef462105198bd3eea0468f0c59e7052f342e288636b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0f79c991ea788723bd1c21dd9f7a45c39456a8d9e7c2e870b97eccf4152c210`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `228f60452e7a141feae6f50f57091ec9c7c7908c978166925fe0e1262afe7652`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52d52bb06f94b606e2cd3dd2a5e827128c156b54986dae5ddb05e2d3bea35ffb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b812aadc817dd7e1a7376b39494bb965b567727008d98142f20bc8a1df676d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76c079a0d5636416ef514c4e5b6b35dc2491e67c1425b0ebeccdaba0237ba16e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71e17b30ffe267793ee5a89806cbb6235c5b59e073a202ee913ae709f81e8c6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a56388e1873cd3f3a89f0b7d8ba1d6b271e8cc21ec14c64c69ab358c805eb46d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d8847fa8dfab27d33a7c810ee7915464bbddd371080521c9717ee7f141ad6b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53cf63f583f6d72fdea92173d65f9adfdf4506b56274a6fba1645d7661763ea1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf2e5b55fd77d81deda55ccfb45959654b656dab8602b3c58e6f2ad003763598`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84560534c4c07a02706a4314de3d3ed2a4887b406f336ed58165377237f332ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e9cd4f62d0d8fe68b35451e77d1e646bceae1242da81812f6a641025f6e1e2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99dc0e93733923cc6d3bef0570eee97211f8a3272a58a46d7ab24cf0bbfef6b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b619886ad47b01bcb28af0c76310f85ba288c37f2e4f40b7f52534dd2bfb1a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd40fa2a21ec7c8094542d491b30a6c7bc7e70749cbca04204fbb82c4666c1c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cb304f8a931cd602c8b84f00bfeeaa2e4db89876dd5b7af8a677a301005b9ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `025fb64858e251fc907e743d97327af03170db38a5d62a4c3f81659589612049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d1bed982ce3239789e1d040b15b1a1c2a52d48ed9166f1a72730cb10586389a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83388525c1f596bb7370769a9a48f5d7f6ab26c3a2e58a40a0872449769fb1f8`.

I reviewed evidence commit `148f1ba` against Go 1.27.0 `src/strconv/number.go` and its delegation to `internal/strconv`. The public wrapper forwards its arguments and observations directly to the internal implementation. The conversion extends a signed native-width integer to int64 and formats it in decimal. The review uses 0xffffffff to distinguish the 32- and 64-bit interpretations when replayed at those widths. Native replay here was at 64 bits.

Pinned native Go, Lean and the independent radix and buffer oracles agreed on 4,382 fixed rows and 20,000 rows per seed for 17, 2718 and 65537 on darwin/arm64. I replayed `go run ./difftest/strconv/integer-format` and five independent rows with `go run ./difftest/strconv/integer-format/review`. The group rejects twelve deliberately wrong observations across the two packages. Scope covers ordinary slice geometry and observable backing writes. Allocator-selected growth capacity and native 32-bit replay are outside this review. [Independent control](../../../difftest/strconv/integer-format/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
