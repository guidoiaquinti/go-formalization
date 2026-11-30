# Independent review of `archive/zip.split`

**Verdict: FAITHFUL**

Evidence SHA-256: `c9824dcf5f870193291aca987643c84909ed61c0898e1406b6e920e94323780d`

The direct overlay checks that only the final slash is removed and leaves the preceding slash as the delimiter. The double-slash fixture rejects stripping all final slashes.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,888 rows using seeds 17, 2718 and 65537. The five fixed reviewer fixtures also passed.

Previous fingerprint `b4bcb45700a0b05274cc3a97deb46597a122c49404e07eb864f655d029c415c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9654ffbe4cc486821a09ce16451258946a6c4c5f31c3972bb4fa165f414c77a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f783f5a6359d09efe2b007b4df1cc96adb5dc51fde77c57c02fe049720b3ba9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d234e15c9d6ac386088d50b07964f5b9bbc4f28128e09a150e630c6249ad61f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20a116c044a46afc08cecb2a38209860d1c6316bdcfa1279687fc088a68cf572`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40d9444545628f27f747a3b4df58826b03f4fa55fc3a5cc9cc58b2d4fb3e3c33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `540508f6aef17acc0d80aee71254d90f3e0d740b5c05293b032c7f82fb7778dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21098969bbbc562cb78e07487eecfd23cb2c13d559362955c47e91a59788fdb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed285d9e278ac3dbf48f7311e8629539def9dc837a34dd4573d5be7094438510`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0adc2d37330c9e881de622fb0629df4f02c6cf607aea0fd7556f1d330b2c43bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `112b1d5af62c2aec0ca5f048bdba5bce54ecf4c8907548303c7c7f7d361d6b16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f29bb936c5144be782964b4e834f992882e7e674f5ef80c9044035cdf7aa11cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `281c8f389ed6967fced61c920196c772fc98dfffb1e2c19f24b4ebebf084b0f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b498b54aa65c8a40430b995290f8661a0a39b328a0f0c5353449ab065a25fe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `accb91ac8a9ddcaaa9c503e5118fc349e301138ae936474ecc044e8a702ba570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aea30c455c858a45ea3b8f12cc73d561ac7a0c0ca89ed4f381e63fe00ec0051c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b00e5936fbc8a43a0ea035b6f50503bbbd186165f12a879b97753eec0245a1a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be6232474154c4140609c737e33d622b123527581ee6c33b78415e1813596dab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `741226ed154ef456505b36ea95f59f139cc19c5ef201a33b06e052adff2abcdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `489d323a5656bbe6b3fc2083b48fea3ae2f273d4ba245af5b52a8ca4316cf469`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ba6c5dbac61bc75b0adf46514ca4e28c35b4ccf76e6560c2dd1be3dd9bd2f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9606ae48d4da00574e3302c4ba7d0448e14dba252b2f86b8125bfeceaf78dbcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aed81a78d59e7eb17e754d09f47131223dc2d62ea87bb58d944331ccacb4d0a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f8bdca194c68823be15c4795d876d769db4bf24175446f4bd78a4ae85188bc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `934119f3102814da1aab39eb33de909247f29ea47445553dcfafe9ad5ea6daf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d27d81ae768b75acb1cc6f2e6e2259ecad20c4f64e8789c44943a53b187d5d3`.

I checked evidence commit `b3bf2c6` against Go 1.27.0 `src/archive/zip/reader.go`. Pinned source removes exactly one final slash and then splits at the last remaining slash. The two-slash fixture leaves an empty element and the plain slash fixture defaults to dot directory.

Pinned same-package Go and Lean agreed on 2,888 fixed inputs and 20,000 sampled inputs per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/archive/zip/file-list-entry`. Five independent rows passed with `go run ./difftest/archive/zip/file-list-entry/review` and rejected fourteen incorrect outcomes across the group. The scoped kernel audit passed. Scope covers byte-level names and nonnil entry metadata. ZIP parsing and monotonic clock state are outside scope. [Independent control](../../../../difftest/archive/zip/file-list-entry/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
