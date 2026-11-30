# Independent review of `net/netip.uint128.isZero`

**Verdict: FAITHFUL**

Evidence SHA-256: `a48b519afaa206d89acd998f11eae69c7e87954f90b1955ce41a349b9c74de89`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f92332adfe7d63a302e10b395d1dfdff5f1512c81bfbbd6fd34ba629ae83bddf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `047900e2df2d9bcde961a213a8a30e6173555e02ddf92485c3e90dabb001b022`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48d7ca56cd2ceaadd1d9672670953f8da8d42b75076d81633f67ea4b73f2807f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `612b9a1a34a490dd064896346c1cbca353ec1b0acc3736918f6ebaafedbf543c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c56d6e82b4b64ffb78f734856725269b7d025a497612cd10ddf04c2f76cb10c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d118ba87e404b05067c2a1ef1727823594d6821c335781ead4c6f58fa8c37447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22b9b19a4196a4ed6939bb2ccf4a730e3f1e6e5055b5ddc583f79ab51a494fcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28dbd6eb321f61bf07298ab100edcf9665faa263f968bd9d4893b8e8def36206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea0a6d575a540cdafa8a269e5a05ea9749aa73227def848fe051b896dbabe942`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18a1bb72ef4104262ee73dc90e240344f45e5c21e259d694c1c08b0b145b7f9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3677d0ca5047f6a6ddeebb9cdffe999ea36728fa53b3167c185612b220a3980`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76b5b0d765e376909f80f866a7bd72902dd582085f911ea8f8feb215edfe49e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dda647cded08c80e794e5c2af2cdba7c033149e9dbaeafc1953921b69a70e40a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70a7e4cdb41438203afa64668552d39122869c21eb4d939e14c50c2bb8519b64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `328de683a704c8ead1fd2a2f66c703b38c78d09332de80ab557412c2ffc78ef9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da69169fca063a5fea4f485dc0c3c6183b76d53948e865ce250b1eb15a0758a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31b9076cc943449fb5ee8953f3cfa8d5a1eda0012e229a8627096e37ce637f17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5ae547273119d2fcbaae21efdacba339b052ea3baad5344ce7fc489efaeee8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4ec0010bc0ac24e1a1f11a927442101e386f143693b6cb0282a059cb7730de2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceeeccd47134e0f7c3c7d2eb522cced620ee8b04abfa44873bea5e424d6145a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59907672d599fd580bbd41ce10ef6bbdaae48a00aaedec02cecd5c96364b3b61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26090a75ad623c34346f8f96ff52eb067851df626394ed229070366923202be0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07728f39d7d1139bf16bf160116a6a49b10a162d3435839e412883c106b15ce9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b03395dfb0acaaa5729918ac068b4b93ee2a0b334953e5da5be6a23defdcb3f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8f021d3b68352a4c79c62ecaee7fa7f1654a4b0ddfbe2d753d27f1b66916fb7`.

I checked evidence commit `ab8244f` against Go 1.27.0 `net/netip/uint128.go`. Both limbs must be zero. A nonzero high limb with zero low limb rejects checking only the low word.

I ran `go run ./difftest/net/netip/uint128` on darwin/arm64 and reproduced 1,796 boundaries and 20,000 cases per seed 17, 2718 and 65537. The compiled Lean and direct pinned private Go observations agreed with the arbitrary-precision reference. Five separate literal fixtures passed both engines with `go run ./difftest/net/netip/uint128/review`, with eleven fixed mutation checks across the group. The scope records panic classification and direct field-address behavior where applicable. Exact runtime fault text and concurrent unsafe access are outside scope. [Independent control](../../../../difftest/net/netip/uint128/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source tests the OR of both limbs against zero. The control rejected considering only the low limb when the high limb was one. The differential replay agreed on 1,796 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `c6bce00ff962d94e7913a40d7d90a852e535475d6d5f1a31c44e2563109fb26a`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
