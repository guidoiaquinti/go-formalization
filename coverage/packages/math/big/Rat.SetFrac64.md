# Independent review of `math/big.Rat.SetFrac64`

**Verdict: FAITHFUL**

Reviewed author commit `352c8ce` against pinned Go 1.27.0. The zero-denominator check precedes receiver mutation. The same fixture checks that the positive receiver stays positive.

Pinned Go, Lean and the Euclidean reduction oracle matched 4,056 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Four independent fixtures rejected eight incorrect results. The scope uses canonical inputs and separate receiver and operand storage. Native checks exercise receiver identity and copying. Limb layout and allocator behavior are outside scope.

Run the [reviewer control](../../../../difftest/math/big/rat-construct/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-construct/review`.

Evidence SHA-256: `612ac402da088ff9d12032afca375609d969fc01a4f4ad65fb0ed655635679bb`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `221310b3247f14e7b69e6f211fad6e97d129e6bcba274603dfe6dbe736aacf67`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `be5d62cfe4c228b55a8e4abf51b2274aa5f71a337a53626cba8fa013639bbe91`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fd928b2a808de9d621ea93a17648d32d0fa4e0f6637259bc5308f19adce98ae4`.

I independently replayed 4,056 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `44f010368bc82499aa86a8e95a4af01d3eadac31022e66de044a547ef43698b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62745529881c6fbaa3bf855df2ccda8b6653ab36d571c07687f896571c003193`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `934f996a162dd3896447f77d6cce22192396144f0d1193d0f50b3abd823733ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ad99e2a54db041faf31f7ff09fe6ac975e9a633f8e41e3e97bbc44f64e00d0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e34f690e70efac7b68bed8bb08b0d089677bb7f9d14defb4e6a16ba2c5da8d98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48a1f53cca4cad909a4f5d2123a92b23bf78b209063d0b95d2d7b310faea38aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81a5702b20b3403292df52ab46b5a149b2c5a47b54faf99734e89b550fa0772c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03e708368ba2461ae7d557b17c725800f00a67ffb35536ef69d139629b78d1f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32bba45d5d7594db5343bf503de376f7ff726330c60d3dc7c8fdaaf7fb05a36b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d39e4da0e986c6ee8dfe805f211407570d9e704be1b29d21751b266a6771dc05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8188bf2ece86632cc64600a64503a824a931f2e315ef4bf495406772ab2135c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fabc0a488dffaadca90c47ebfea1994765d1a1811a7dc93bdd5c817a60ddd36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8153911ce01d2f9b21f91e494425cd21fb84ea7f07f3cb328fdc2f4afaffd98c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a39f256ec10f07eecb1801124d93f5f60cd9b6db1000859cb6fee2640749c9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbd1173797fe587f9e331909308f91f0d5ca35000e011eb15027c921e0921a8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01bc2f9b11f8d26905644c314c0e6c9d02127bb8dd870e5123515447997e4244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e9f41f20acb3902aa435fac03a88737b1d14821d41c419bf832b011ee132176`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfecab64212e3ba53511dbfbf5490a7eb2cc04914ce0209843b05ae89603f124`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `525757da88d2823ad4cfe66960e0c08040cba5739849dd0b6e944f199f63bf22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c14332028efe36f2f2828440bdac2fc8487da9219c32f3360037cac248fb5e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c68f6a423f05c5192910dd63745ee94eb7592fc021d39cd1fef92bdbf9c59833`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ba44f509fdaf62f6d3594dbcb2ffe2096278d24578e03d6f61d2b00ae6e3809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc094c080953f3dab6895f3d695ddd6fded86f7f1dd30a53e3d77589e6e68373`.
