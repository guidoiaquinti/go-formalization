# Independent review of `index/suffixarray.Index.FindAllIndex`

**Verdict: FAITHFUL**

For aaaa with a positive limit, suffix-array selection can skip earlier occurrences of a. The aa and a[ab]+ cases require increasing the candidate quota after overlap or failed anchored matching. Disabling retries changes one aa and two a[ab]+ observations.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 3,827 fixed and 60,000 generated cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all four registered theorem pairs. The reviewer control passed seven independently derived literal fixtures against pinned native and compiled Lean. The temporary fault build failed as described above and the restored driver passed again.

The tested inputs are valid arrays of at most 40 bytes with both representation branches reached through the native test threshold. The direct sort helpers use equal-length zeroed destinations. The query scope consists of the five selected patterns with nonempty matches, including literal, anchored-prefix and prefixless behavior. Generic regexp execution is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/construct-query/review
```
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/ConstructQuery.lean) · [Comparison](../../../../difftest/index/suffixarray/construct-query/check.go)

Evidence SHA-256: `fc57aa2713acee0609a41b1b14e2ce01ee9a663f4cf89a60cae6709c4e4b3469`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dcbabf7c6c1b4fecfbcc4332f574dd7f2cdc3f5379f5f52e599478ac53c3ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d3ae82d7d4e6410ed90d6e22451b84882449b68c80ba10d03f562bbc92c96e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `022bc38bef2c7e2ceea4ab1d4fced78c492a4aa55ecde796d222ee0687dfe463`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adad0fb2e5511f2159c580da34784995cf8a727d3af0450905a5bd817621e582`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13cf2c6e94aad4616f36b183ebdfd280bd4f0430239821ce03ab238f7fde3aa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f8ed44b3c8a0797fb12323b8eb9d0e20d19f7b0149dafa43d563f156a0de76b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07ace870a4d9a5b688f1af098153f42bb376842f268601c81b120e44739df5b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41fad90aa7da79479bef91a1a343048c9fddbdfc2292a8b27ad40985bcf09369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `682d73c0314ea81e1546d850b69cab076b330ad17f8e3c4ebefba5d305b1e33b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33c562a96a6ce3a71ac96b623f821fc359023467cea9cb23477ab9745e0970f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3df1ea53a03c685293996ab703dfc5c239347cedc7271f7983c4177aa941c95c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6e9f61d6ccaf580b8a3df4eeb9e905359247576bb95e36a91eeb8317f7c7327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5f86879a442f4cca47dd6b5350edc42a7abef5b79267c3e952ee74ad347716f`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model covers the five registered regex patterns, including prefixless scanning, complete literals and anchored prefix matches. Literal controls cover overlap filtering, retry, nil results and zero limits. A temporary wrapper rerunning zero-limit queries as unlimited failed four pattern outputs for the fixture with data ab. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,827 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `630af137c57841beb0d094641e3aacf90390c3f9d3d9ed33be05178434b21343`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
