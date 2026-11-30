# Independent review of `math/big.Int.Append`

**Verdict: FAITHFUL**

Evidence SHA-256: `1e1579353395c1b1e9517b9cccf130e73eaff62b1b7e1c4a70e9ec3bd7bc4554`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5e6474d16c80a10c5796cba38357685dfd248e8e44f29ebed6917dff8e0186db`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `405f798a8b5bc17788de7101f70ec46a8199bf25b737852b6e28a152ba048dc7`.

I independently replayed 3,168 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `6e0b2723e130e8962ea24dd14f13fc536b590e82f466466d8334c884c0deb3bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0093adf5d23a69e906181208481168562a996c7827b9886d0416301323eb9fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c185cb3bae31c8fe745002e089f95a7ec1cb67e63bb0cf97ced4615468b0fea3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0daa89bb4904f6879c4ca96c4fe3041c17c24d490ebf3e752a3f647f9f85893`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ee881340dccf596673a5e9658789c648a81ee7a38f3b024cc3c5388cc905813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1248b6ccd599edf8bf5148b9aa600b38972e0b03624f9a86ac587a43b6a3dcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52937a59b752c48782eefe6cf911129f5009eb3e9c93d4c020160ca0651f7164`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcdf0acb4d5cf5c68ee095ce631fbbf9f8e8c15e1fc84d79dc179125d9ea6cf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18b1c834a0053af470431c760cb61f0d4c04c45b4b3d5ee743dd82ed0d396472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28cfe6d8d548d9116bbe836fe50647b7ec3d024a5fc3f259d85d864627ffdb63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0553911007d0a7b13494026f28504e2c19e19a1e1512113e5da02f6b3025b5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bae752b9d30ccdcacba3a7decb94fb9ded55d1c3b111657a071150a435146c5b`.

Appends the radix representation to existing bytes, preserving the prefix and handling a nil receiver. I checked the digit order and sign, radix validation before zero conversion, and the different nil paths of text and JSON. Append methods retain arbitrary prefix bytes, and native checks verify backing reuse when capacity is sufficient and spare-tail preservation.

Pinned Go 1.27.0 and compiled Lean agree on 3,168 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise radix 37 and 62 uppercase digits, negative text versus unsigned magnitude, invalid radix on zero and nil, JSON null versus literal nil text, and raw prefixes with and without enough capacity. The reviewer checks reject a changed result for each declaration. The claim covers canonical bounded integer values and the registered valid and invalid base range. Allocation growth policy remains outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-text/review
```

Evidence SHA-256: `Evidence SHA-256: `92b7d396374097745898c7a7e0f638228db712fd50057b529c613804c974a0d3``
