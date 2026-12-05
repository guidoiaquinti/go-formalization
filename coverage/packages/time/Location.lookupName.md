# Independent review of `time.Location.lookupName`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocationLookup.lean) · [Comparison](../../../difftest/time/location-lookup/check.go)

Evidence SHA-256: `8ae55458f5dc9cdf2f83fa2dd2a8da60555c9368cbda5b2ddf7487c908a999f5`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae9b13164012b2a89aa200cd3e0f260b7ec389c54820ab27c29e5436231bdb4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `252c07ff5b5c808aed5cd20a82cbee81c2a1c5974b3d4aa8f2c6613172e98592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3150cbf16b61af87800cbf5e4ced970c4d7b82226cfaa08cb85e198dd31921c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2cbbdf871af834ca40064bbc01be97c2e60674911877c68735fd8ced49326cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5053c82560e5f891613cdccb372227346411013550e4a147af1c67650d4a4369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bbff1fef30e0fbfe2cf1e272fceff8c8234acc497640fccb44371940082c01c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59a5599f441c9cc1a939621f6b956ef69cb6cbc083ae38c4874bdfeabe999e9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62bf709e0eff1808fcab22ca1a2a4623fcbcc70d34335ae753778ce19d12ec3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62075c0a136a26d861629389ee0754a50ee0033772234de92960f7018bda461f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67ee2658dc5754629409c92b1978475cc1f455849dd86dfde9d5e206c388e6cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e7a053752e01183fd08026d1fc93652a5a9ae39a81b370249743cda519c5863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a60a0e905373d91f56fbc4b1e09e22fc792b7fca2c263f7a2480daf7ed9a6bdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45a520b3ef4758863e3e931c835e71c78d1bae93d685dc5b1ee767732ebde09c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2bac37aa0fc58c8f437d612c064d1c134e976066dee1ad7002bdf59bed21e07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2375b07d3f2448e85b66ec5c6bde4a4ccb67438bc4c641013f9eefa19cdf51e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b495f858dd3102706cd47bb1da412b779a3e6d7d5c5644e944a5821bd4ba24fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `687ef29fa56986ce22049623167abe78245ced1f8de91187cb37dd154f5dc1bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7b4f24ce7a2206d62bc8044913ac1ea12b78adc67348e17b3904afd5388a3db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f5a897092b7d387ce8f7db49c5a13cf70fc0bfa0b81fb02afbc8a37106c7664`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `931a2cb34a30bf3f48bec44d7bf0dd44b8ed5c62d94691b2432f3dd656e21a76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a04f6e3c800fc94064483cbfca30b4ee3fcdc7a5a7fdf940fe7d700108fad4ac`.

Resolves a name by checking the active zone at shifted times, then falls back to the first name match. The pinned source resolves nil to the UTC object, then derives lookup results from a matching cache entry, a selected transition, or a valid extension after the last transition. Name lookup uses the offset from the successful round trip, with the first matching stored name as fallback.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise nil and explicit references, raw location name bytes, the closest prior standard zone, cache endpoints, extension takeover, and duplicate-name fallback. The reviewer checks reject a changed result for each declaration. The claim covers valid resolved location tables. Environment-driven Local initialization and loading external zone data are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/location-lookup/review
```

Previous evidence digest: `fc7340e01187dcbac2da2f4cfcb5058e48efe9816965180c41f085201f8b4e53`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method first tests candidates at wall time minus each candidate offset, returning the active offset when the name agrees, then falls back to the first matching name. Four independent fixtures distinguish a fixed offset result. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,608 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `a782d1c027ad1bbd3c2740e3719a6e2b3e3dba32a1afd02133c8607d076a4520`.
