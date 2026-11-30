# Independent review of `go/types.object.setOrder`

**Verdict: FAITHFUL**

Evidence SHA-256: `3ae3055a703d15b55693ff333ba6d034e5a0e8eff6296337f0edef65ced83025`

The current Go 1.27.0 darwin/arm64 replay passed 61,080 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 4, 4, 4, 3, 4, 2, 2, 3, 2]. The direct overlay checks the exact fields, preservation after setters, and assertion order for zero object order.

Previous fingerprint `2fa09576f510b59d6506d1d7c176999aef9258e1033f3ec1d4da887d76fe3c7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `775a964110114b8d2d84c1857db2e7f3c1c50a2238811dc9b95e4db826f80b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3460df6405b79564ab61755a6cfa765bd8be53b56794305e254b5271e6902b36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0a28cc436165a6a5f06d6e678e3226fabce33b674232a875220274cf7005aa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04999d902ba84b60350c8cbaca53743a1c02a244ed9dbaa4292c5c37d2f78e96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6083d36e53bd16d3d3debaac0c6c722177cc4ff59bac6d3b291b8b688fb0f85c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `363c7fd78d0a8144b6e8c6bb311ac71804e58c48938204e72bfa339674754c09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ec19a270deb0299712f17d9816ce78f0d51500a6b9d3e550cb9dc693d59d2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56a5c087e7ddbd66b960395b08739dd69dcfa083a10088e0aa9557b7eeb6951e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdc979932d633481aa8ee059aa55bae34325ce2bf5d78a75bee220c1e35def8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d69946a2d5f37d0eb17ce4f86bcb6afbc43b7e86a8aa421f124f14f14501283`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b5218f5b0f990408b1cc65bb78226be086ab571618a69cf24999fd5a5218ea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abaf968fa46602bb701e1e93d154ecc6c966876e4dae6f3ec185bcbd8aed51b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a368de4702d4860738916bd804be86611278962d4dd49006098e8e23cbdf2ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `577a98abe94c479a2d551ad88b42966ff596593e3379d7b101190a514b71988d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b1263e22e4d31ad7f6f41f8e5bcc65af0a065a0c7ed972ea9b3fac10be66c9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ab7f12637ba5bfe0d4270bdb8845ef240cef52dd7aff334a72e009a9371dd6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e82a151d64301b8c6463357d079bc2f481c4ef917746d3a5c5366c0f86cc1166`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e74e0f79ed8dc40c9acf68be8122c471959fe18a3b457fc039bf0cea6dfe1262`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7293004a0a7594c10dcc3ece64c5ec18621472e4b4c7da9deb0da21a2c9a4985`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69e86047bd41ff8b1cc25524446d25c33f5969c650b14249af79905e53c5d03a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfdf5d8ce522d996a2edecd86d161e322fa27ebd0f1de86c855703b6079b1bb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ddf273e45ca00c71cc07214ed333fbf46ff38dd329031903c2f93cb7c1b6fe6`.

Zero raises its assertion before access to a nil receiver or a write to a live one. The maximum uint32 value is stored precisely, and a nonzero write into nil faults on access.

I reviewed Go 1.27.0's pinned `src/go/types/object.go` and replayed `go run ./difftest/go/types/object-fields` on darwin/arm64. The pinned Go and Lean comparison passed 1,080 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-fields/review` checks four fixed Go and Lean rows with literal expected outcomes. The mutant for this declaration fails 3 of them. Lean represents pointer and interface identities as tokens. The evidence covers native word positions and full-width orders, with assertion source locations and concurrent state changes outside scope.
