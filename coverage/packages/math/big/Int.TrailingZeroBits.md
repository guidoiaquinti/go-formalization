# Independent review of `math/big.Int.TrailingZeroBits`

**Verdict: FAITHFUL**

The source counts low zero bits of the unsigned magnitude and yields zero for zero. The theorems check zero and negation invariance. Controls include exact counts at 64 and 129 bits.

The scope covers normalized nonnil signed magnitudes and feasible shifts and bit indices. The Lean model abstracts raw limbs and allocation behavior. Native verification checks receiver identity and separate operand preservation for successful writes, including aliased receiver profiles. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,584 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed across three native receiver profiles, alongside direct native checks of the applicable algebraic laws.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-bitwise/review
```

Evidence SHA-256: `d73b0ee322074036587c6d9217080fe5109849b90f433fa960b1b692d40f9b6f`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8a46d60701949a1fe9118900bde5ffbce16d9ee19995a745b3c7696ea4499235`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f651e4280d36c29841a729183baa87d107195f8240d2f8038ecf3e7885d5e2dd`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `336b7b18ac28ce17cbd74b80a47c9dc33ab9171875cdb32406c4cf1c0e1df188`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c89984def5754b1d6c393de4b15d9ff1482e437ca5c67c12b557b8c90f63f549`.

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `95351a4cbf84203599c62205e4cd5bf335b0d314a62f7d58a09ada9b9e5781b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e165c570bbc10da27c1207f8eb79568fc7b81c03a57a085fcc7e096240486d0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec61b9acc46668af5870f838710601a216007c3bc9f12c4bd546c19da2b8a358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15514248360495e612f3ecf0c59041d19f66d25897838be74689aa46fd5c3e1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6545fd311532a98583db2ceb6cbc5a49e077380392014369d325ff3f37713501`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16da40854e89baf1b1c2b20190cbe9ff4a17f45795c7000a6c94a742684a320a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `510ef3d1aaf4630615af877eb8bc8df5348ccfbfdd0112f481e4a5df76f99c72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c05780b4e989137992414e373cf7ebb904bf45cd4cf64dc49762582b1b52e70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9e44e8d733106b9dff0d71975db898ad11a7f8f8fe4e4774bbf549ba5bc8da5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1f7cb7e1773472a65f6b1584298134d184e0047a07adffdda11feecd99b5eb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b44e57f769bc78c95282d0825214c151f6295a49a21b19308b81da9ab18a348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bb059be1fde2cc936be75b235f55bb1d0cc2023c5524cdb17ee98da6a47ab9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77c0400f2b126070e3e89545361a50e2e00e57f235b9bbe1af8b3fe7ff52bac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10112c0e8d5e004041806290c148383fc43ef25c88076694cadc0a67bdf7fba9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `924651cb1394fe6e602137d363f42951398042c52ebe4a575606fb218eb6c0f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa7ac408eb3388277222984f617304c2ea136101485785ec3ec177647883d84e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `168d0cd585bff78dd74102befcb9eb6cfecbabd91c448a876a36da2d4a5acac4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94feaf3d86c3a8f83661fb652e8cf8461e88ffc631e72824a8ef3563451d1ddd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97767de1243aece40a57913e7f4ed4c7368e822272c01cb60628c1bcbb46f04f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `873e0040ed883e3517b85a965e807bedb7925d4784521543b437f4d722bfc0a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `018aa582b0b9d2044056147ae69858b3fe02571ac1cdacdbab3034a978d72ac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aad72ba3d56b7e5e190b3d3141cb83e3e009f0f94b34d5956556bb1d20c27b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdaeb7a287d567e90b21099db8ba61f55d1f0a372e39b9406d2789775de160d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5af8ccfdbd5e9a315f7c8fa132c83855ca9e934527599a94f3a3b85728d87e0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dae935f5def8dbbcbaca1c9536f4adc5940c50aa1219c37b36acf5dcab730292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d75db13c1e941833beb375f4c0c9334ce0b2a025b866f6e7ecd4d8ba929aec7c`.
