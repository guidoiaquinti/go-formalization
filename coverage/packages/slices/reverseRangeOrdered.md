# Independent review of `slices.reverseRangeOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/ReverseRange.lean) · [Comparison](../../../difftest/slices/reverse-range/check.go)

Evidence SHA-256: `2a644d75cb6d823210f50c50b4a5f125a6e33d545fadde81d84eb45bf9b516eb`

## Independent review, 2026-11-28

The ordered entry point reverses only the successive paired indices in the half-open subrange. The new control computes the backing if the upper bound were included and verifies that it differs, including at the adjacent protected cell. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `4e7b9bdf7d4aada0f61e94d7923cf5a983890c6871a18a67ce004a8763f9f378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97644f1f57e2548eb0dea23990f024fa8413ceb946efb2bcdc9ce773dbf26c1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a36ea8fbe032e5536db49f43f6358ac46bec42ca3647730c84e73488bfbd3b60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bef8dcf91ff829d8b332715db0866e708ae1829946fa845330137588c468a78c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bd3e8216eea6f9dda5b940a2882974d87e8e92697d969820ddc3170326a37e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc68aedae8d8a8b08b4f3efaaf9b4d3252f106b1961ad54383b755354d4284bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cff758706b81d6d1b9c1952838e962fd39d4736d4420325e841a12f5d353bd68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8428e7f3b74a2628b05772c5530256ddd9d0e0db3753ec645898c9c7e43f3e92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31cab01b1d2ef66773affd6766eb681ff371584ad7bef5d8021b408472e1448a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9fa0dc81650f002255a8700acc019008989ac0f534de36f1f97447a1a36086d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bacfa97500786712dac1f1b49f521cda2b45cbeb4c8ca2533b74962621b3025a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33903ddeb470484d8a182b88459e6a4b91f57290f9684e6c66ef257f881fe8d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `603f57597cad537fd1bba0af6e54f05946787d948c15bd27aab5dde1a9d9cea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `845d3de9a892169a0155e38d4ac0b8b9a5138a9e4ddcab73a7dc754109b2768b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b28dabb78faec7903f0832ebeade071781190f7ba3a58ebc46bb4816c1a13934`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c1237cef1c9705a3d19147e48db9a172637ff2f851f32a633f4d80adbe0ce7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e87336a9b7af13f3c538a7c0d252cdf38b64aae51f61b1e80a6da5a50791d165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31bcaef94627a1862592ea1bb7a5eb4dc30959f34dd47e59b4b7dc733ad61c20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b056a719ee20caa575e4e4411a9d607d8f2df61e54f1d9a539cab7f9c9abf1aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b2e9345ae3c9e1e8e16439271748c56d40001c5b085c385d94386f71c17a427`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74d31669bacdd3a8612ff94609569f4ce625521b1bc9cfee51eeb8afc35f46fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `654b77e3ad58c80894a8c8886844ad2f08db9c22da8aa9c48e03625f70547bca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ce23bd23e47ef6e61c8e445d7b208dd573bd1368a750d777bf1cc90a907221b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `963da30ddf0f563a0e3c5fa6a5a5a81e37feee4134fb8bd4e55718ae967afdef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44d83f231253288c34e59d8c510e26d39bfdfa00af71d42e8ec35ef6c9dc59ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9995f39877576ec2b28d57c9457015398c79cd6fcd244365af8e202a443ef4b6`.

I reviewed evidence commit `33f8c9f` against the Go 1.27.0 implementation. The pinned loop swaps positions starting at `a` and `b - 1` and advances inward. For legal half-open ranges its swaps give precisely the reflected subrange in Lean. The prefix and suffix preserve every other cell, including spare backing cells. The optional backing representation preserves nil and nonnil empty slices. The comparator implementation has the same swaps and never evaluates its comparator. Lean proves the two modeled variants agree and that changing the comparator leaves the result unchanged.

My replay passed 574 boundary rows and 20,000 per seed 17, 2718, and 65537 against the pinned private Go declarations and Lean. Six independent literal fixtures also passed both, covering odd and even interior reversals, an exclusive endpoint with populated spare storage, singleton and empty ranges, nilness, and a panic-on-call comparator. Those fixtures distinguish inclusive endpoints and full-slice reversal. The registered scope covers legal bounds and sequential access, with native comparisons instantiated at `int`. [Independent control](../../../difftest/slices/reverse-range/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
