# Independent review of `time.tzsetRule`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TZRules.lean) · [Comparison](../../../difftest/time/tz-rules/check.go)

Evidence SHA-256: `d6e077453db0f27f72040c3d6d28088a48884a525a90040816fadf9fe71dc5fc`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19056705a4336da6f3ed188e4f0e137220003f1e9f5a0066ba330ca3ca1f9078`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c67a97acfe4657ec5d0aebf1aee65eeac764ac790f5037ce2565e42b00210297`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4ccbd8bf8bfe06cd220601883147ad057737d9a571d8a0464cecb0bc73643d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf0abac1491247fb1a273ddf1caf724880a769d330b2189da6c9c481720da671`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24befc3fdc45c59461359b25125002c03e9412bdac5178057b4217197d0245ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62b35d3662bc9c767ebc52bde1d1bc41546511fd6738f5a20f291390d7ae2eb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9432f9b45e05ca7442d5eb93787349241213310ad5a92cfc4fa7cc667ec19cec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `774437311a95469c57bf56bc139ab8d9927b99f55af4d2915d2f148837cf03d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5090b69ecc1ec6334d40530fc9a9165a07649943fcc4d18a29c347a6b945605f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4432ba083c4d1f733475190b7a4381df21477b2e5cf16042b6b09105bc83f8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7df1585f353d9a6e579aa7f4b39e25c83d16907f4f2a127f542ec6224afddfcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d3fa115212606975ea94fbf2df1d9d48c8527a288492fec4708208e9b32360d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbd052baaabf61957c5839c03619afd37d15284e24aa4a1f8469b20ddeb7a735`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dc244a10fac12630ead329a060862d7310461f098ca442d9a09b9167ba91ec5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f35259501901e784dc0cbc5e59b3e0bcbd3ffc04360adeb12a0172ebbaa1d01b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `227a9209307f9537bbf801b0cf19d72037edae7bd4bd69a8338a4ee23d8a99bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12729fce10a9292b6f7fd578a728c7e920a3d7f671c6500b9f09f840248674fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d7c7c0ecdbf7beb72cefa930938ea21938fa8744b4ee94010ed228fde713b96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e3f7397de92385c5454b6b4c4c370e2d03142834f7e327778dd11ae4bb855ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8969e4a93acf1efd4b6d7c702b1919c0fc669b26e835ee3412eb513cd604ef8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03ac52bbe574fcbc9922d22e676d3f3e37c57ba4f92b5c5a6585556f53d3f594`.

Reads Julian, ordinal and month-weekday rules, defaulting transition time or parsing an explicit offset. The pinned source distinguishes Julian, ordinal, and month-weekday rules. It retains the suffix, defaults omitted rule times, and selects transition intervals using signs and hemisphere ordering consistent with the native extension syntax.

Pinned Go 1.27.0 and compiled Lean agree on 15,360 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise a leap-day boundary, last-week clamping, a negative time, exact DST onset, and southern hemisphere ordering. The reviewer checks reject a changed result for each declaration. The claim covers functional extension rules, offset selection and reported intervals. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/tz-rules/review
```

Previous evidence digest: `6c493c5c663ef21778369e772362140932c03732da59481ecf33bdad099ae90d`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model distinguishes Julian, ordinal and month-weekday fields, with a default 02:00 transition and an optional explicit offset. The independent fixture set rejects three altered rule outcomes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 15,360 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `0f8e033bc8caae78b0940bcc8ca806b94efdc3f904145ddc8ea8f8749073d725`.
