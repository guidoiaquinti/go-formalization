# Independent review of `net/url.ParseQuery`

**Verdict: FAITHFUL**

Evidence SHA-256: `648f8b4d801b811dfafff32fbc845d19b33c49e306325fcf23e8ffbe0549b193`

The fixed malformed-escape fixture retains the first escape diagnostic while preserving successful decoded assignments. Returning the second escape error fails that comparison.

The Go 1.27.0 darwin/arm64 and Lean comparison passed 62,463 cases, including 20,000 samples at each of seeds 17, 2718 and 65537. The family control passed 8 fixed Go and Lean fixtures and rejected 4 mutations.

Previous fingerprint `6046de2367e766cac7955b71f3fb32e782f6663c9c2aa76e81ca95d7e8ff6a51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eb55c902a7c0eae816c4af4ed59e1c3ff9f429c045d418d682418c618f29f8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec14e3fc823eb17424632b7f16a1af19570005e0d6c03ee442411d53c774808e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db21b7c3cf89fe9f17dbf1bd58941b53a91901fccf49857c828c1de8eb1d7770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a0e69a2a1d29443485ed0f6c8b824f5f98fb5e7905268c82bb6b11da73d9fc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b61178e6341b0392c2fa6fb3efb9c53001483d8dba8fc3d09507db5d445f0fdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4ee1a2528ace19398d9d02cd56f199aedd9e4bb758978b45975d9d3bc677d64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb34264c0b915c697965a941913cfad6357796dde59ddffdcd969fffb935d3e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1c8606e1c0b51daeacb48004a8aa26dc88b9a4f9c20bde5a43f517760f6c716`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29f9442afeb9244db5fe473cd3b2dccb04600de5cd608cb0cf01a7fb92aa9fb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf92bef27aa34eee874f49e4b3a8980b2a75e705a0f2821a745844c74a10f0f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d475a13306e909353b45dc0f741ffc16959a9911462b9f76e472e16842749ea2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4567c2a44d349292acf532712a5bb7da9bbb18265de4629149673a1db8c85be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b092d2de8ff26fcbc8f4c335b03418f76d009af16ac8112fff2a51f8328b91b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68ec0e7d466cb930157cc3aa10316a8b16b823f5af42e873b0694ed344e86e3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `481326f8e8ebba3b115b5bc76719499a0f023c50d35755659b59f9e6b7be3531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecaefbbe70e1b88c66383b726962e0b001f1d983983d38627db9c07c611e6cf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc403a6173defae8aee687be368d92224ea4c111c03612df17f9f94c85a37366`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a18930e78f258e0534563cf88a91ab7f0989110d3dc2e570850c9a2ea79b6c60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52791720cc0614513a265038ed8c1eca7d911017b26b17ad79fe0c482a4b8c4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f360b4d54dc6533a31127c3608e711bcf14eb4b745dd534a2e9b0c4ede399e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d80fbb8d5b5b2ed1bca230b4a3a2314b2ebfe1399d2a8e52baf5361efddb4cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `822a3fd97735aadc158dab03cd216bcc305b453e734979cb015535d7fbf3b378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3744faaa0b936e4e6180a01bd0860963b48c6856baad7dd530682230e1b789b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `066316c7e9da0148d8cc00a3de77d8f346dda20df161b485747a973cf0daee78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01a817188aca2d26995eb293c83feeb48cea00f71a5a78ef50c2e6fd6c89c99a`.

Reviewed author commit `de11364` against pinned Go 1.27.0 `src/net/url/url.go:952–956`. Initializes a nonnil map and returns partial data with the parser error. Fixed fixtures cover empty input, limit rejection, exact malformed-key payload, decoded semicolon in a key, and repeated values.

Eight fixed fixtures passed against pinned native Go and compiled Lean. Starting with a nil map changed all eight fixtures across the shared public observers. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/url/query/review` from the repository root.

Author evidence passed 2,463 boundaries and 60,000 sampled cases at seeds 17, 2718, and 65537. The model takes the effective GODEBUG value and native signed width as inputs. Process setting races, external backing alias changes, and allocation failure remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
