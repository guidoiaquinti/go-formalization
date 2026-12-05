# Independent review of `internal/strconv.AppendUint`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Strconv/IntegerFormat.lean) · [Comparison](../../../../difftest/strconv/integer-format/check.go)

Evidence SHA-256: `30df4fd1d9e2336f4a4a132b6779ce5b4706474fe99dc68f8430cc904b35bad4`

Independent revalidation checked the general internal theorem against the pinned source. All 64,382 direct native observations and the registered reviewer control passed on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537.

## Independent review, 2026-11-28

The control rejects an altered base-36 append result and the driver observes the original backing on invalid radix. The differential compared 4,382 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or forwarding relation. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `cdbac9bbd9291bbcce72b8c68b9a3f008986c081006bdfd122b993273897253a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13459d2aca4ee91626bcdbff6f8e2b8ac125bd46dcab8690e0b0bc347e0bcd33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ab03c033f3ae56467f5435c53433be75848a1321deceda07492f60c954a8718`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab2d2b103e8c0ee0a1b3ccd8663ca392d672dc0f3ab066b6ef1579f888ca202d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eb90390b88cd79c3efe21dd3383b7d4f57653376ec83e754b70815171959ee7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccc6d1b3a572fdf74e456f83188406a50b0bbdffb95482f8682450abad75d927`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2851b7a6cc3fe9f3f468884897537ed310a5a6a41ab218345bcaab3451b74fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5189e7234fd190439cda5c2cd7d3218c2c133d050c6d9fa61ea344ba7f7afdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c1dbcf23c10995712f5df227ec333bf1e29452dd3c43c2c1c5f5c892f73de95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a0e7b115a0cd21c87a94b788ac965d9cb8ede6799c807ac46c4c002f2b51121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b054af97c17d63421b1e36a1b419dbf7591a2836465fb0dc97ed7a1431ff5d99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d18458686d7c6e3d4e16c34b8f902a68dea03bd1e248ee2757a3c7712d08d94f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f047bf0c8561936ee4df6c85ff974340fba31711e05c17e077dd9a976aafd95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25a29a6b318a68cdfbe847c761ed08afbf7e86aa1951513fbfb96165405532c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70e80ba25f8c58b7f0a0d50deb9b834a91994ac57954520343135e5945a96ca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba135fb1c0ec2dcb4219c4e04826809314e7c825dd9028366dd05eb98311d834`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86938c69c02455a6b01008a8dba369aa5ba7caf7033b897f10dc842510741436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d0989618547eff9d1baf68d923a712bb18039d98c2d9e344860e7ab32593e24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c4518e4f76c23f3024769744012a396a5c425a320600c1db4072a76ad8bc368`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c161fc4e30ad0bfcb84bc13463662a02e566a5ab20b206fe11af9244a6f679c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `245de41becddb0236e420b8dd5c2511e71c1b0ee6487a5336abd904541bcc346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6744e9318286da6a1be7e567ab442c61c40fdb36b6e889d27db660706ba1d498`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9d1a6a623cfad53d3a55db2ae79242090a25ff510cb8faeb5649859d76cb5e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11bca55b2025fdd34583b4197671913778b3ab9604a8a74214dba8620cac42c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `672f97a0588cb9a0c78075f702fc6384b1aff44cf383b9df18b61bb7209b6919`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e82bafade532505eefeeadb503c30a5f740bf819649e433efdf06b938c427d0a`.

I reviewed evidence commit `148f1ba` against Go 1.27.0 `src/internal/strconv/itoa.go`. The digits are appended in a single operation. With spare capacity, the control checks use of the original destination and preservation of trailing bytes beyond the appended text. On an invalid radix the destination remains unchanged.

Pinned native Go, Lean and the independent radix and buffer oracles agreed on 4,382 fixed rows and 20,000 rows per seed for 17, 2718 and 65537 on darwin/arm64. I replayed `go run ./difftest/strconv/integer-format` and five independent rows with `go run ./difftest/strconv/integer-format/review`. The group rejects twelve deliberately wrong observations across the two packages. Scope covers ordinary slice geometry and observable backing writes. Allocator-selected growth capacity and native 32-bit replay are outside this review. [Independent control](../../../../difftest/strconv/integer-format/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
