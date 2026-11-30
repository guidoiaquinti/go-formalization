# Independent review of `go/types.object.setType`

**Verdict: FAITHFUL**

Evidence SHA-256: `78e671de1ce6e7773dd0a20bac7d4f34838304440c37e04f74b4f9084a748fc1`

The current Go 1.27.0 darwin/arm64 replay passed 61,080 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 4, 4, 4, 3, 4, 2, 2, 3, 2]. The direct overlay checks the exact fields, preservation after setters, and assertion order for zero object order.

Previous fingerprint `ae2e8aa17a8bb1f5c4e4638ce355f7d0350f43a7da6af63951cf98e4a9913c04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `412e85b517e204e6c9ea335663e048d53dd61ac84d2f878427337c9ac16a7774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d13706886835e6ae649e54ca24d709bd4977cfee7dc45b6e2341ea63bb8ca6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `448027d9d559fbd306d38eb4de93f88190cad7b230044ccab30114e68d7b6d62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df9570b570821f915ecae56f7236c70daa0bcc58a113bc145b3d9c51cd049c32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43140eac9cef635dbc98c30adc221ad32ae031dbe139ed7299dc310f4b7e26a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06155199d4b6a473c3748350ac18d0fe09596f8168ae3a0abe6b1fa2ee942333`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `825836f8e14e23d34a39a872c53e9f82551b6b16c2a6e6a556e9c79d8d79b423`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `642dacbfdd96bcd9e305fd5cb6201f93c8bf89d936cd479ece18862228cf352d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3fe92b551a6567b92a3600aae32e4c8e3e46fcc181e3646ff85d4a547f11f7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c30a503715f282b71c13a61e077576ed5100f45e7c7185287a986cc4895361ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0e26b6be1205a212e0231501ed5f5ea6c67e331c2a203ebc6a40dfe842d698e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a5751bccadd08b30521aa5e26a173d31085925e8ace54bd984e7091b8d8e381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed1bd7c55430f73d4a955422728cec424c5283ba79d217a303abe603603ee8f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `171c848b0cf43c13debf92f0700f4658c3e723ad3fb585c8f84c38d1f36ef7e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6eafb73be6a4d3355f75245249d14efd9e31e3c85b0619595deb3cf9e2f40da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d9a9c5dd289e678a34dbd799f2d59e1fa62d53c12eb0ab68585e2d30665faf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ea51de3afec9b8a4dba7c3501d1e094077073e06c3cfd27cb35b662924e419e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b7da64926fea1dd2d169fb70a63408014e9194e2c337e97c227b5fc7c19065b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9365d47e6c7d103c9f45fdc07a3e3274857d413afed06c8c75a90064db8dbb3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dc3e6fbd2a088ae6b400dc75eb3ac88f23f280d871894d8266640dbf9092b4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4308edc980d6cfcd78698b86967c5c0b05429460cde24714585a1e3ef2a61e19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8a31e76dd69d956c1279d267b5bfc760f462c6c25e27a2df45d5e724b56a9b1`.

Only the type interface changes. The control installs nil and typed nil as distinct forms.

I reviewed Go 1.27.0's pinned `src/go/types/object.go` and replayed `go run ./difftest/go/types/object-fields` on darwin/arm64. The pinned Go and Lean comparison passed 1,080 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-fields/review` checks four fixed Go and Lean rows with literal expected outcomes. The mutant for this declaration fails 2 of them. Lean represents pointer and interface identities as tokens. The evidence covers native word positions and full-width orders, with assertion source locations and concurrent state changes outside scope.
