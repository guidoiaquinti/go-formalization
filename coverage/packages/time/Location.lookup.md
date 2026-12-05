# Independent review of `time.Location.lookup`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocationLookup.lean) · [Comparison](../../../difftest/time/location-lookup/check.go)

Evidence SHA-256: `17a39ba4ca01bdff443cedf4697c8189e874d03a3634ac04e749235fd3577a63`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afbae25f5129c551f768fc3f4d6212dfef1ad3c6a67585ba1bcd23c0f9107284`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8afaed15b6768f3fa6ad6b3532247622ab23828afb4cc33135345fa95e091c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97568ec2a44a12180ff0d6d639c5f767f7311642dea483e9ac494305d3e7822a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `837f3aa20c6955b31fa9f966c20b504cfec573d23301ce99ada0b97a81b65ba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a099949c7fefb8cc622b5afa71f1dbdcb0f71a461a2e7c035b1ee043c9f21a5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82e5acd6aa144839b120c073be879f56a92b7f4bf1885486f2ebfcab08e874ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e834241f930e4ce367e33e1ce807e29b4994ff57dc8cb5c3932a13d2ca79dae0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e293d7bc4da0de5ceeb735adb01fbf1afdc8ae4eb59d7c8d7cd0bd565fda4fca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be22e4629d5bbbabb3331227a7f0552be0a14506915de484d33ddf8cafcfa1be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8712524b9275eabdb37cffe7da7d4916325d75f316b893ed22aa7783570805c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3f0e1ee9041f5cca3eb8f83337f821fbce768646c1ede3aa3c4bd65c9082115`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29414d94b202dff5f7c8d00f63a299e7b2dab28c6775041104202d9b9bb5202c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e31d8032e3c6ec948fe260cdb7493be414264962cf11121e1bc8bbe5ab6dcd12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ca76218f46a4994350ed50622d97d5f3eeeb3afb1cd8d45fb000b6937a23d50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `988d26c8ff64620d89760797374a57d6c050b99712167f93689196e2f0fc40d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29551ea91623c8ebb508209ba5edcada3eadf2bff7eb68d6a8af9d3412baa821`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17806a46f732c2c0bcf1a643028e115e9623aad5bd0367e17134bb3494847998`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `828f31e22b7b6eb87a72949e06f3d62607e6b1ae3cb8b266d8daf48a94982550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e933be120475c96f5cb3c7b603f2e19b41f58b463626c97493afee91abfc8474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a051f5289260dddffc3fe1f846a17e303da6a826e6181baff74e50e52e8902c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46da5292c851d6b67833ba42e09fa5f78f9b4d5397b0613d271435f7bfcd13e9`.

Returns zone name, offset, validity bounds and daylight flag using cache, transition and extension rules. The pinned source resolves nil to the UTC object, then derives lookup results from a matching cache entry, a selected transition, or a valid extension after the last transition. Name lookup uses the offset from the successful round trip, with the first matching stored name as fallback.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise nil and explicit references, raw location name bytes, the closest prior standard zone, cache endpoints, extension takeover, and duplicate-name fallback. The reviewer checks reject a changed result for each declaration. The claim covers valid resolved location tables. Environment-driven Local initialization and loading external zone data are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/location-lookup/review
```

Previous evidence digest: `5f89b417ea286099a561612a8d95c6e54575f819ecfae5abcde40b0be7c8d9e9`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model checks the half-open cache before selecting the most recent ordered transition, handles pre-transition fallback and applies a valid final extension. All five independent fixtures distinguish a fixed selection. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,608 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `544a0895df5476fe57232e288cc58ec716083f57dbd8aa740312893405325554`.
