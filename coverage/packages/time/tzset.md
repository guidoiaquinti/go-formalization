# Independent review of `time.tzset`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TZRules.lean) · [Comparison](../../../difftest/time/tz-rules/check.go)

Evidence SHA-256: `515ddb8ebc137652ef2b556145174a26a7a838d8cfaf026a920e5d16413c2199`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8afaefea167471565f26b75ca7c3125da03c616e8763256839c0513aa55a5cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbaad15a7eeb1ce7e5e026791d2c287e5c284dadbe897923e508f5845c748f36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31b0e7249db3d9a866ec51c968b111781377d5ba8100cd39afa843ac7b517ea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14c2f2766f653d42ea380c54dffaa313e3d515fa9ec6ffbcf1587a4b0d31743e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f91e808a74781151c5e843625c4b4ffe30ee3aac52b33f65d584195af93062f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2528170c466043ea2c1386e9afaabd875e91170c2119728db4b66e85a068b927`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb48b8695387f30853c78b4e4764cfaf39390a2b7c26035807dcdde6dc161b42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6e2e328859faacb342fad590e9b5d46ede168c38622879522aebea7f5424ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1ab58e5a400f1794c16adf352dc4739863b5ac8a3ac8cf2c52e97243d0c6dff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c39b2a3ad4293af349ff6345d5e96937f09f5eb9c36a8f148c72f20645aaa4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcd35de7298d17a88326f24ba6d5a7506cfbb9d3c1a5b50eebcd29933212a3f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37b8b74c6c1b5f5b0745f3133fa695fbf3e8457fa7ab7c148e7236f0e98c0eae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0d128245b1866bf5dee87e9748c9ae2392e218e7b612067188f37bdb7351c1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `302949bce6ee54afe07c0d139b65f227cb51a64316ff791da75b415726a3fea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f599286a39d11659c7835d1b5442b4b6cece8a62aff1e763cb2c3ff9523aa12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb678b6d6ff8f2437aad61d48cb93259d3225101945175ab4d25c01bb4f5cb2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b09474cd1119feedd14f278e6ab0edf75251d6c59b6c2658af5a99b765a5594a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `261792a8d3dfaa4bd6fa1733f1873cd4cae435cb4ee99db0a92ace555406b6bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `febf4ab3237569bd48916a23afa6607e3cda2fcd137196195cb131765ff0fa27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdbc0a87185ef52d84ba1cce6eea4a4639bd463f8b4ff68e8a9ce85a256357d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c5be53d362f21e84d89713d49680556ecae6c822ea0f18543b3289d95e0fd0c`.

Parses a zone extension and returns the selected name, UTC offset, interval and daylight flag. The pinned source distinguishes Julian, ordinal, and month-weekday rules. It retains the suffix, defaults omitted rule times, and selects transition intervals using signs and hemisphere ordering consistent with the native extension syntax.

Pinned Go 1.27.0 and compiled Lean agree on 15,360 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise a leap-day boundary, last-week clamping, a negative time, exact DST onset, and southern hemisphere ordering. The reviewer checks reject a changed result for each declaration. The claim covers functional extension rules, offset selection and reported intervals. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/tz-rules/review
```

Previous evidence digest: `6f32bc1b705c8625069563347f874d04bc9b703f3f2d2f27c20d978c98739169`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The parser handles default and explicit daylight rules, reversing the standard and daylight intervals for southern ordering and preserving returned bounds. Four independent fixture results distinguish incorrect selection. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 15,360 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `b8c7dff39fc7f05612ba639d5915f1805d41283c0de9f5fe4e35c18d6e9de2e6`.
