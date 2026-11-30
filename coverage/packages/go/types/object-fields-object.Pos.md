# Independent review of `go/types.object.Pos`

**Verdict: FAITHFUL**

Evidence SHA-256: `376820a43aace8d93151acfe4c703bded1b6e1adaee926ceeeb1eee95d703a9a`

The current Go 1.27.0 darwin/arm64 replay passed 61,080 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 4, 4, 4, 3, 4, 2, 2, 3, 2]. The direct overlay checks the exact fields, preservation after setters, and assertion order for zero object order.

Previous fingerprint `56b7641f1eb9aa35844037131a59d6941d8fcd455aab1007a4d3bef17de3c64b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7521af4998d244b53062ea8ca022dbda21693268dcbe50b7e785ee5a02ec35bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3888ddfe5f5756dc064d630107c8d3dbf392ecc740dd1f9b7479f41591ded4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e0977fb44f49f16ebb2cdf704d943eae76a2aaba32dfb1b6a136b1040c8d70f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `427ea68029fc6697316864d985966599f726d9234ac8eceabcf84e0b9dd316c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3017fec0b9daa11dc4709f20475edd45e8ceeca11f911eae0e5d4a4571e6fcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aad174aedb0e4c9e49a7bc7c8d6e1a03529da5b8008a937d592006ecd7d8311`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91dd443559d33330a777fc8fe920cadfecc447d2d3bbc7ee522f5eab34d44a42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5cbe42c7c89b0b39ac7ec2a4868272a8f26a2e6989b2c371d16a1d329f0142a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9e595df04390a0071301955f8f60b96e9a9d19fcaf5cb6236ff997b894fe96d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b69281d670be734ef58b8043b93e8a77e910fae32531dd56ff694d84bd4627e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feed97cd52492ab73bf173c93d51fba0cf2adf87716210692c5b0310253c424e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d0df5e407e92445dc11892a1ca44e866b46e53e5d518fcf892790f302ea7778`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd54ec0a2e887af5f2afffd8815631072fdcd55b3e8d9c416c2fcbfda530569e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db4ef618edd3890ee748908097ebab7b09bbd4aab7b18dfdac5ddf0d757f8229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9b652b5f677a2c0c9f758ef794079e76962404200c291cad9e9e9fa8b873b23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4485923f21f9f9233d6d0f2397e3223a149665aa7730fa39b65f18424c55fc45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b33c3d9daad1225137917ad245403250bf833b16314f793a54cc482374d3cef5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf333a5534f97f8040cd43a661df1777e0dd4a09dbf54cd582260a5a12d080a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6235c09e1f72e23d59c0cae47bc4f15ac5144726dd436e48151f1be1e39ace5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f43ef994f0694a37bf6d5116e62e8c49087cd7be551cd192bc866658ba8dc309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91c58c31f783b237ba8f422af3bd955b9ce93b6bbab517b619baf9f11be3d7ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d40721631c61a00a19fdc9b02d5183d7d3e6480662eb56605b6c461362d25453`.

The returned token position reproduces the signed native word, including positions different from the scope position.

I reviewed Go 1.27.0's pinned `src/go/types/object.go` and replayed `go run ./difftest/go/types/object-fields` on darwin/arm64. The pinned Go and Lean comparison passed 1,080 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-fields/review` checks four fixed Go and Lean rows with literal expected outcomes. The mutant for this declaration fails 4 of them. Lean represents pointer and interface identities as tokens. The evidence covers native word positions and full-width orders, with assertion source locations and concurrent state changes outside scope.
