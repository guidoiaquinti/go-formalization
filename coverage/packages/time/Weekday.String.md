# Independent review of `time.Weekday.String`

**Verdict: FAITHFUL**

Valid day names cover Sunday through Saturday. Invalid values render with the exact Weekday diagnostic and unsigned uint64 decimal. Native controls include 7, -1 and minimum native int.

The author scope covers raw byte strings and native signed calendar-name values. Lookup table sizes zero through three are tested. Bounds panic and failure identity are observed where applicable. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 65,536 ordered byte pairs, 1,287 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal controls passed. Longest-prefix selection, folding non-ASCII bytes and treating tabs as spaces each disagree with a corresponding control.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/format-text/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FormatText.lean) · [Comparison](../../../difftest/time/format-text/check.go)

Evidence SHA-256: `25f6d04ec5b44682b565c21525fc8f020825e90ab65f44899ecf76ba5c185a35`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0fb06a603a20cfb8cf0aafe14d478adc15d6e0f16cb5fcf4020c5675c9e3b62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d7fc7264bc915302a7331ae576e0c733fdc6ab3e45417ccefdf1b223a49fa9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `598b6bee41dbf75bfa7026e42dbecae929169b6efb8e46e27cebfa1ecfb9ded5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db439ec48429962ef2d40ddf5b7c22a4112aff33b43b5b264184b494848e5dcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b642259bc20284f48524f6a00bb4646128ad828b50a2fba6e1b4e4a0bbe39e42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10c575a49f5061b2a015a5934eea42654c103609160390135af34c7fbd6f8432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `135e8056caa11e8e87a4b79a9cfa769b4674382762be576ea0a883819b90646b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92b1ccfd1a0bc28f2ab23742251fc2bc3dfb7ed7dc796080bcc49e6988018424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88e325211c1cf20b34dffdeffb1170cc0c93eb1d1ce890690af57a5f7a269f43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1df323ea71afa0df1191f251c463d543e7e04eb509cfab7af0032e08bb883b93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c55cbe46c82028f9c4522e53946e1fef84e7c4d0cd991057fa1938bcc290b1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `790d1e95378f29725226e38c7dd7e8730bcf1ec8018b373c1cfa7491ee2579ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c39c804882b7d9e312d675bdb1f0cf5d5bb7b700bcfc292ef97e7851ee15441`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6165eda2d3c076c9a588c79c4d6286990701f64e79e401306e9f981c8643dc22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e580db53990ebc715217f45088787ab0cfb315ab11b24fb0ca948c4a6018f2f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2da422185a38e8b579f0cfbb157eb2d214f78ee05cb79d7d244f63265a2a12f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47a200ac9d1ef24c32d4fb66ffbe45622e92c98997301a1437c1c34981698009`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5e6b57ab3e3138ed671d14433903b1cc63e10a90a9035ac4d09a568e8a0311e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7c6e41dca784a9dc4770bbf600cf7b54a738f84ba262f942bd49f2076803f8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31fa4e412663925ca5f7c422f2ec3bbe83a382491b832c7d20599258df18561b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40fda30c06ac6199a1e017842efaefa68f1bd9ca268b809a7b528a31bc962e9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `386e09da6020ad9ced2b4278950a04b2826598ad80d653e4efc986de86d2b572`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. Valid weekdays index names with Sunday at zero. A temporary signed diagnostic failed the literal negative-input control. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 66,823 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `dccfce05d987cbf4ac02ed76ee2272fc0be0136e5c413faa899a459d701fcf62`.
