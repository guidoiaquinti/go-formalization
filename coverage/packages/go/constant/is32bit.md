# Independent review of `go/constant.is32bit`

**Verdict: FAITHFUL**

The inclusive signed interval is from -2^31 through 2^31-1. Controls cover both endpoints and their immediate outside neighbors. An unsigned-fit or symmetric-magnitude rule disagrees at these boundaries.

The author scope covers signed int64 words and canonical arbitrary-precision integers. Nil internal pointers are exercised for rendering only. Storage and allocation internals are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 336 fixed cases and 60,000 seeded cases at seeds 17, 2718 and 65537 on darwin/arm64. Eleven independent controls passed, including signed width transitions, multiword rendering and the final accepted and first rejected magnitude bit lengths.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer-render/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/IntegerRender.lean) · [Comparison](../../../../difftest/go/constant/integer-render/check.go)

Evidence SHA-256: `8f801c3440ee0420629fa6fcc72bab5e49558d010a2b39b6f8a9c500dbbe8c90`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `8befd701cebdf9f0fdf0f58e140bcf649c7c9419a3a6f8021abfdb80005dafd6`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `c470085ed66d7e783f374694f4a730242ba52c26ec1cb190b37a860febd75607`.

The source compares both inclusive endpoints of the signed 32-bit interval. The Lean predicate has the same bounds and proves the positive transition.

The current replay passed 336 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. Admitting one past MaxInt32 failed a fixed fixture.

Previous fingerprint `c282299202130c408289c73f62aacb0a3388c595e5ee096065d24a02c0a76e0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45c66fed2d1504a550eebb488a14aacf6ef3c83172228ea576a50f239af9aa42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9f1f46f976bd9687fe758cfed3ea010e70fb9f109e06d7a2e086fc56d53d0d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70dfe98dc203e1dba4634456b369b4d93bad58829c0eb8f8049de9c0d813fc0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cae1e087d1bc17d596bb5660d59ddbc471e991baa88108bbdacd5ce135c02ada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ada999213b35f866c6d3eae1ccc0e817939d9650bbb9a154aa2d57a80419f961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54712fd3c21b816444c343ea58d80a1f9e360fec3e6fdd31ef140b275e2d82c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e99119e7114938c093c06b10967bf3a0eeae53da6dc2b63a287a64fc2afd3d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da9e6957f89338286277bf97240bdff0c4a5885cd7873f857ddcaf93a616f8b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8d0bb7f705dc343f556fc72a445b7507d716c5991457f53057f84cbfc260862`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a94229bf09c5f3571c88bca7aa12022fbfea5fad2ef9063c8ecd0388b59d2bc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ad01f71e75d7341fb7079e149e2a21c0f346d395a981a17f125e440635f32a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `375a656c15a63b8337dff907212daff4d7c74ab0de643d6fc72b2a586d3f470a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a129dba5196b588f27f5c3a15837bc4f37f80cb668f855ec7d836326af51e672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `128ae0ae3e7fcf1d8582c52e42496e2fd719efd462f4f7e32713157ffd284c2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f86e23f41022609ddd64b6a891a811ab44f14999eb5a7d5c2d7d1117f84b4dc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9adea03991548f9ec68340dac413c8fa6c599c4b8237ecf0c7ddd1d5aeb72597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0a9b916d46315a824b3bdec3a96c961ea0741612b29135a657176706e48ff14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42886c1c96da4765539cae8df5cad915a1d5d9d52a5301b7c0fd9180027c9aa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46aff8ff810392586897772c9d663fe1535642e72eca4ae3b550c9cb72b3ec0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `872a95b73abd755deb3723a916b59accc913f8e9a73ac6a4b4500501ed0f03a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d37585c1f54f7569f4eb4c8101a2f56272865a713005bfa637a23a1aa38a73a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `434fea4095e18bda7a15600f7917f5b753d056cc67faa5b683f813f105c83afd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4153ba265a5e95ae84ea3fcd47fcabc579c93fc68ca41d91b9074a45e6df772d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f75949775872da12b65e282630871e5ed065633465e6fea6954866a8a7d670f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
