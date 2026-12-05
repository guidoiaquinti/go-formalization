# Independent review of `time.nextStdChunk`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LayoutScan.lean) · [Comparison](../../../difftest/time/layout-scan/check.go)

Evidence SHA-256: `8d425dd789a3ca7516174772129bc40cdbbc2453af9f02ba64b346668114127f`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23ae37d52c8a52e985cabd8b08307582eb68e9cd12541d2aecb9d6a4460710af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5bf63ef436f8de153c748c0aa3181e520041c065ceeb0dad5dc438f714e466a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c1983a23b395e20ee044b186c2b822c18d7a2e922260160686b4a217a7010e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1705943edd464b0a8db5d523d1a41298dec6e8d5ba040512e5ca260678a49f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba0eb5f25194f853abef975b104fddb1ba979edc36ad63878d3fdf2260fdbfe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84dd2c6c5aa84e027adb8cf64cb056dcaa37f13bf37427a13d67358a3535e465`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c8a1b76fc68aca0802ffd412d9d42ef9eba487a0b98988062de0970451055d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17af81ca3f2ac023be83dee14ad980ba8ba35e19653e61b543cf3de3ec43a28e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23ef116e2f7e099becfdb6ab8ff82612d944df0355fb4b3a5eb515ba69f75062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5784361c3f4e254043d0b3d71d712a579ca120adbbfd6c88893176e336d9c5e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `346a205f00e5444b0df90b6b1b109809d08a8862b102f3e008e934a4276c4a0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef170c4028b7da30706bd26ca73030e46be901c891d588f53b5a7ee440886748`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f69ecf88a635fea89eaab3f65403239a5b8385d310804c31e3efcfe11384ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ea8b2465c787b1a2fa1e78da704de813770d7a52ddd871ff9c068e6855ef969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59510e3eb2fd6c220fed4d8c24766e5f02e1cc07bad03408f20fd8302456d642`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78486392f5bed26966fa955fedadcdf722a193c5a3960b54656054dbb3cebf8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8beadc3c82ab9e074de58047580cae20738e2620ed01833474a8f2420e43df6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e8f33daadbe66c6cd15f4cedc3e63c390c7963fae0bc3558fd0d94c70bc11a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `715112d7fd9b794691acb5c779a71d3763ba93b3cb085734476c505cf2401194`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bae8c122c9363d56149dfd8e648fe2f2e665e76d5d517e7d06b08eab774a72fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6d04700b182ff7434135c768d01670ee9c8d881a5040e38d4ae32274b4dd82f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a70177c2b9070695ad8351affff8ad1c4c0df12e9604ac491f80cc6141227a8a`.

I compared the byte scanner and token codes against Go 1.27.0's `src/time/format.go`. Earliest byte position determines the match. At that position, longer month, weekday and zone tokens take precedence over shorter forms. A following lowercase ASCII byte suppresses the abbreviated month and weekday match, while a non-ASCII byte does not. The underscore in `_2006` is returned in the literal prefix. Fractional scanning rejects a run followed by a different decimal digit, transfers the packed separator flag for comma, and masks the run width to 12 bits before putting it in the code word.

Pinned Go and compiled Lean agreed on 131,457 rows on darwin/arm64, including all one- and two-byte strings, token and precision boundaries, and 60,000 samples using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/layout-scan/review` checks 42 literal observations, including all 33 static token forms, malformed bytes in the prefix, and fractional lengths 4096 and 4097. It rejects nine mutants for precedence, ASCII guarding, underscore transfer and fractional encoding. This evidence concerns the scanner's exact byte prefix and suffix and token word.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The scanner chooses the earliest eligible token and preserves raw prefix and suffix bytes. It observes abbreviation word boundaries, treats the underscore in _2006 as literal, and packs fractional precision only after checking the next digit. The independent control rejects nine altered tokenizations. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 71,457 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `d346b73fa57403e209050793e2193f62ae2e24ae4985707a2c007a8b03556189`.
