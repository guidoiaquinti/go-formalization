# Independent review of `archive/zip.msDosTimeToTime`

**Verdict: FAITHFUL**

The source extracts every packed field and delegates overflow and underflow to UTC time.Date. The model applies Gregorian normalization with month carry and proportional day, minute and second offsets. Literal controls check zero month/day, an overflow month and oversized clock fields, and distinguish February 29 in 2000 from the corresponding date in 2100.

The author scope covers nonnil header receivers, Gregorian UTC decoding, and packing from projected civil fields. Location object internals and monotonic clock implementation details are outside the Lean model. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,150 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls passed. Packing the local fields in SetModTime disagrees on all 6, and rounding odd seconds upward disagrees on 4.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/dos-time/review
```

Evidence SHA-256: `eb24f4a86ea67e698c8b2e4bc0bb63e2da20fee1454a8acee535ff8465f3580d`

The check covers invalid packed civil fields as input to Go time.Date normalization, including zero or out-of-range month, day and clock fields.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 63,150 rows using seeds 17, 2718 and 65537. Six fixed controls passed with mutation disagreement counts [6, 4].

Previous fingerprint `2b922a699f37770e100df5a6a9c81195923a3c5a927f9a63c7b39187139639cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c92789e9433b7b3857ad455674273d1811c11959c6200de870dd8ab8d6b9a57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fce247ad60e91d62743ce547d7300d3b03e065402c4639784c2a2df92e94b57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce01e04eae7437099adfe3f9e57829eb0807faa1e7b72d02f19959b8e9e88430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c13d7eb8877c702f7b09e33add7de43c8badb7f02846356a47f2053a251798e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40402d51db41c0db331443d95f89302311346e8ad5e30308f4e6c89025ec5c1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dae32f9dd683b819797a89b693b8f30460c6a7c11fcbb2c379508f7f129eb45b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8936c66af720c7e84b35f32e32dde53693bd6cfb32f70ced5b4696c96ce4c47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ee361a2a9e1cb90ea6a878d5e01899c16baf64799661c6e2de85742b5993662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `725e39f277398469ecffb402b7df6f0c97010cd31d231cfe09a73bb45eafa855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca328af90c167db950d5d10befbadcd7e3d6ebcfe39eb4506d6969a4912fb196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2885c63e467437a7e9ec190fdec44df252caea5c96ac1bfa6af9e6956e297b1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcc983f80320acc4d68e856e02287f76b2cb862b948cee2fcbf227aa5595d0ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7925658093083ec89c003309849743932e363f1e8336213baf249da4ea70f8d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a497729b1edeba6074fb2375930a5611a1ee24067cb8da703ef9064f51fdf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d5dfe3e328109d538973654d4139ad4fed200055e6f461f1f7425e8a198412`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3ac81543371a22fac197b1b1b2bc4ae25da45944661c97407ee7f412a03472a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `184ae451cf5d6872ec2ab24cff54d92ccfd59ee27d9d27221c925dad9bca9a93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a690822e6517d919c7358502ac2c330d0637770e411e71d541791c7af70a912`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `861a8681e28b3f06c47e5c6495b39bcc5f0e77d21ab898f6da5cd6f52d4c8909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `540bea6c7befe3a817df1b7594eb73c175985f1e64722407ddf02cc50e200963`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbdbfbc8cb6f35f895ac2dd4b48f961ee6b3f0b9faaeae4c3e85de71ec5d2fa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06a915a4070be576f3265d5999c38c813465ba8e44269c7433d9fe6fac82dadf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caee885db6048960ec70bfa06e334cae3bce7a150a3309df3173ecb02061c709`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c18f7b5f0807c06c3e12c3ef53ff74265ca35642643b78ab7b2c3a67aa26985`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `304c45fa4f8092b2eb7fc3859e974bb4311a89d8d7bffa136a4777c092097e01`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
