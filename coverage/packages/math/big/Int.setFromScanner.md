# Independent review of `math/big.Int.setFromScanner`

**Verdict: FAITHFUL**

A valid prefix with trailing input consumes exactly one more byte before rejection; a scan error performs no extra read. Preserving the pre-lookahead suffix changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the comparison oracle on 2,480 fixed and 60,000 generated cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed all five registered theorem pairs. Eight independently derived literal fixtures passed against the pinned package and Lean. A temporary fault build failed as described above, and the restored driver passed again.

The recorded domain is ordinary integral grammar with valid bases 0 or 2 through 62, raw byte strings of at most 81 bytes and strings.Reader behavior. The native comparison checks result values and the indicated stream suffix, plus receiver identity on successful methods. Fractional scanning, custom reader failures, invalid bases and post-error receiver state are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-parse/review
```
Evidence SHA-256: `47019a818ff91e988b49d0f69f102a882bdf789218e98bddc1a401fec7a58d66`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b7a8c5a75d09182e3fca95360256f8f1e247dc123f74c88d0e4acd32361ecd70`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f8a5250bd2c299f4e85acef048646561ebffe877152ec00a74bb624d601c37fa`.

I independently replayed 2,480 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `abefaebed4213b9ba4c275ca651c8d045a94f89e6a415308fbef89cb281c00fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20e94ee06f3e13fa7276b03a60d8c8d3dbb28246b2ee36e8ba10205afdd74cfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8427bf69688084acd9cd730264bf7a84f34aff7743ee9d7e70e147401871e8c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c098aef07b3c0edd523d203876a72e37225c9eb9be4d889761a2769ff2392a5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0ddd09277bb72acc654963d00dc5b7dd2c2059e5e6fd2bc8594a5471788eb17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8d509bee87ad98d2fdbae7031e654b400976787e0853b6cd30ad35ccc3a2946`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aca27f792b9b1b308f1dd0c7e407f95362018f37c0ea9a3b1c6ae2b64ac92d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f71315559bbf00d8bc2f0884af677916c1db5e032a30fcaa6565c06870ab6579`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b84e4e4cebca3b0811bf0ce92772970564584f8c37836b743690e64fc9efd2ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1004d486a99ce0e258cc63cb939daed9c106e1c7db0637b49b2084fd440fac0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `484e094f483be1529996cee4c2cd2db32d29883a7b6f97a95db68313211d98c0`.
