# Independent review of `net/url.splitHostPort`

**Verdict: FAITHFUL**

Evidence SHA-256: `e96ab6e5d821c0f077ce6cb2caa37e2a8ff466bf3836e3d34779f3a2f4aafeb9`

Go finds the last colon, splits only if its suffix is a valid optional port, and then independently strips an enclosing bracket pair. The Lean model follows both conditions and makes no address-validity claim.

The current replay passed 66,608 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. Splitting at an earlier colon failed the bracket-and-two-colon fixture.

Previous fingerprint `22a1bccedfe98d5acecbb08358b29aa2450fc2b9c15eeb04af28d9291333866f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e99c04cbfc1a9e4f1a0059a1627c809e41565f535a0bbc73acd73cd7578b28e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a03f0ead3e15687926a3b54844bbccb9fdf78aac525fd9b752ceddf0c1dd1418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac7f5509b6e7f506c0bd20e399e259018961558bc46f8094806d5b572bcd8523`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62cbc1f66085d955010080d0993b8106d98229362d37f6f4f5471d1e91b44d38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `461f1ad696908a7ffad2d0453e8f43f7829b7da02deff3c08d153877b57a847e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd40944e5297b366a661634ef7212523bc7e5675317e2c7fa5427bf4ec659f70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6488a30d099d5fc9b8ed80623dbc895aac934aca3fa3a6bd65e913a8c6b2f1f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e183eb63639eff5979c6baca49cfe698b66127e4e383155aebccf4e0026f06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b613cd571277fee86aa5e354d29dfd26e8cfc9199903fb8cc349192efcc019aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a507d4d7a4f30781823bb122988c0a44d319fa68df12f38bc5b848a96838fc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2ca094e910b18fb3367f1c44062fa4fd36d68ac001c7a68bd99433366c42642`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bfbe3c3a693aa537850d41c978e3d25690df5466622335c26518cfa238898e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80980210f4dcfb62bbd3a3cfdf7ded2b56e36a51c8f9775ebe82f9450e02533e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be717798291fc3943cf5f226663731d5dd48a12ae5036f8fb723b8b2344bd346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87ac5ad6c7dcac3f0cab6140ae15e64ac3c1aeff469d660fccd3ab4c1c4ef225`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37838eb74248d3fd309bc34652e3cee8ab1767f8c5212c6c571eb80094877445`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3586ea05fd1915d46cfde0bac031402f8c907b490ba18005c7baa1c0b6ca309b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f172a15422f8ab5689d633cf096cf9da7b15962c6852814f50a5796d516235f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb12041bd0283c6cfd051b79f2c28003cfda5765fcd84f75865ce07525a5ea0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `237a91e3e689925865d8022dec50c5ec2fc51962f18cfa86efa0d64f5e9af8e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af72e194f821efdd4b2413a70ef53b8b164bac9c1bf2047e377676ade69998a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d4fe629749f4e84c4632ba4f78ba9fb549acfeb8e12c4644b48ca9e7e581102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `579550a5dd02de276b464cb11043b54aecddefa42b3b710689850c80eb5b7822`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0040480af7c16c836695a212dd22144170e37e39fc93d3fa373e31b89a8f884`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a082ffea065d4454c079b000902ed1d6cb580bb0311fea2e0d9c35710f791bc3`.

Uses the last colon with a valid suffix. The controls distinguish invalid suffix retention, earlier versus last delimiter, and stripping brackets after a successful split. Pinned native Go 1.27.0 and Lean agreed on 126,608 author inputs, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Net/Url/Lexical.lean) · [Comparison](../../../difftest/net/url/lexical/check.go)

The independent replay, `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/lexical/review`, passed 11 native and Lean fixtures and rejected 12 altered outcomes across the group. The scope uses feasible raw byte strings and excludes allocation and concurrency. [Reviewer control](../../../difftest/net/url/lexical/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
