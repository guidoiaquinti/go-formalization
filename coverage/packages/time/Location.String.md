# Independent review of `time.Location.String`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocationLookup.lean) · [Comparison](../../../difftest/time/location-lookup/check.go)

Evidence SHA-256: `ef1a10afea4de39f60cdc3b522c53397850b5fecfe9dbc410a5e4b057020d816`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40919cf5e2dc0aff9567557d460ee43d95d004d848137e94047f6b2a95e22993`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d621d77938664168ac4d05cd485d46ca5806d27edc36417226902441ec0b0adb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c87aeb25c3f006207b09cdb9a8889a6cae8d8f983c941a691b21c57de4f3702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c7eccb03ca6da86c9110d580bb5e051c3b1078df073de41a4507e8e200d9651`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f8746c9ae79ead59e95a2f6351fff85d93ed72735bc65d5525997190676d978`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25b9c9808c66741eae686532f4fc3f370d16f7e5f3d49451a897654a02986f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84608132d9a39b9c1f23465242e65c97bbfdd4a29d75800b86040ab8516c1fec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db835a188f67f78658ff8715040214cde5406be4827187717f0f96b1d9f30da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19fc8c085914eaeb8f9288c78176ee94931362034054a071ce3bc84c551354c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9a6d4002ec2c29aefd000b314c9095a874b2952f1da4fc7dd8022af28ee1970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b92fac9b5f011cfe2f6d83cdba617df9c441839ca490683f5f616f12569bbf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eec1ae2631808240b81937e519d710393a25db6e126d8c5dfc4941a5dd42a420`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfc72e6f820b09fdcacc48bf2acf613d9f5d420e59ab586e80e4c498c2dee540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f0708549c1b1167981f1572e352532926ac30b4c072ff78ce864da0b8dc7fe6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bd43d962f005810aac9ec065f0f4c6ce7cb37cee73e0c06e70dc9cf9eab2856`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11dab13a95661537a0584dd9ad03c281032a24556da5cd4db0e01976d54cdb3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4ff021a729d93c6edbb0ee530dc8fbf99b4f68e5c44e4b935bfef17130de125`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7295f6280695e136dd8cc527a85d1ec2309a1dc5db0d981376680438a3a2805c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8685a1fcc3ad3e2cde009f65de57009a4e166ec5da51eb04dc627b1d34570a43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11030c1b273a38874834c66697680a60f4618187ed62119a281999610c78a01d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1211d7df63403bf39e5d37fc905a3ee305c9debbec68f05b47f4fe4f859f5740`.

Returns the resolved location name as raw bytes. The pinned source resolves nil to the UTC object, then derives lookup results from a matching cache entry, a selected transition, or a valid extension after the last transition. Name lookup uses the offset from the successful round trip, with the first matching stored name as fallback.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise nil and explicit references, raw location name bytes, the closest prior standard zone, cache endpoints, extension takeover, and duplicate-name fallback. The reviewer checks reject a changed result for each declaration. The claim covers valid resolved location tables. Environment-driven Local initialization and loading external zone data are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/location-lookup/review
```

Previous evidence digest: `e12fd72ff9d9249988705110724758bf2d68b2bc0e315e705834a0d7bd978f8a`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method returns the exact raw location name after resolution. Always returning UTC disagreed with four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,608 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `a99c460998360fcc3d63c0585753870c046ff6523e3db9a4489fcf315921cf21`.
