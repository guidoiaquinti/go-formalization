# Independent review of `time.tzruleTime`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TZRules.lean) · [Comparison](../../../difftest/time/tz-rules/check.go)

Evidence SHA-256: `174875cbd2081ee3f16b8290f8c9aa10d37d9ca8086e19949fcd857824f9ebe9`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c907f957f09957d47fc107d9757529f24f9d8c411c159d32d020066e98d38e85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7cd7928c561927783e96d942394a7996d14045c90e27ea9cdbde9c145437d46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a77ad7efe2f2cdf2dcc75df1970a814f1c2f91fac8266aee3bfe89ddffe0f4e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87b9fb85ccc24114df3511744354024d3ba3e76e7524cc133ec21fdbdac64edc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0b899814e5358d12f60562d93ffbb5f0c4946d14dcebf720f6e2f44b1458785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `218c81ab277df8fb37db5f02a7856c15a6c026d1a87eeb40875e81a5ca46582d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02a6a821ab989d1fa78fc38ef524b9421897cbcde4a436383f339ffc05e6e2a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b88abc502e19cdbbf558d61df17002ebaac962c90a3181f2a979ffa59486e58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b6cf0eee6e1e3fedaec301e212a637828a4026593a721558aaeafd32b825986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df07829aa1982a2e90b1ad27cc579e1bc51c7a794cde5a5e0c91e0f2539361ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4e31e8be71b32dca39de54f03794361945e1604ef118dce1eaffad0ea0fabd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d92ff461f88e53e2e5424ce5c6ad72ec3a4bcbefc5ca1904d9b626ef2e67337`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e3f1eb579db6b53e90ddc4f9ff00193c616de1784af4930ecb41d2728de2c2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f90a6fded0732337b3904066a54d5bad35a8fada21941844201078dd71f9ba3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1127e8ef2f6797d27f108819015694ad132653e029ffd249618aeb7b0d40ed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8316abb3250674378610735d43509733ef6add6f801689fc0537e5f294ec0ff5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c9ac27973d76eef429536319322db997eb260d01fba15eadf2d2e1d34c492d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbfe0012b7892ea7854f37ddd93cc349237dbc481c3b45596b4d7ca49f4c4544`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d42737dcec75916fcefbbeaa25bd5bb897ee235e3e9e4062490cbd01724da38c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcf6a926cd21a458748499137d8e651af05d6264656d83fae0b11420e0e33e80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8904d2f28d6406f94c66bea0299009a9c75fc448632b942f146a60edfc91b445`.

Computes the rule transition seconds from the start of the given year, with the specified offset. The pinned source distinguishes Julian, ordinal, and month-weekday rules. It retains the suffix, defaults omitted rule times, and selects transition intervals using signs and hemisphere ordering consistent with the native extension syntax.

Pinned Go 1.27.0 and compiled Lean agree on 15,360 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise a leap-day boundary, last-week clamping, a negative time, exact DST onset, and southern hemisphere ordering. The reviewer checks reject a changed result for each declaration. The claim covers functional extension rules, offset selection and reported intervals. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/tz-rules/review
```

Previous evidence digest: `c476c4dec8b0d90895dbcb18b294d9a17f0477bd05e717e6d0b73bd86afc66bb`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model applies the rule-specific leap correction or weekday calculation and subtracts the current offset in native-width arithmetic. The control distinguishes four incorrect transition results. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 15,360 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `19f4a860226cb2817265301eb278a905007f9c59370f00e875b9d8154c4c87a0`.
