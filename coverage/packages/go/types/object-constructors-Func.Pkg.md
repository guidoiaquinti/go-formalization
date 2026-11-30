# Independent review of `go/types.Func.Pkg`

**Verdict: FAITHFUL**

Evidence SHA-256: `3d4f117a953089479094b2ec5ef1cc1ffe39e9ec3f2fe12eebe8aa941d487194`

The current Go 1.27.0 darwin/arm64 replay passed 60,864 Go and Lean rows across seeds 17, 2718 and 65537. Six fixed controls passed with rejection counts [5, 4, 5, 6, 5, 4, 4, 5, 5, 3, 4]. Inputs distinguish nil interfaces, typed nils and unrelated dynamic types, and check object and signature identities.

Previous fingerprint `42e32379666cc3ffbf28ef2e94b39cf941e7699e45a105a6eda629e9fc226319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23aa686edb28ab80ffaceb2d5e50cdca671341dc3f9ed47b8c3d34dde8334b5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c925366d7e72fac3190f4fabcee843e08ff98bc6a221b98be3f6e9b48303264`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3df8e40b0e02d3902f959024909ca84991399a5af30d6cb22bb7bd84d3a3fa98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d422f12030c170129369749dedc48c6224aeb5ace4cc03fa81617c9a69fddc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30142894572e2e91b97f77f236fe8ec29a114f54b33915f8a6ebc30503e2374a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcaf98ce8d5505dd6ee47a49db13785dfbb812aecd565d9cf72613f2adf6260e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a2730134cc02b725e4bd24f1d85b7ac1f5f45c628eff923c0691e9104ceaa16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e419d7b9dddc54d003ccf512a9074b96e26cbf75728fab9991a4af23496e73ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb82e0c03e69b704f522df8dc2631216e4d9c8f1c93958ca58fad26649408648`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9886ec6f2fb41ea884e8bf86aa0bc5949526673e6758efebd247dd1fa5f7891`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `181f6ffc586a85618bdcd0117ff76cf29525da58cfc09a0689fbccf3505281dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac4173dd0cf190a2c264e62fd0dec515d19e380b07e00e592b5ca7ee0635fa46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c096f7f93130b4aedf56e5ebbacf481265c2b30a426c48ff3c6a6273a0795400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97abdbf06ddc5dbd9074cc127f0e0b221e6bff00b44b635ffda74808a66a906f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c96174fa9487adbc711c4c9460a1a07c41c835974bd4b17c5a0b00c3705eb52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `993018b6adb990e891b9297954d8535bc7091ccfc7f31e0d6e9201c279e3a88e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e94dccf6a3eb68199c54cc25553b92b2b87e3a673027e0e8e4ee066e8de79ed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83f4de8fe1ba1422eaecf93bb426a22cf726447c1aa40364dd39c881783a3bfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b1cf99af776f97419df270337bb35151b546df3ea31fc642d5af3fb84e28aec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce9ad36308007e5881aee8aa9a5e33dda0377142d5af347fd4352687db1d5660`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef7ed8c3b7fb5a7e7773c6b1b3f58e68a46f256b794e85939371a25434f75c60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3c53474f92261c4ac82d9244601b75c54facefbf373fc31b297f295db9ebdf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f48890825d80bfca803ff55e750705e24caab6307d24397d5c9136ef39eb7589`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ae9a7df505f17d5ca5f2f84417fdcddf2355b4d96e97d43f52ab77e3e98ffb4`.

The accessor follows the object owner pointer, including nil, and faults on nil receivers. Distinct owner and imported pointers prevent conflating them.

I checked the pinned Go 1.27.0 source in `src/go/types/object.go` against the model and replayed `go run ./difftest/go/types/object-constructors` on darwin/arm64. The direct comparison passed 864 boundary rows and 60,000 sampled rows with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-constructors/review` checks six fixed Go and Lean cases with literal expected outcomes. The fixed cases reject the output mutant for this declaration in 4 rows. Lean represents reference identity by tokens, and the native overlay checks actual pointers, allocation freshness and constructor defaults. Allocator internals and exact panic diagnostics are outside scope.
