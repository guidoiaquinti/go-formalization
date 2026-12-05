# Independent review of `time.Time.After`

**Verdict: FAITHFUL**

The strict descending comparison uses signed ext only when both operands are marked. Otherwise it uses wall seconds then nanoseconds. The theorem checks the two-marked branch and controls show a mixed-flags pair ordered by its nanoseconds.

The review covers raw wall and ext words in the pinned Go 1.27.0 declarations, including strictly synthetic words and fixed native locations. It exercises 18,769 fixed rows, 60,000 sampled rows at seeds 17, 2718 and 65537, and 9 independent literal controls on darwin/arm64. Private methods run through a test-only bridge with nonnil receivers. The scoped Lean axiom audit found only permitted dependencies.

The shared reviewer control distinguishes four mutations. Decoding zero by instant coordinates disagrees on 1 row. Unsigned monotonic comparisons disagree on 1 row. Always comparing wall coordinates for marked pairs disagrees on 2 rows, and choosing ext when either operand is marked disagrees on 2 rows.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/time-compare/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimeCompare.lean) · [Comparison](../../../difftest/time/time-compare/check.go)

Evidence SHA-256: `979a4bdcb80faf791a1ad0271d85f6ca70200b0a019b156636adb16728352106`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24949b77347708d646701ca2a28ba90029a4e09f2a77715ddde4106d9a5e6d87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe50b10e95c5800bba46b1646511663c8224a40e9e376ff283325a943d50c12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c57ee155b8abe081ea1ddcbc0d5b01281afb0e9f783f48d76749ddd4a16eb1cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90ab2eb27084fd6a8218dde58476a2cf12659dca0771cc4e0fc2cae9201d1dde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `815c731e19418631cb255e82902b624d1bce5238d7f6c2cffaf5d656c0c8cc35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ac688f5789e7f6b529aa15891cc86158c3a4ca10b966e39b3eecf8dc2529e18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac9f8bfa5709307fe2759ef51c8c615a2330fce569436c419e10174ff95c2828`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66183c68e173e8c7e351d9fdbd6e566800f3499456e8383e9aff6de6465bc040`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73f4a63ae440b362df8bafba1c85dfa450bd3463f652163d2ccadd563447585c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78781032a89e2a19408286127be35641240798a4eaa774d4522fa5ae30ce06e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7fe4aa5cc8175a3af50ce1bba9652c915b9ca2cd2730e39391b80dc54c07188`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57894d5ce7da83d0a5c24e20306047923ad6e3d8a3dac8c21ac1fe982ed70308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79ff5fb5eb02500e75f8093dd6bd5c59b882acb025978dd095168663a8f69dad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8e09ab1b98e17f810a550ea6b51be89da1f62189cf206a864b3888d3780f2e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f604e2ddabf4e7dbeeda34ade472795fde8cbbb4babd8bc004d1bc1f1203d2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `274463fc224bd5363fdb3a65ca1e485a68a020a199fe364a3738b1035be30e4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45779d3c9e2eda01e025806b648e6303ec60307c32f53846129d307c8bfd6dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d183a01d4d144c4a448471d2fcc4a346e39398a4eb80cd079861c612cdc87cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bd1738a7513399d055ef2d544e864c6ae5c097afc93f9d45d3ca62777fd757d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69fc8f0d648edd47043d3dbffadca5a3e3b8a297b8618db3d912edd7f06695eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8d3a873b59da210124565dfe1be13547dd108f59df94d42cac9607674363be3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5a168c126bdc76b23b62ff35f22c0d27c5ffb9280bcc36818026ddc8ef6a57c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68f1e30bc58cfdcea173c7d99992391376b6d4091c0b2d1126fde0ae766a23ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d29059350cae6858f34aefc8923371b2ac83164146aed9796b115b4a2f979c4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf2b7bd03ba4f21a9d6337da06a109ee877c2d383b3c931c923a79757dd6e480`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model uses the same conditional coordinates as Go with strict descending comparison. The fixed cases cover equal readings when wall coordinates differ and a mixed-marker pair. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 18,769 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `d7d03fcf8a72e840011fe345f3eb20c73c401f001c172d180626364f244f6302`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
