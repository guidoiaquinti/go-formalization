# Independent review of `time.absDays.yearYday`

**Verdict: FAITHFUL**

The source composes the absolute split with civil year and ordinal calculations. The theorem covers January rollover. Controls verify February 29 in 2000 and 2400 and the distinct March 1 ordinals in 1900 and 2000.

The author scope covers the full unsigned day and century words, with regular calendar subfields for the standalone conversions. Native civil-year conversion is parameterized by int width. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 6,954 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent literal controls passed. Omitting day-word wrap or applying the leap correction before January rollover would disagree with the corresponding controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/calendar-conversion/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/CalendarConversion.lean) · [Comparison](../../../difftest/time/calendar-conversion/check.go)

Evidence SHA-256: `5e506ad365556ce9404dc94713a82c6587a743fa5047023764cd4f0c8690cd9e`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ee05a17f11330880c8746175559e7b1ba427e46657f0c99e9cf97faa61d71f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc114927f4b0f8ad925ce0df18af02379e2467f9d9a1788ddf3e6881c76b5ced`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `987f473402b5ce8c4bcc019d7c21e737b7dd15bff8795e16e4dcf2e24f2c7cef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b37a005334b4f2987c33c4c9480c1c98c0f47680fcf75fe2345511597bdcb8ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53418d27db84b147fdf120f7003f79aeefcba7946c993b2e1346e27a1cdb7fa2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13d8d7291f086cff6213f5d7b319d44f12689d61a0bb64d94f55f9c4bbdc0017`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57b233dd4853bca4641e83ce9fe1ecade32f0f72f0123fe4be4274a43e5baf35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9ebd9b9f61031d944b0e625ee80baa0aca2f0107bdc98e3f931fb1a8bca8bce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd39dd9f3c872a8565f0fedd98d3d4f1f3a05e8493e01f8e4ab850c75e26b273`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b01358b3ef72cde26c48645580edd5ea7129c86d0394769aea642a1e80c736c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62646ffec220c697924ee12f08b14fae26c41d088ef21930c4eb5ba180bd430e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2d93c8195cfcd5fdecdddb3f582d104bcdbd90745fc432fd1055fdf3e2bfccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4248d4ea9128ddacf9fbf1590f455fc08bbd2ae934b4d8361ee0ae54b01f0876`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50b1e43e7cf00e383f28e103d712268317d62542cdea3779f6652b5140feaf32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4715b1c9bc0b469e30a2d697d1f4a8b9f3dd437bd65bdd163117628277bdb37f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79f98b4c88e19336690fe1c943c94a980a7a1e47e6583ccab1dafc27665e21b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dc7c4937460f6cc7b2063b4832bf1d0ac845e3c6d1bbfc4011f0bf9ca51fb07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d47c862c631985a51dd47f8c5d01bb173982841ca32c30480ddf9eddf2db2e16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c962ae18bf79a383a839f0c5c7fa5231ed325534b2ed658505548195576458c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbf10d7fadf989f10fdd764ba35b64fef8945f4b8b7394fc3466950781095491`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f07576df0c026d6cf93084fdc8b26f1c8ef7114a2b2f9ac68dd5e598587dc46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a18fc0e6ebc19a184a3d0f65bd76fbce9c18c7bef4fce7f0ddb27222a4215033`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eb750215aa3054e5265ede357b1b20ab0bdcdc33d0f4af122595d36bd8100c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1d6671a8cab09a590beb67a8b1f0c00a057cb1d89a7376acb2a3ce82f8dc572`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The composition uses the year rollover and leap status for the one-based civil ordinal. The January fixture rejected a temporary wrapper retaining the previous year and the March-based ordinal. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 6,954 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `5c9dbcec362833729cfcb11262c7ec51ef7ec0728ca17f095a036913d2779698`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
