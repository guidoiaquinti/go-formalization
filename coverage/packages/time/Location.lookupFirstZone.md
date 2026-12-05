# Independent review of `time.Location.lookupFirstZone`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocationLookup.lean) · [Comparison](../../../difftest/time/location-lookup/check.go)

Evidence SHA-256: `59c0919e9cb95ce714f1a005200123629abae2984903e8b4dc79a7c64a572b3b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acd90c2cac3221f65ac4cc5944859dd92c3fcb2cb03e6a2967c3e2862dc18475`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21b5aac4a43a2217a8942d0d097d00602abd27dbadef871a2f8187cfe8b9d983`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d160f1a0275ef8bb01962261bc8e0cccd51e5293502be45d8301f908982189fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1de964887b5d4ab7b0aa94ab38a555b18549e41119b2ba8958a58030da8950f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a6d3f2bcef5f7de889cc374a190605f4887970e870a2c80c496c28e9707cc9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab34cae69a074e0a1578af8ea7e072ed46f28c12cd2619c1f114db8c7ac843f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `700a79b997ed49dd7977b6b2e528b068d80ee59712646d0478c145d888cf46da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c975b7c61e94ae958437cdaf8cbb3d07f63f1d48f439e35318a75b2d1938d60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd34b6661bbc4102f16b05b37800f61eb1250fe62f32c5309f9923070abe5571`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d64045cc73de9988e322e4c808361dd83991d6457d3e63ebd0571cbc363ea819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `145a983dde4c27615c65da11c5eb8322dc3077a4dd75702a5fc95cb9884abe29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cdbf3b36ce6adf8e45407103127131f192ae3ee4f5fa4b81e892e94c39c1e8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f183d0fb63a72f65fc0fa02ad7e99e0f7315ee589d6d25ac3c88aba3f87bc803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74c6a5c17d7a63e219896812dde98b1739177081bb4fc4159ffe4411414322e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ace2c853603a11c22ca5e429c8377c8bf3afc6336b969b0c993524cf1cac4cc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b12c68180e336b8ce6bf04e77461e404a8681e02a5ab1b9e2a2b7c3b87be20f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7354b29149e052acfcc6f0b6907b7b60e09e563dd28506449544cebac943a651`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `751695646cc0d64edcd404f8f297c4a8527eb2f19f081089dfdc0143bd88de2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d35dd9ac6be7ad050717a5d737fd939268ecd27f8534145c5367fe77bd0b8a32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a7e08f8beb32305b3cf8c4db5f8c7b076eb96592822a7ece6fd8386fc79f0fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bc92e73421fea03ea3ae9313e343d4ceb5a9424fac317601a99e021b0e5113c`.

Selects the pre-transition zone using zone-zero use, daylight flags and ordered fallbacks. The pinned source resolves nil to the UTC object, then derives lookup results from a matching cache entry, a selected transition, or a valid extension after the last transition. Name lookup uses the offset from the successful round trip, with the first matching stored name as fallback.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise nil and explicit references, raw location name bytes, the closest prior standard zone, cache endpoints, extension takeover, and duplicate-name fallback. The reviewer checks reject a changed result for each declaration. The claim covers valid resolved location tables. Environment-driven Local initialization and loading external zone data are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/location-lookup/review
```

Previous evidence digest: `030e4315fcddbe4178a9732c524d0160d57c0093720c1518afcadba88ed2fa86`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model prioritizes unused zone zero, then the prior nondst zone for an initial daylight transition, then the first nondst zone. Returning zone zero unconditionally disagreed with four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,608 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `6c53066ea4dfe77c6e5a24ef7129dfc1d816a1b5c7fe3bd6804ef0f064e08ad9`.
