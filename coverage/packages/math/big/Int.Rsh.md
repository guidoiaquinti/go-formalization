# Independent review of `math/big.Int.Rsh`

**Verdict: FAITHFUL**

The negative branch subtracts one from the magnitude before shifting and complements the result, so division rounds down for negative inputs. The theorem checks zero shift. Truncating signed division disagrees on three literal controls.

The scope covers normalized nonnil signed magnitudes and feasible shifts and bit indices. The Lean model abstracts raw limbs and allocation behavior. Native verification checks receiver identity and separate operand preservation for successful writes, including aliased receiver profiles. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,584 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed across three native receiver profiles, alongside direct native checks of the applicable algebraic laws.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-bitwise/review
```

Evidence SHA-256: `e65f20be8418252ff4270974d5e8c7076825807ef70d569d8eba38276103cb0d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1240c0058d7c3e3f8344563c3c0648ae4de05ca673726d31f24a7847c57c8e17`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `abbbf1e52c03f15b0da392c2e11086f2fbed729e035b9215c2a7ea7266999767`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f512dc379392c0085245905d058f2ced2ba3c08bdb6911c61625f1f338c8e457`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e1b46bd64a523faced375bb3a23f9eba6c6f04df51dd6eb7a3cc1fb51a17ec77`.

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `51faa97b959d2f893125ea549e9bbd9e81c3b90fec5cc546ac6545a47415f80c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcb4d82405ab9da8734e2f866c48204b7d4da72f9ea082bf7be7a298a6b115a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8935c4935206d6f49cf27b4b0b2bf4e1577c88450a8c58de67d9eb564feffb17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `353b655757f3984a17d8913eaa2bea99f6a817ca7687cb55b66a36bf7d838214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b7f89e8045524e84cf1684ef4605d45c1eb4b1455ce0de378c2b1987deb7552`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a0fd426a382b41a7977a5a7a514532741c878caae9776610c9bf5e9bcd4aed2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89faa088cd79eda71e1aa987587592445275c2a4c7d38ce08a076b1cff835056`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `134bb3490be8e75bd9ab4eb212c9a4fa18db37d041817d1f8fb0ebc822e36a8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d30df85c7ce0853db49ab1e28a31ca810a86d246330a6cd94fe3e52a34cf9af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fabe9f00ce7ecc87cefacb62a45fc5cbd9d641e381ed3f45fead5ffbc624c15c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `732fdea9ecc0dd9b9b426fab8d28d547e024abc76afd009d7a0ad4426b1c91b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `714abe8f3fb008736e800e6ff9a790d2ce48da1e82d387370b29467290257c2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab8e72018043c13ec5d76574cb7b9ff6aed4ce960e25dae38d2ed510da8df3d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59d79d6c7950097d38fa223c52f5dd1e1450f7b1e01a64cbc03546b8307c14c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cc6681e600e6a636540bc419ca0e7478179a1d006f7c9aed53c4ebc7ef5cd8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40a3e1b03b5ac4996651707f478b8d28afc8a60fef16f3c0d3de97d666dcd372`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7af0f28022f8d3e936611351eb8563a2c8e9defca5e7f7e4e388474d473f5dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08b5c0648537fea6ff74ae2b31cde207cd8b7f5aa95009616e9ad714c0f2791e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d09f2e4a87796d7234d47eb1917e5ace0d7f8782c627557f53961453ee396ab6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12280abc3d11c77150378c9e335b0f1b39b4b4b985c00a1a909ff7ba21312684`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9493ec53346c54b0ef6b3b50643f50ff4044d5b4e97a1f2b5a6c7555a50178a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b12085e4ce64df5573811da4b82a5a51864e683ae64104a66fe725d3ca22624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `612def07034b685712cffef39a8892b8985cdb70630a913cef9efff2721028db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f4cb5b9547db8f6f237c20702524bc90baed37d34c99e6d3a0af8a9b1386c08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dd53a084c660c5d23c8348fae8c9314fab6b365817b9be2227d75dcb55e9a9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d136f30253b02ef0a98da642beda199625dfda0c999a7e7bcbd89bd710fe8579`.
