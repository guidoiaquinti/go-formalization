# Independent review of `cmd/compile/internal/types.Field.SetNointerface`

**Verdict: FAITHFUL**

Evidence SHA-256: `b63be9231a7eeca0ce353e7708859411daea7a61ecb46f8cc0560a403d9a78ed`

The current Go 1.27.0 darwin/arm64 replay passed 66,144 Go and Lean rows using seeds 17, 2718 and 65537. Two independent fixed Go and Lean controls passed with mutation counts [2, 2, 1, 1, 2, 2, 2, 2, 1, 2, 2, 2]. The direct comparison checks copied metadata and flags, the sum of width and offset, and distinct field and type pointers across the registered receiver shapes.

Previous fingerprint `7f466651bac7778e821b9b850d299fcbc29b95236114a7b0230acf87f63cf635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e3f18b5fed6736ce6d6208cd11b77ecac473ca49fd470df101b092046f197f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd9f14a6772fc76f45f5cefd5c8af17a33255d4363df5e14d8246ba8dab501ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b9f6bc7f8294602a720393e503422418f43efec3f4e7a586bbdf31eb348bb80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a2a79e987c45b99041630b5f6905640ade3f262932c9edfc83e62dd559f9750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `def3359948493269dc11713306dff8a0409ef355a4e007f3623828f7c9826283`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac5caf97caffeab0244911dce8bd04ff9b49c43c873f8d50640f5491004cfbc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f250796d6c92829a0ed990c60773f145a2eb0034ec4095e5b634799648f2617`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d84aeb8424ce11bc40c75024b47b938936f3be94d84d2c2b383fabff6001bda4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df92ccbcaa6178ccb73f5b8a9dac8d439bc6fdd6c0b2be632186559a5fa4cc39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db0d549ad1ae2c1c71687310bcc7f2c137df0061e3981a9de9def41b178ee669`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6939f32fcea98d41edd1e4e180ded9f52e5324dbe180db4c2482c209d7045130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d29262363c1362be95ddced6ec21f10af2109c6b0d54578023f396780a772a75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a27445c04769c7aedd0a056a351f203e25606e94973d4b80d8c9508ba1baacef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e9afd9376ee7cde365a40c65cf6f4b48369c9063b052e5321c5cd7626d6096f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b02d46648ce96c4d23858d0b1e01efb7323e88be4159abe70451d2a4e5ddcfb`.

Sets or clears only the nointerface flag. I checked field metadata and pointer preservation, the shallow fresh copy, field end from the stored width, and the two flags independently of other bits. Native checks exact retained slice backing and capacity for nonempty fields, nil for an empty list, and aggregate indexing by type, field, name and offset.

Pinned Go 1.27.0 and compiled Lean agree on 6,144 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise different field and type tokens, true and false flag writes, nonzero spare capacity, and empty structure and result lists. The reviewer checks reject a changed result for each declaration. The claim covers ordinary resolved metadata. Layout calculation and invalid accesses are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/field-metadata/review
```

Evidence SHA-256: `Evidence SHA-256: `5f04a95536cad8cd39895e788d8d4c0d664bed7c977ff9cabac7ed29a02a12b2``
