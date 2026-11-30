# Independent review of `go/types.Tuple.At`

**Verdict: FAITHFUL**

The source directly indexes its variable slice. A selected nil variable is returned unchanged. The controls distinguish that from bounds failure and nil receiver access.

The author scope uses identity tokens and precomputed declaration keys. Native controls observe actual pointer identity, retaining caller slice backing, deterministic callback stopping, and classified panics. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean replayed 6,416 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native alias and iterator replay trace passed. Copying the constructor slices, selecting duplicates by spelling alone, and advancing after the first false callback disagree with the controls for those operations.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/aggregate-types/review
```

Evidence SHA-256: `76722ea14d870a5b1bcfd70c366aeecc04343f3630ee49c324511ad745b88e13`

The current Go 1.27.0 darwin/arm64 replay passed 66,416 Go and Lean rows across seeds 17, 2718 and 65537. Six literal controls passed. Native checks exercise aliasing and iterator stop or restart, including nil and present-empty backing. The constructor order checks distinguish invalid field, duplicate declaration ID and excess-tag failures.

Previous fingerprint `55f09b63c7fb4b0fbc294dc5e3024e1e212d15266d87359b73d81ffb2b0632c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb5bb8d90a60af98c533d4f25714a2f14bffb7a27ae9bac25ab9c97df01847b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `886521294ea671f70fea267aacdec0365e0dcbedbeb2a557c09a2a75957e30c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15d0e1e5cbbb9a4481e4a109128a1466d6815d45168aa0fb73a593484b7e06c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63c46786da9a4966aea3fa79672998ca95b3bb598519e606c6234a8e3cf068a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d57e4f9bcf1495df6a2d0238e94c79d56f7568f3de9ca961cc3fdb6751d6ea4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa1aa8273e358267520d79b49e13129eafe5bc195f6cb8526be007680c1e379c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b5b98ce6decc900ae404b9f8c434e748d814818118fd7fe3d50c9d4ca3059da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `200d3c278fc2949046da5acc7d2380bff07fca4338c75e3e7ce79ff7998e5438`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b69347e816c268b558801ea10f6c6b951c4241071f64980d208615a40911f0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2492a3ee7700286b494a810fc143bf6aea446f7bf702c815ddb72f700ae49a37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `045750c7e971c70fa4c8ed0996aa0c39543140a30a047a3431cd9b871fbea5b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `792f59dabaeb3813ba622ca00e0f0090603695676ec6ce6945d8e08f5bcebf0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58e9099eca57c04758276949ced29e218fedd18be4ea89351478382abad656ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1781f1de4ea8b201340a754b2327b956e7e2a38e3db93ae0604cdfe1bfe7c52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4daf62ca022860503de2651122f39cf4051cd0972610f970eec3583d1a8d17c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51c6c6011e861a41a87dee896fa9ef89185bdac7a57e8c934712f287f7471673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45880fa6aa97417576aa910618cff7611943f9f85e4dde78c06467e96f4de208`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcb25da27d423bd90e6dab068ffa3fe8d01b4fb9b2af6fb33d77c90f9082b118`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce78d315d4343cbf80e3e25fe5fdc68b107df4b10e71314b3f5a3b89731123bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77c0bf4830d4e0736a1888cc3ccb684f444dd8a5c7680f7eb019a53c07d21d32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `308d5cd8eaa89c52c1a5a011735d5e735622c1e356639602e543026f0b708f37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5caaa73965867bfaed8e71f51c2571120ed8f2ba6f865a40d41758a284f25db4`.
