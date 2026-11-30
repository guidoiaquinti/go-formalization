# Independent review of `go/types.NewLabel`

**Verdict: FAITHFUL**

Evidence SHA-256: `96fa21cec1f28cead41a3fa4cd25767d7385c2ef313d61367ddd06e4e25d5063`

The current Go 1.27.0 darwin/arm64 replay passed 60,864 Go and Lean rows across seeds 17, 2718 and 65537. Six fixed controls passed with rejection counts [5, 4, 5, 6, 5, 4, 4, 5, 5, 3, 4]. Inputs distinguish nil interfaces, typed nils and unrelated dynamic types, and check object and signature identities.

Previous fingerprint `f8c798db3b8c234b18f18c7abc1ba848cc7587bcd26899f1373bd383a0c975b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af86f4d7a0f234688607e6bf469c7470d6dc828f35cb248e9c583419d038c8b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2a3f66db2c36562a040c347f002993adecf4e44e70a6e3114106c1fd121f0e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65a12d9862da1331e05af4cc73ad537fea280bd6acceada82faa61ffc4781a2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a80077ecdf4215d4e51d7217e89b45caa544f2925fe2666ff0de7e58a41f7599`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8db89396ab77cd82487b4f7e89de378af74999f3bc7f540025a0eaa2d23034a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7f68c988fb54f65e2bcfe7027013b50e9f2c1f0bffb8d7af2b20e4543221ad8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b36454e260c4ebbeb1c280ea6516ab39aff29e86ee7817a3f5f3148ca24a90df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2177383907d0411c618435c1ca6830629c0e7fb502e19241f686708083df2d6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09e23a81867041ececadea11b66df9761b8a912d972190668a86ec6b15df20aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `597776b0d9229e11af42c9c6d1777436d14148507ce5ef45e129e1ef12082b88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `086d4a8a965a627524d7f256f8f0d841eff3666a228f4388b9691d55a9a5263a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `455a802fc95c42c8111bf200a0dd160cab91b9d644e09e0b95fffa0d8a006a8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `602b9a39a222323a31dfa2e8c18c66c787a0cc4dcd3a60d2de581dd96a9ee211`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b21f8f05418dc376f8250fd557932f9a557c6bbd0b43cda4cfc539ae8ef19523`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b135d8a1e014615463a14cb09a6a68dcaad3367aec30d387c8c1203a11970b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cf8360080bb6bfddf3b3029964b7204cf84547168345e090e244490c368e852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4da061ce88559cfa5f0bc43536d0cc628e90122bcfd27409bd2ab2002e87592c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a80f8c5cd1901fc62c923f12ce479a8f42b14beccf0c65af1c56a421873bdf6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82393cc734d9381de99aed6fa87522717b571d133565fe57d68e4ad6e26f4fc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5ecf698eb7c779483bc9157dfb226337c17b00257358a28f67b5ebab7b0f89f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20bee2fa99cd4489a9f8a63395b1ad4b35d604276ecca7ad9b647bb5f6344feb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b89675f284aade53e923b50c7eb59218a9c99713ebe983ce0e50825cf8d1d76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `974d028067727cbe15a76f9263ba11a3a3eeaaf179eef448c37c17354ae4fdec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff012516d1faf180f302db82acdb2b1f49f7df95e85345c3ac7ec35c357fd76c`.

The constructor fixes the type to Typ[Invalid] and starts unused. All six rows reject an initially used label.

I checked the pinned Go 1.27.0 source in `src/go/types/object.go` against the model and replayed `go run ./difftest/go/types/object-constructors` on darwin/arm64. The direct comparison passed 864 boundary rows and 60,000 sampled rows with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-constructors/review` checks six fixed Go and Lean cases with literal expected outcomes. The fixed cases reject the output mutant for this declaration in 4 rows. Lean represents reference identity by tokens, and the native overlay checks actual pointers, allocation freshness and constructor defaults. Allocator internals and exact panic diagnostics are outside scope.
