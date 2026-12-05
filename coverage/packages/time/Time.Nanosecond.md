# Independent review of `time.Time.Nanosecond`

**Verdict: FAITHFUL**

This method widens the result of nsec to native int. The low 30 bits fit signed int on the scoped architectures. The delegation theorem and packed maximum fixture check the relationship.

The review covers raw wall and ext words in the pinned Go 1.27.0 declarations, including strictly synthetic words and fixed native locations. It exercises 18,769 fixed rows, 60,000 sampled rows at seeds 17, 2718 and 65537, and 9 independent literal controls on darwin/arm64. Private methods run through a test-only bridge with nonnil receivers. The scoped Lean axiom audit found only permitted dependencies.

The shared reviewer control distinguishes four mutations. Decoding zero by instant coordinates disagrees on 1 row. Unsigned monotonic comparisons disagree on 1 row. Always comparing wall coordinates for marked pairs disagrees on 2 rows, and choosing ext when either operand is marked disagrees on 2 rows.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/time-compare/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimeCompare.lean) · [Comparison](../../../difftest/time/time-compare/check.go)

Evidence SHA-256: `d5cbd549e020bf901068c2bb9efa378d4c5b8b1f6eb4fcc0c921968ec35c172e`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b0148aa3bdd0e7136e17a133b3bafc0b740fd0b35d09b27a9a0648c831ba8da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d173909ca71b19583d0ce5f7936c80699f45513414d2fdc5f372b90bdd1e5d00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a077d7bac502f80a54ff683e7442fba3f08c71af82d1a54265e03f7e60fbe3e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0fbbf80a5c0aac9d47667b3877b33ba27168b657ef88db6974552eb96b0289f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d11a22b75299df265f301462b46518ce73fc072edaeea65cafdc1d2f83fc8dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a726adc2f57da457511a35af8ea235417c9faa758e1973a9d2fa7ede26c8d766`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `922201ea8ab3b0836cacc395ab651e352a0611a43abcff11c4358db4fc59d289`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1efb541354bbc88aaf071dcc7d992fed071d4fae46fe4fcd2dc841569750dfaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30a3d8c43dab4ce104079553c9cb883aed9b63782f7c2c64c2fd543949aaba13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a59880a8c70f9cf99cf7aef0bafe5258140c11d0e0fbc5354d3daec5749e63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db4ceecdfd9931b0d33ebdd885161d982c006bef3bf9b05d3359e3c554710b07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `857380d06e808da304f9d339b1f7316bc6679c4a2518a959ea0a06ce5e26bdb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f7b0cd25dd486d6dd4dbff0636839bcd4ac1c404ebddda8f2b6fd7728a18ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53275f41174aa3dd23576502f86ee7747fba398082c701cf7d6fd756fdb89b09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9562fc699def2805562bf865b65d5956cf80b2ff8dca31e748f55f61fb9c000`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c980f395cf1bf1149b34211158addb9c3bbc89cfa29ac6e8cde317a80223edb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8543cbb8250b36fb55bcffe4fc006d93ca072fec777dc71391be3734d3d16865`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f07c80f4a2ce88be8905680e1f24f24cf70b370679345c01998f21cc4ac60b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a57a98b96427523ebfdfefd3f394e39d951495139434fc248f1b39c311f011db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc6190e786f4340c75a3f8c6226200f57111b0f30ea0fb0ab228a660a9607a22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `310356f7420a8ba4f4642d1e9547913a6008726508c4aed46648dd43502a7af3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfa4abb4d91b02b532f4ac83c47f5a82e2cd681bee33fd8158def416207466e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `060d05fe0da6f17edeffb8b889db5a2821fb25cd6019a719939a5068e9cbfb16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5294423065b30ce0475e719ac483f6a6d6a066e69bd3141349282d10f948fe0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aeeaa3b55ac080fd35c754bf8e6b237c29e6c54118abc2a844b8604cda73a69`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The public method returns the low 30-bit field as a native int. The maximum field remains representable on both native widths. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 18,769 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `42894bcad0a0e2865d4d915b68ad90c6f07cc78c6a52841731991c8e42f9b200`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
