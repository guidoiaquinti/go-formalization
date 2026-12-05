# Independent review of `time.Duration.Minutes`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationNumeric.lean) · [Comparison](../../../difftest/time/duration-numeric/check.go)

Evidence SHA-256: `a156c18af9bcb0f3baded57a116dd8d801a820ff31aa3a54dad483b666e9ea25`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dffcee0a725aa2606aeaa8c8342d54496d3a61423be34b67bca3220dfea74d96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c407d80bea04074aa647fcf6c83a5f726affc6660a109cc80fa89e0f34ef52c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38375fb35483ebc628c7a5a0a68e593235f9a94b5dd0429a4c2cd856ee4253e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8765fe1fa8530697b9157e577efec9eb7d9c02ea98e9876f658fea8d64908e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc22b36d0d58705c393608b6a7762dd76b38f64d4a181ddfd71009c9a78c71fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ffa444945a8d8a5d652e7b1489befef08b0a17936366b6d42920c79ee09fd37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `332bffe6304ba0ea01401b66b3da9992c4cc9bcf836bc6085e0437ad6077ad77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75a13b23165d9e20d581ec3bacae0b30218806a29d70625e9608f721b8fa2176`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b83a53cf5c213fb2ed7a7771f334aa053a830db6fd2732ff47e575b8c003bdf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c39ec14368b090094bcfec5acd0fa74f8cedc8edb999b468f21500edcde93134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `519faa14284ea23742e0871ed3f62e1938ed97a520bab6e78fded9b52c48aa9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c848cf75b1f22d7135ce0ee84a0b3c67c76cf43ad6a5fe08c057ec765d54b59d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c4f06c91ed28a175c16c63594fe13baaf6d2c0e200aa7a1228e7b2e763d80c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f37d305278b6fff7de9d2ede72637f1f76364d0d03c207caa92a235b5db6f32f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a14671d776d3d1a266169e4810c21e2231a2fff70de6331418f6ec08d6c6b7c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83a674428c31fc2fce8a21613c28cc9588d4163e6860213ab3560cc81286af19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ae34548857cf6eedfa70545d9cefde8ee0b3c44ae76fc7f897abd2369681883`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68687b7e6b57beec3d3c5ed3ba613aa9bef00def7e05ef622e135bc48f3b6d06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c329ad394043427c7053ffe1961d48df768db136e1e12854c8920202a6db117`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c475aadffc2b6a98809200aace4c29d7cf12417f14609bb347f533d46bdff4ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `106e3ffffca43ced4371ecb745fbd607311979c4fbac1b6519dcdb996ca9f1b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21e3b1aeb1e07fd2d84b9a9b1e16c77bea3b5134076be0c48f481958eacc05c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eebb97022a3e339c6ff7e8b736a153a2d9838e0299838f18e45efd785defae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b6392ec7df1c8e662f1eb174ad4fd7c08c36d65585f99d74cc9ee848991d0a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9752c0e88952d2db17e93ed921d13d33dc89e0a97b6a42ff7576a061909a598c`.

I checked evidence commit `c98bc74` against pinned Go 1.27.0 `src/time/time.go`. Go splits the count into signed whole minutes and remainder before floating conversion and addition. The quotient, remainder and divisor are exactly representable in binary64 over the int64 domain. The theorem states the two-stage expression and the rational differential oracle checks exact rounding. At -814638300595526980 nanoseconds, converting the full input before dividing changes the binary64 result.

The direct pinned Go and Lean comparison and independent oracles passed 712 deterministic cases and 20,000 cases per seed using 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/time/duration-numeric`. Nine independently selected fixtures passed with `go run ./difftest/time/duration-numeric/review`, and twelve wrong observations across the group were rejected. The modeled input scope is signed int64 durations and divisors. [Independent control](../../../difftest/time/duration-numeric/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model splits the signed quotient and remainder by 60,000,000,000 before the binary64 operations. The literal control rejects dividing a single binary64 conversion of the entire input. The driver compares the exact raw float word. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 712 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `63152dac0a61113b840ae909625af224da84d0bd5f747e19408a7595ba10ded7`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
