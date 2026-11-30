# Independent review of `net/url.QueryEscape`

**Verdict: FAITHFUL**

Evidence SHA-256: `a7a66e961189f5d16828f1d2c8bd45014c6af9e86c9ca19ed2c9f71f875b45eb`

The wrapper calls escape in query-component mode. Its observable result substitutes plus for a space and otherwise emits uppercase percent escapes where required.

The current replay passed 65,636 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. A supplemental check rejected encoding space as %20 instead of plus.

Previous fingerprint `d8ef655c6ec13bcc8a38414b18e772c84d8fb8e986b608659688994d5bea8547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c286d97147759ce297dda9fab0c085d404e6acc707ea1045319ea567861f3d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df0f202ac46f270b7cf11281a24410fa9b4adb1d5d5659879b1bc9b53269856a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b75b100140fb4aa6893f378d26324d042391f10a79f3278e74bf7c017c92a73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10336ad4da7b77faac33a7833457b5a445d1ac3d0e1e9f525d360e92275be366`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f5d8a106130a17bdb52609a008c0db074b604d06d76fd0779a7a16656e3d928`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1540c97a7de2fdce720ed97ab36e9dbc2433f91864031866ac78fcb60f3f9d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8133f93a528ece191b5551cb27aeb2dd5f2ef5c81b0d3727182b590c2ce04bd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eebadacf038df4c62ca06f5a427b0afca0e2ddf89846a1c8a4ce698c4692a8fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `445e7a8133b7c3e75fb659b3d9bb7141fd446984fc881f516fe3be0a8999068b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0a4f7a82f9063cbcddb40df1cd8db25d87800e996ff074ce82a850505b36c95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6db7275321eb94544261e554fb47a7a66a864daa98c10b7572aa25c15690f29b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcc1cdd0d8bbca7540c0ee1626339edc734511e06ee6cd9ebab8cedb424aa24f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2997fd2e9564c4de5bcaa1dea372f94ada63b9fe3b611a0f5166fa4f5bb29cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf01bf82deea71acffb01d379e8228da6712a146e3bb89ef13d0292e3b7ec4f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45ed59a7b6f464dbf3c2314d93fec904ae44914912c09e6d8b7ac0a28174a635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f49b4708ca068d73067d36c532812168c3b4b23bcb44ac28866a8e18a6129e52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7cceb144d2b00e5e8969e330175273e23ab0149416674c6a7d787770710b78d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65702de392f295ec27b9374917a2c5018127735e96134d054d9933dcc3d6afeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d3e147ffe7bc7422d80d1395aeb523dfde744baeb0e200a4a1dba79f2558d98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76cdc86b5c85beba9da748821c6ad3080c3275e775920e7ad5d2380d4ea9ed3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60ee5ca8ea5077e2c37da64a3ab7dee8871277fd4e670033d05d116a70fdd560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9391d2f2b31ebae4f795a83c9977a7dd2302f93e1f3431337b660ad687e13b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6a1e529029218c80d9ac676d00e29bb0e2e6b2442bf5e2444c0197be42b8235`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `998cd71efbe06e38c9bc89db877beaba5786ee3b8e8babdeecbd2cdcf07032ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56cb4072bd27757636bb9ea33705a7cc46741406cd980a4f8774e2c1b3cba0e8`.

I checked the pinned Go 1.27.0 declaration and lookup table against the Lean model and exact native comparison. The query wrapper converts spaces to plus and percent-encodes an input plus. It percent-encodes raw non-ASCII bytes independently.

I ran `go run ./difftest/net/url/escape/review` on darwin/arm64. Nine independent literal rows matched all six native declarations and compiled Lean. Four mutation witnesses distinguish overly broad hex classification, plus conversion for a combined mask, escaping the path-segment plus and lowercase hex output. The author comparison passed all 65,536 byte and mode combinations, 100 additional boundaries and 60,000 samples at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/url/escape/review/main.go)

The claim concerns bytes and observable output. Allocation failure and output storage identity are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
